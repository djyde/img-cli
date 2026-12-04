package cli

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/djyde/vibetoken-cli/internal/api"
	"github.com/djyde/vibetoken-cli/internal/config"
)

func (a *App) newBillingCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "billing", Short: "Check your balance and transactions (CNY)"}

	balance := &cobra.Command{
		Use:   "balance",
		Short: "Show your balance (GET /api/v1/billing/balance)",
		Long: `Show your balance. "available" (credits minus amounts held for running
generations) is what new requests can spend; a request that costs more than
it fails with exit code 6.`,
		Args: maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			var b map[string]any
			resp, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/api/v1/billing/balance"}, &b)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(resp.Body)
			}
			a.printer.KV([][2]string{{"available", str(b["available"])}, {"credits", str(b["credits"])}, {"held", str(b["held"])}, {"currency", str(b["currency"])}})
			return nil
		},
	}

	var page, perPage int
	var source string
	txns := &cobra.Command{
		Use:     "transactions",
		Short:   "List top-ups and completed charges (GET /api/v1/billing/transactions)",
		Example: "  vibetoken billing transactions --source usage --per-page 50",
		Args:    maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			q := url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(perPage)}}
			if source != "" {
				q.Set("source", source)
			}
			var out struct {
				Data  []map[string]any `json:"data"`
				Total int              `json:"total"`
			}
			resp, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/api/v1/billing/transactions", Query: q}, &out)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(resp.Body)
			}
			rows := make([][]string, 0, len(out.Data))
			for _, t := range out.Data {
				rows = append(rows, []string{str(t["created_at"]), str(t["payment_method"]), str(t["credits"]), str(t["status"]), str(t["id"])})
			}
			a.printer.Table([]string{"CREATED", "TYPE", "CREDITS", "STATUS", "ID"}, rows)
			a.printer.Infof("page %d, %d of %d transactions", page, len(rows), out.Total)
			return nil
		},
	}
	f := txns.Flags()
	f.IntVar(&page, "page", 1, "page number")
	f.IntVar(&perPage, "per-page", 20, "results per page")
	f.StringVar(&source, "source", "", "all, topup, usage, or other")

	cmd.AddCommand(balance, txns)
	return cmd
}

func (a *App) newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "Store and check your API key"}

	login := a.newLoginCmd()
	logout := &cobra.Command{
		Use:   "logout",
		Short: "Remove the saved API key from the keychain and config file",
		Args:  maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := config.KeyringDelete(); err != nil {
				a.printer.Infof("could not clear %s: %v", keyringName(), err)
			}
			if a.cfg.APIKey != "" {
				a.cfg.APIKey = ""
				if err := a.cfg.Save(); err != nil {
					return err
				}
			}
			a.printer.Infof("removed the saved API key")
			if os.Getenv(config.EnvAPIKey) != "" {
				a.printer.Infof("note: $%s is still set", config.EnvAPIKey)
			}
			return nil
		},
	}

	status := &cobra.Command{
		Use:   "status",
		Short: "Show which key is in use and its spending (GET /v1/key)",
		Args:  maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			var out struct {
				Data map[string]any `json:"data"`
			}
			resp, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/v1/key"}, &out)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(resp.Body)
			}
			d := out.Data
			limit := str(d["limit"])
			if limit == "" {
				limit = "none"
			}
			a.printer.KV([][2]string{
				{"key", config.Mask(a.res.APIKey)}, {"source", a.keySource()}, {"label", str(d["label"])},
				{"usage", str(d["usage"])}, {"usage_daily", str(d["usage_daily"])}, {"usage_monthly", str(d["usage_monthly"])},
				{"limit", limit}, {"limit_reset", str(d["limit_reset"])}, {"limit_remaining", str(d["limit_remaining"])},
				{"expires_at", str(d["expires_at"])}, {"organization_id", str(d["organization_id"])}, {"currency", str(d["currency"])},
			})
			return nil
		},
	}
	cmd.AddCommand(login, logout, status)
	return cmd
}

func (a *App) newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Read and change settings",
		Long: `Read and change settings in the config file. Keys: ` + strings.Join(config.Keys, ", ") + `.
Save the API key with "vibetoken auth login", not "config set".
Environment variables ($` + config.EnvAPIKey + `, $` + config.EnvBaseURL + `, $` + config.EnvOutput + `)
override the file, and flags override both. $` + config.EnvConfigDir + ` moves the file.`,
	}
	list := &cobra.Command{
		Use:   "list",
		Short: "Show every setting and where its value comes from",
		Args:  maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			eff := map[string]string{"api_key": a.res.APIKey, "base_url": a.res.BaseURL, "output": a.printer.Format}
			out := map[string]any{}
			pairs := make([][2]string, 0, len(config.Keys))
			for _, k := range config.Keys {
				v := eff[k]
				if config.SecretKeys[k] {
					v = config.Mask(v)
				}
				out[k] = v
				pairs = append(pairs, [2]string{k, v})
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(out)
			}
			a.printer.KV(pairs)
			return nil
		},
	}
	get := &cobra.Command{
		Use:   "get <key>",
		Short: "Print one setting from the config file",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := a.cfg.Get(args[0])
			if err != nil {
				return usageErr(err)
			}
			if config.SecretKeys[args[0]] {
				v = config.Mask(v)
			}
			fmt.Fprintln(a.Out, v)
			return nil
		},
	}
	set := &cobra.Command{
		Use:     "set <key> <value>",
		Short:   "Change a setting in the config file",
		Example: "  vibetoken config set output json",
		Args:    exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "api_key" {
				return usagef("use `vibetoken auth login` to save the API key securely")
			}
			if err := a.cfg.Set(args[0], args[1]); err != nil {
				return usageErr(err)
			}
			return a.cfg.Save()
		},
	}
	unset := &cobra.Command{
		Use:   "unset <key>",
		Short: "Remove a setting from the config file",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "api_key" {
				return usagef("use `vibetoken auth logout` to remove the saved API key")
			}
			if err := a.cfg.Set(args[0], ""); err != nil {
				return usageErr(err)
			}
			return a.cfg.Save()
		},
	}
	path := &cobra.Command{
		Use:   "path",
		Short: "Print the config file path",
		Args:  maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := config.Path()
			if err == nil {
				fmt.Fprintln(a.Out, p)
			}
			return err
		},
	}
	cmd.AddCommand(list, get, set, unset, path)
	return cmd
}
