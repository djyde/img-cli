package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/djyde/vibetoken-cli/internal/api"
	"github.com/djyde/vibetoken-cli/internal/config"
)

// Storage choices for auth login.
const (
	storageAuto    = "auto"
	storageKeyring = "keyring"
	storageFile    = "file"
)

func (a *App) newLoginCmd() *cobra.Command {
	var storage string
	var noVerify bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Save your API key securely",
		Long: `Save your API key (sk-rb-…, from https://vibetoken.cn/api-key).

The key is read from a hidden prompt, or from stdin when piped. When
$VIBETOKEN_API_KEY is set, it is the default: press Enter at the prompt, or
pipe nothing, to save it. The key is checked with GET /v1/key before saving.

By default the key goes into the system keychain (macOS Keychain, Windows
Credential Manager, or the Secret Service on Linux). Without one, it falls
back to the config file, readable only by you (mode 0600).

Commands look for the key in --api-key, then $VIBETOKEN_API_KEY, then the
keychain, then the config file.`,
		Example: `  vibetoken auth login
  VIBETOKEN_API_KEY=sk-rb-... vibetoken auth login < /dev/null
  pbpaste | vibetoken auth login
  vibetoken auth login --storage file`,
		Args: maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if storage != storageAuto && storage != storageKeyring && storage != storageFile {
				return usagef("--storage must be auto, keyring, or file")
			}
			return a.runLogin(cmd.Context(), storage, noVerify)
		},
	}
	cmd.Flags().StringVar(&storage, "storage", storageAuto, "where to save the key: auto (keychain, else file), keyring, or file")
	cmd.Flags().BoolVar(&noVerify, "no-verify", false, "save without checking the key against the API")
	return cmd
}

func (a *App) runLogin(ctx context.Context, storage string, noVerify bool) error {
	envKey := os.Getenv(config.EnvAPIKey)
	key, err := a.readAPIKey(envKey)
	if err != nil {
		return err
	}
	switch {
	case key == "":
		return usagef("no API key: paste one from https://vibetoken.cn/api-key, or set $%s", config.EnvAPIKey)
	case strings.HasPrefix(key, "sk-rb-prov-"):
		return usagef("%s is a management key, which cannot call models; use an API key (sk-rb-…)", config.Mask(key))
	case !strings.HasPrefix(key, "sk-rb-"):
		return usagef("API keys start with sk-rb-; get one at https://vibetoken.cn/api-key")
	}

	label := ""
	if !noVerify {
		a.client.APIKey = key
		var out struct {
			Data struct {
				Label string `json:"label"`
			} `json:"data"`
		}
		if _, err := a.client.JSON(ctx, api.Request{Method: http.MethodGet, Path: "/v1/key"}, &out); err != nil {
			return fmt.Errorf("key check failed (nothing saved): %w", err)
		}
		label = out.Data.Label
	}

	where, err := a.storeAPIKey(key, storage)
	if err != nil {
		return err
	}
	if a.printer.IsJSON() {
		return a.printer.JSON(map[string]any{"saved": true, "key": config.Mask(key), "label": label, "stored_in": where, "verified": !noVerify})
	}
	msg := "saved API key " + config.Mask(key)
	if label != "" {
		msg += " (" + label + ")"
	}
	fmt.Fprintf(a.Out, "%s to %s\n", msg, where)
	if envKey != "" && envKey != key {
		a.printer.Infof("note: $%s is set to a different key and takes precedence while it is set", config.EnvAPIKey)
	}
	return nil
}

// readAPIKey reads the key from a hidden prompt or piped stdin. An empty
// answer selects envKey.
func (a *App) readAPIKey(envKey string) (string, error) {
	var key string
	if a.stdinIsTerminal() {
		if envKey != "" {
			fmt.Fprintf(a.Err, "API key [Enter to use $%s, %s]: ", config.EnvAPIKey, config.Mask(envKey))
		} else {
			fmt.Fprint(a.Err, "Paste your API key from https://vibetoken.cn/api-key (input is hidden): ")
		}
		b, err := term.ReadPassword(int(a.In.(*os.File).Fd()))
		fmt.Fprintln(a.Err)
		if err != nil {
			return "", err
		}
		key = string(b)
	} else if a.In != nil {
		b, err := io.ReadAll(io.LimitReader(a.In, 4096))
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		key = string(b)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		key = envKey
	}
	return key, nil
}

// storeAPIKey saves key and removes any copy in the other store, so a stale
// key never shadows the new one. It returns a description of the location.
func (a *App) storeAPIKey(key, storage string) (string, error) {
	if storage != storageFile {
		err := config.KeyringSet(key)
		if err == nil {
			if a.cfg.APIKey != "" {
				a.cfg.APIKey = ""
				if err := a.cfg.Save(); err != nil {
					return "", fmt.Errorf("saved to %s, but could not remove the old key from the config file: %w", keyringName(), err)
				}
			}
			return keyringName(), nil
		}
		if storage == storageKeyring {
			return "", fmt.Errorf("save to %s: %w", keyringName(), err)
		}
		a.printer.Infof("no usable system keychain (%v); saving to the config file instead", err)
	}
	if err := a.cfg.Set("api_key", key); err != nil {
		return "", err
	}
	if err := a.cfg.Save(); err != nil {
		return "", err
	}
	_ = config.KeyringDelete()
	p, _ := config.Path()
	return p + " (mode 0600)", nil
}

func keyringName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS Keychain"
	case "windows":
		return "Windows Credential Manager"
	}
	return "system keyring (Secret Service)"
}

// keySource describes where the API key in use came from.
func (a *App) keySource() string {
	switch a.res.APIKeySource {
	case "flag":
		return "--api-key"
	case config.SourceEnv:
		return "$" + config.EnvAPIKey
	case config.SourceKeyring:
		return keyringName()
	case config.SourceFile:
		p, _ := config.Path()
		return p
	}
	return "none"
}
