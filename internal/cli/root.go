// Package cli implements the vibetoken command tree.
package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/djyde/vibetoken-cli/internal/api"
	"github.com/djyde/vibetoken-cli/internal/config"
	"github.com/djyde/vibetoken-cli/internal/output"
)

// App holds the state shared by all commands.
type App struct {
	Version string
	In      io.Reader
	Out     io.Writer
	Err     io.Writer

	cfg     *config.Config
	res     config.Resolved
	printer *output.Printer
	client  *api.Client

	flagAPIKey      string
	flagBaseURL     string
	flagOutput      string
	flagJSON        bool
	flagQuiet       bool
	flagVerbose     bool
	flagDryRun      bool
	flagMaxRetries  int
	flagHTTPTimeout time.Duration
}

// Execute runs the CLI with os.Args and returns the process exit code.
func Execute(ctx context.Context, version string) int {
	app := &App{Version: version, In: os.Stdin, Out: os.Stdout, Err: os.Stderr}
	return app.Run(ctx, os.Args[1:])
}

// Run executes args and returns the exit code.
func (a *App) Run(ctx context.Context, args []string) int {
	root := a.newRootCmd()
	root.SetArgs(args)
	root.SetIn(a.In)
	root.SetOut(a.Out)
	root.SetErr(a.Err)
	err := root.ExecuteContext(ctx)
	if err == nil {
		return ExitOK
	}
	return a.reportError(err)
}

func (a *App) newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "vibetoken",
		Short: "The command-line client for VibeToken",
		Long: `vibetoken is the command-line client for VibeToken (https://vibetoken.cn):
image, video, 3D, and speech generation, the model catalog and pricing,
generation costs, and your balance. Chat completion models are not supported
yet.

Authenticate with an API key (sk-rb-…) from https://vibetoken.cn/api-key:

  vibetoken auth login                    # saves it in the system keychain
  export VIBETOKEN_API_KEY=sk-rb-...      # or use the environment

Scripts and AI agents: pass --json (or set VIBETOKEN_OUTPUT=json) for JSON on
stdout and JSON errors on stderr, use --dry-run to preview a paid request, and
run "vibetoken commands" for a machine-readable list of every command and flag.
Exit codes: 0 ok, 1 error, 2 usage, 3 auth, 4 not found, 5 rate limited,
6 insufficient credits, 7 generation failed, 8 wait timed out, 9 network,
130 interrupted.`,
		Example: `  vibetoken models list --modality image
  vibetoken image create -m bytedance/seedream-4.0 -p "a red apple" --dir ./out
  vibetoken video create -m bytedance/seedance-2-t2v -p "a cat playing piano" -P duration=5
  vibetoken models schema bytedance/seedream-4.0
  vibetoken billing balance --json`,
		SilenceUsage:      true,
		SilenceErrors:     true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error { return a.setup(cmd) },
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageErr(err) })

	pf := root.PersistentFlags()
	pf.StringVar(&a.flagAPIKey, "api-key", "", "API key (default $"+config.EnvAPIKey+" or config)")
	pf.StringVar(&a.flagBaseURL, "base-url", "", "API origin (default $"+config.EnvBaseURL+" or "+config.DefaultBaseURL+")")
	pf.StringVarP(&a.flagOutput, "output", "o", "", "output format: text or json (default $"+config.EnvOutput+" or text)")
	pf.BoolVar(&a.flagJSON, "json", false, "shorthand for --output json")
	pf.BoolVarP(&a.flagQuiet, "quiet", "q", false, "suppress progress and notices on stderr")
	pf.BoolVarP(&a.flagVerbose, "verbose", "v", false, "log HTTP requests to stderr")
	pf.BoolVar(&a.flagDryRun, "dry-run", false, "print the request as JSON instead of sending it")
	pf.IntVar(&a.flagMaxRetries, "max-retries", 3, "retries for rate limits and transient errors on safe requests")
	pf.DurationVar(&a.flagHTTPTimeout, "http-timeout", 10*time.Minute, "timeout for a single HTTP request")

	root.AddGroup(
		&cobra.Group{ID: "gen", Title: "Generation:"},
		&cobra.Group{ID: "account", Title: "Account and catalog:"},
		&cobra.Group{ID: "other", Title: "Other:"},
	)
	add := func(group string, cmds ...*cobra.Command) {
		for _, c := range cmds {
			c.GroupID = group
			root.AddCommand(c)
		}
	}
	add("gen", a.newGenCmd(api.KindImage), a.newGenCmd(api.KindVideo), a.newGenCmd(api.Kind3D), a.newAudioCmd(),
		a.newGenerationCmd())
	add("account", a.newModelsCmd(), a.newBillingCmd(), a.newAuthCmd(), a.newConfigCmd())
	add("other", a.newAPICmd(), a.newCommandsCmd(), a.newVersionCmd())
	root.SetHelpCommandGroupID("other")
	root.SetCompletionCommandGroupID("other")
	return root
}

func (a *App) setup(cmd *cobra.Command) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	a.cfg = cfg
	a.res = cfg.Resolve()
	if a.flagAPIKey != "" {
		a.res.APIKey, a.res.APIKeySource = a.flagAPIKey, "flag"
	}
	if a.flagBaseURL != "" {
		a.res.BaseURL = a.flagBaseURL
	}
	format := a.res.Output
	if a.flagOutput != "" {
		format = a.flagOutput
	}
	if a.flagJSON {
		format = output.JSON
	}
	if format == "" {
		format = output.Text
	}
	if format != output.Text && format != output.JSON {
		return usageErr(fmt.Errorf("invalid --output %q: use text or json", format))
	}
	a.printer = &output.Printer{Format: format, Out: a.Out, Err: a.Err, Quiet: a.flagQuiet}

	c := &api.Client{
		BaseURL:    a.res.BaseURL,
		APIKey:     a.res.APIKey,
		UserAgent:  "vibetoken-cli/" + a.Version,
		HTTP:       &http.Client{Timeout: a.flagHTTPTimeout},
		MaxRetries: max(a.flagMaxRetries, 0),
		DryRun:     a.flagDryRun,
		DryRunOut:  a.Out,
	}
	if a.flagVerbose {
		c.Log = a.Err
	}
	a.client = c
	return nil
}

// stdinIsTerminal reports whether stdin is an interactive terminal.
func (a *App) stdinIsTerminal() bool {
	f, ok := a.In.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func (a *App) stderrIsTerminal() bool {
	f, ok := a.Err.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// readStdin returns piped stdin, or "" when stdin is a terminal.
func (a *App) readStdin() (string, error) {
	if a.In == nil || a.stdinIsTerminal() {
		return "", nil
	}
	b, err := io.ReadAll(a.In)
	if err != nil {
		return "", fmt.Errorf("read stdin: %w", err)
	}
	return strings.TrimRight(string(b), "\n"), nil
}

func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(n)(cmd, args); err != nil {
			return usageErr(fmt.Errorf("%w\nusage: %s", err, cmd.UseLine()))
		}
		return nil
	}
}

func maxArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.MaximumNArgs(n)(cmd, args); err != nil {
			return usageErr(fmt.Errorf("%w\nusage: %s", err, cmd.UseLine()))
		}
		return nil
	}
}
