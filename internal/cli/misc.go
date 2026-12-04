package cli

import (
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/djyde/vibetoken-cli/internal/api"
)

func (a *App) newAPICmd() *cobra.Command {
	var (
		method, data, idemKey string
		query                 []string
		noAuth                bool
	)
	cmd := &cobra.Command{
		Use:   "api <path>",
		Short: "Send a raw request to any endpoint",
		Long: `Send a raw authenticated request and print the response body. Use it for
endpoints without a dedicated command. The method defaults to GET, or POST
when --data is given.`,
		Example: `  vibetoken api /v1/models/bytedance/seedream-4.0
  vibetoken api /v1/videos/generations -d @body.json --idempotency-key "$(uuidgen)"
  vibetoken api /api/v1/models -Q task=3d -Q per_page=50`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := api.Request{Method: strings.ToUpper(method), Path: args[0], IdempotencyKey: idemKey}
			if noAuth {
				req.Auth = api.AuthNone
			}
			if data != "" {
				raw, err := readValue(data, a.In)
				if err != nil {
					return err
				}
				req.Body = raw
				if !cmd.Flags().Changed("method") {
					req.Method = http.MethodPost
				}
			}
			if len(query) > 0 {
				req.Query = url.Values{}
				for _, q := range query {
					k, v, ok := strings.Cut(q, "=")
					if !ok {
						return usagef("invalid -Q %q: want key=value", q)
					}
					req.Query.Add(k, v)
				}
			}
			resp, err := a.client.Do(cmd.Context(), req)
			if err != nil {
				return err
			}
			if strings.Contains(resp.Header.Get("Content-Type"), "json") {
				return a.printer.JSON(resp.Body)
			}
			_, err = a.Out.Write(resp.Body)
			return err
		},
	}
	f := cmd.Flags()
	f.StringVarP(&method, "method", "X", http.MethodGet, "HTTP method")
	f.StringVarP(&data, "data", "d", "", "JSON body: inline, @file, or - for stdin")
	f.StringArrayVarP(&query, "query", "Q", nil, "query parameter key=value (repeatable)")
	f.StringVar(&idemKey, "idempotency-key", "", "Idempotency-Key header")
	f.BoolVar(&noAuth, "no-auth", false, "send no Authorization header")
	return cmd
}

// commandInfo describes one command for machine consumption.
type commandInfo struct {
	Path     string     `json:"path"`
	Use      string     `json:"usage"`
	Short    string     `json:"summary"`
	Long     string     `json:"description,omitempty"`
	Example  string     `json:"example,omitempty"`
	Flags    []flagInfo `json:"flags,omitempty"`
	Runnable bool       `json:"runnable"`
}

type flagInfo struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Type      string `json:"type"`
	Default   string `json:"default,omitempty"`
	Usage     string `json:"usage"`
	Required  bool   `json:"required,omitempty"`
}

func (a *App) newCommandsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "commands",
		Short: "List every command and flag (JSON with --json)",
		Long: `List every command. With --json, print every command's usage, description,
examples, and flags, so an agent can learn the whole CLI in one call.`,
		Args: maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			var infos []commandInfo
			var walk func(c *cobra.Command)
			walk = func(c *cobra.Command) {
				if c.Hidden || c.Name() == "help" || c.Name() == "completion" {
					return
				}
				if c.HasParent() {
					infos = append(infos, describe(c))
				}
				for _, sub := range c.Commands() {
					walk(sub)
				}
			}
			walk(cmd.Root())
			if a.printer.IsJSON() {
				return a.printer.JSON(map[string]any{
					"global_flags": flags(cmd.Root().PersistentFlags()),
					"commands":     infos,
				})
			}
			rows := make([][]string, 0, len(infos))
			for _, i := range infos {
				if i.Runnable {
					rows = append(rows, []string{i.Path, i.Short})
				}
			}
			a.printer.Table(nil, rows)
			return nil
		},
	}
}

func describe(c *cobra.Command) commandInfo {
	return commandInfo{
		Path: c.CommandPath(), Use: c.UseLine(), Short: c.Short, Long: c.Long,
		Example: c.Example, Flags: flags(c.LocalNonPersistentFlags()), Runnable: c.Runnable(),
	}
}

func flags(fs *pflag.FlagSet) []flagInfo {
	var out []flagInfo
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		_, required := f.Annotations[cobra.BashCompOneRequiredFlag]
		def := f.DefValue
		if def == "[]" || def == "0" || def == "false" || def == "0s" {
			def = ""
		}
		out = append(out, flagInfo{Name: f.Name, Shorthand: f.Shorthand, Type: f.Value.Type(), Default: def, Usage: f.Usage, Required: required})
	})
	return out
}

func (a *App) newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the CLI version",
		Args:  maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if a.printer.IsJSON() {
				return a.printer.JSON(map[string]string{"version": a.Version, "go": runtime.Version(), "os": runtime.GOOS, "arch": runtime.GOARCH})
			}
			fmt.Fprintf(a.Out, "vibetoken %s (%s %s/%s)\n", a.Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
			return nil
		},
	}
}
