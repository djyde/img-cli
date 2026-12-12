package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/djyde/img-cli/internal/config"
	"github.com/djyde/img-cli/internal/engine"
	"github.com/djyde/img-cli/internal/gen"
	"github.com/djyde/img-cli/internal/provider"
	"github.com/djyde/img-cli/internal/tmpl"
	"github.com/djyde/img-cli/providers"
)

func (a *App) newProviderCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "provider", Short: "Install providers and save their API keys"}

	var yes bool
	add := &cobra.Command{
		Use:   "add <name|owner/repo|file|url>",
		Short: "Install a provider file",
		Long: `Install a provider file into the providers directory. A bare name installs
an official provider (` + strings.Join(officialNames(), ", ") + `). owner/repo installs
` + repoFile + ` from that GitHub repository; add a path to pick another file
and @tag, @branch, or @commit to pick a version. A local .toml file or an
https:// URL works too.

Before installing a file from GitHub or a URL, add shows where it sends your
API key and asks to continue; --yes skips the question. The key is only ever
sent to the hosts the file declares. Installing a provider that extends
another does not install the parent; add it too.`,
		Example: `  ` + config.App + ` provider add vibetoken
  ` + config.App + ` provider add someone/img-cli-acme
  ` + config.App + ` provider add someone/providers/acme.toml@v1.2.0
  ` + config.App + ` provider add ./my-provider.toml
  ` + config.App + ` provider add https://example.com/grsai.toml`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return a.addProvider(cmd.Context(), args[0], yes) },
	}
	add.Flags().BoolVarP(&yes, "yes", "y", false, "install a file from GitHub or a URL without asking")

	var updateYes bool
	update := &cobra.Command{
		Use:   "update [name...]",
		Short: "Fetch installed providers again from where they came from",
		Long: `Fetch installed providers again from the source they were added from: the
official file in this build, the GitHub repository at its tag or default
branch, the URL, or the local file. Without names, every installed provider
is updated. A file whose API key hosts changed asks again before it is
replaced; --yes skips the question.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.updateProviders(cmd.Context(), args, updateYes)
		},
	}
	update.Flags().BoolVarP(&updateYes, "yes", "y", false, "accept changed API key hosts without asking")

	list := &cobra.Command{
		Use:   "list",
		Short: "List installed providers",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			set, err := a.providers()
			if err != nil {
				return err
			}
			type row struct {
				Name     string `json:"name"`
				Title    string `json:"title"`
				BaseURL  string `json:"base_url"`
				Key      string `json:"key"`
				Default  bool   `json:"default"`
				Source   string `json:"source,omitempty"`
				Commit   string `json:"commit,omitempty"`
				Problems string `json:"error,omitempty"`
			}
			var rows []row
			for _, n := range set.Names() {
				r := row{Name: n, Default: n == a.cfg.DefaultProvider}
				if data, err := os.ReadFile(set[n].Path); err == nil {
					r.Source, r.Commit = readSource(data)
				}
				p, err := set.Resolve(n)
				if err != nil {
					r.Problems = err.Error()
				} else {
					r.Title = p.DisplayName()
					r.BaseURL, _ = p.HostURL(a.cfg.Hosts[n])
					_, r.Key = a.cfg.Key(n, p.Auth.Env)
				}
				rows = append(rows, r)
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(rows)
			}
			if len(rows) == 0 {
				a.printer.Infof("no providers installed; try: %s provider add vibetoken", config.App)
				return nil
			}
			var table [][]string
			for _, r := range rows {
				name := r.Name
				if r.Default {
					name += " *"
				}
				key := r.Key
				if key == "" {
					key = "none"
				}
				table = append(table, []string{name, r.Title, r.BaseURL, key, r.Problems})
			}
			a.printer.Table([]string{"NAME", "TITLE", "BASE URL", "KEY", ""}, table)
			return nil
		},
	}

	remove := &cobra.Command{
		Use:   "remove <name>",
		Short: "Uninstall a provider and delete its saved key",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			dir, err := config.ProvidersDir()
			if err != nil {
				return err
			}
			p := filepath.Join(dir, args[0]+".toml")
			if err := os.Remove(p); errors.Is(err, os.ErrNotExist) {
				return usagef("provider %q is not installed", args[0])
			} else if err != nil {
				return err
			}
			if err := a.cfg.DeleteKey(args[0]); err != nil {
				return err
			}
			if cache, err := config.CacheDir(args[0]); err == nil {
				_ = os.RemoveAll(cache)
			}
			a.printer.Infof("removed %s", args[0])
			return nil
		},
	}

	login := &cobra.Command{
		Use:   "login <name>",
		Short: "Save a provider's API key",
		Long: `Save a provider's API key in the config file, readable only by you
(mode 0600). The key is read from a hidden prompt, or from stdin when piped.

Keys are looked up in $IMG_CLI_<NAME>_KEY, then the provider's own variable
(auth.env), then the config file.`,
		Example: `  ` + config.App + ` provider login vibetoken
  echo "$KEY" | ` + config.App + ` provider login grsai`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			set, err := a.providers()
			if err != nil {
				return err
			}
			if _, ok := set[name]; !ok {
				return usagef("provider %q is not installed; install it with: %s provider add %s", name, config.App, name)
			}
			p, err := set.Resolve(name)
			if err != nil {
				return err
			}
			key, err := a.readKey(cmd.Context(), p)
			if err != nil {
				return err
			}
			if err := a.cfg.SaveKey(name, key); err != nil {
				return err
			}
			path, _ := config.Path()
			a.printer.Infof("saved the %s API key to %s", name, path)
			return nil
		},
	}
	// --file chose the config file over the keychain; keys now always go there.
	login.Flags().Bool("file", false, "")
	_ = login.Flags().MarkHidden("file")

	logout := &cobra.Command{
		Use:   "logout <name>",
		Short: "Delete a provider's saved API key",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if err := a.cfg.DeleteKey(args[0]); err != nil {
				return err
			}
			a.printer.Infof("deleted the saved %s API key", args[0])
			return nil
		},
	}

	def := &cobra.Command{
		Use:   "default <name>",
		Short: "Use this provider when -m names only a model",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if _, err := a.engine(args[0], false); err != nil {
				return err
			}
			a.cfg.DefaultProvider = args[0]
			return a.cfg.Save()
		},
	}

	host := &cobra.Command{
		Use:   "host <name> [host]",
		Short: "Show or pick a provider's host, such as a regional one",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(_ *cobra.Command, args []string) error {
			e, err := a.engine(args[0], false)
			if err != nil {
				return err
			}
			p := e.Provider
			if len(args) == 1 {
				cur := a.cfg.Hosts[p.Name]
				for _, h := range append([]string{"default"}, p.HostNames()...) {
					u, _ := p.HostURL(h)
					mark := " "
					if h == cur || (cur == "" && h == "default") {
						mark = "*"
					}
					fmt.Fprintf(a.Out, "%s %-8s %s\n", mark, h, u)
				}
				if strings.HasPrefix(cur, "https://") {
					fmt.Fprintf(a.Out, "* %-8s %s\n", "custom", cur)
				}
				return nil
			}
			if _, err := p.HostURL(args[1]); err != nil {
				return usageErr(err)
			}
			if a.cfg.Hosts == nil {
				a.cfg.Hosts = map[string]string{}
			}
			if args[1] == "default" {
				delete(a.cfg.Hosts, p.Name)
			} else {
				a.cfg.Hosts[p.Name] = args[1]
			}
			return a.cfg.Save()
		},
	}

	cmd.AddCommand(add, update, list, remove, login, logout, def, host)
	return cmd
}

func officialNames() []string {
	entries, _ := providers.Files.ReadDir(".")
	var names []string
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), ".toml"))
	}
	return names
}

func (a *App) addProvider(ctx context.Context, arg string, yes bool) error {
	spec, err := sourceSpec(arg)
	if err != nil {
		return err
	}
	p, _, err := a.install(ctx, spec, yes, false)
	if err != nil {
		return err
	}
	a.printer.Infof("installed %s", p.Name)
	if p.Extends != "" {
		if set, _ := a.providers(); set[p.Extends] == nil {
			a.printer.Infof("%s extends %s; install it too: %s provider add %s", p.Name, p.Extends, config.App, p.Extends)
		}
	}
	if a.cfg.DefaultProvider == "" {
		a.cfg.DefaultProvider = p.Name
		if err := a.cfg.Save(); err != nil {
			return err
		}
	}
	a.printer.Infof("next: %s provider login %s", config.App, p.Name)
	return nil
}

func (a *App) updateProviders(ctx context.Context, names []string, yes bool) error {
	set, err := a.providers()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		names = set.Names()
	}
	var failed error
	for _, n := range names {
		p := set[n]
		if p == nil {
			return usagef("provider %q is not installed", n)
		}
		data, err := os.ReadFile(p.Path)
		if err != nil {
			return err
		}
		spec, before := readSource(data)
		if spec == "" {
			a.printer.Infof("%s: no source recorded; add it again to update it later", n)
			continue
		}
		_, changed, err := a.install(ctx, spec, yes, true)
		switch {
		case err != nil:
			a.printer.Infof("%s: %v", n, err)
			failed = err
		case !changed:
			a.printer.Infof("%s is up to date", n)
		default:
			after, _ := os.ReadFile(p.Path)
			_, commit := readSource(after)
			if before != "" && commit != "" && before != commit {
				a.printer.Infof("updated %s (%s → %s)", n, shortSHA(before), shortSHA(commit))
			} else {
				a.printer.Infof("updated %s", n)
			}
		}
	}
	return failed
}

func (a *App) readKey(ctx context.Context, p *provider.Provider) (string, error) {
	var key string
	if f, ok := a.In.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		hint := ""
		if p.Auth.KeyURL != "" {
			hint = " from " + p.Auth.KeyURL
		}
		fmt.Fprintf(a.Err, "Paste your %s API key%s (input is hidden): ", p.DisplayName(), hint)
		state, err := term.GetState(int(f.Fd()))
		if err != nil {
			return "", err
		}
		key, err = readPrompt(ctx, func() (string, error) {
			b, err := term.ReadPassword(int(f.Fd()))
			return string(b), err
		})
		fmt.Fprintln(a.Err)
		if ctx.Err() != nil {
			// ReadPassword hid the input and was cut off before turning echo back on.
			_ = term.Restore(int(f.Fd()), state)
		}
		if err != nil {
			return "", err
		}
	} else {
		b, err := io.ReadAll(io.LimitReader(a.In, 8192))
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		key = string(b)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return "", usagef("no API key given")
	}
	return key, nil
}

func (a *App) newModelsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "models", Short: "List models and what they support"}

	var provName, kind string
	list := &cobra.Command{
		Use:   "list",
		Short: "List the models of installed providers",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			set, err := a.providers()
			if err != nil {
				return err
			}
			names := set.Names()
			if provName != "" {
				names = []string{provName}
			}
			type row struct {
				Model string `json:"model"`
				Kind  string `json:"kind"`
				API   string `json:"api"`
			}
			var rows []row
			for _, n := range names {
				e, err := a.engine(n, false)
				if err != nil {
					return err
				}
				models, err := e.Models(cmd.Context())
				if err != nil {
					a.printer.Infof("warning: %v", err)
				}
				for _, m := range models {
					if kind == "" || m.Kind == kind {
						rows = append(rows, row{n + ":" + m.ID, m.Kind, m.API})
					}
				}
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(rows)
			}
			var table [][]string
			for _, r := range rows {
				table = append(table, []string{r.Model, r.Kind, r.API})
			}
			a.printer.Table([]string{"MODEL", "KIND", "API"}, table)
			return nil
		},
	}
	list.Flags().StringVar(&provName, "provider", "", "only this provider")
	list.Flags().StringVar(&kind, "kind", "", "only this kind: image, video, speech, or music")

	show := &cobra.Command{
		Use:     "show <provider:model>",
		Short:   "Show which flags a model supports",
		Example: `  ` + config.App + ` models show vibetoken:bytedance/seedance-2-t2v`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			prov, id, err := a.splitModel(args[0])
			if err != nil {
				return err
			}
			e, err := a.engine(prov, false)
			if err != nil {
				return err
			}
			m, err := e.Model(cmd.Context(), id)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(m)
			}
			a.printer.KV([][2]string{{"model", prov + ":" + m.ID}, {"kind", m.Kind}, {"api", m.API}})
			if m.Supports == nil {
				fmt.Fprintln(a.Out, "supports: not declared; flags are sent unchecked")
				return nil
			}
			var keys []string
			for k := range m.Supports {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			var table [][]string
			for _, k := range keys {
				table = append(table, []string{gen.ParamLabel(k), describe(m.Supports[k])})
			}
			fmt.Fprintln(a.Out)
			a.printer.Table([]string{"FLAG", "VALUES"}, table)
			return nil
		},
	}

	refresh := &cobra.Command{
		Use:   "refresh [provider]",
		Short: "Forget cached model lists and parameters",
		Args:  cobra.MaximumNArgs(1),
	}
	refresh.RunE = func(_ *cobra.Command, args []string) error {
		set, err := a.providers()
		if err != nil {
			return err
		}
		names := set.Names()
		if len(args) == 1 {
			names = args
		}
		for _, n := range names {
			if d, err := config.CacheDir(n); err == nil {
				if err := os.RemoveAll(d); err != nil {
					return err
				}
			}
		}
		return nil
	}

	cmd.AddCommand(list, show, refresh)
	return cmd
}

func describe(v any) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "any"
		}
		return "no"
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = tmpl.Text(e)
		}
		return strings.Join(parts, ", ")
	case string:
		if strings.Contains(x, "..") {
			return strings.Replace(x, "..", " to ", 1)
		}
		return x
	}
	if tmpl.Text(v) == "1" {
		return "1 file"
	}
	return "up to " + tmpl.Text(v) + " files"
}

func (a *App) newTaskCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "Check, wait for, and list tasks"}

	var getOut string
	get := &cobra.Command{
		Use:   "get <task>",
		Short: "Show a task, checking the provider when it is unfinished",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, e, err := a.loadTask(args[0])
			if err != nil {
				return err
			}
			if !t.Done() {
				if t, err = e.Poll(cmd.Context(), t); err != nil {
					return err
				}
			}
			return a.finish(cmd.Context(), e, t, &waitOpts{noWait: true, out: getOut})
		},
	}
	get.Flags().StringVarP(&getOut, "out", "o", "", "save results into this directory or file")

	var w waitOpts
	wait := &cobra.Command{
		Use:   "wait <task>",
		Short: "Wait for a task to finish",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			t, e, err := a.loadTask(args[0])
			if err != nil {
				return err
			}
			return a.finish(cmd.Context(), e, t, &w)
		},
	}
	w.register(wait.Flags(), false)

	var limit int
	list := &cobra.Command{
		Use:   "list",
		Short: "List recent tasks",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			tasks, err := config.ListTasks()
			if err != nil {
				return err
			}
			if limit > 0 && len(tasks) > limit {
				tasks = tasks[:limit]
			}
			if a.printer.IsJSON() {
				if tasks == nil {
					tasks = []*gen.Task{}
				}
				return a.printer.JSON(tasks)
			}
			var table [][]string
			for _, t := range tasks {
				table = append(table, []string{t.ID, t.Created.Local().Format("2006-01-02 15:04"), t.Provider + ":" + t.Model, t.Status})
			}
			a.printer.Table([]string{"TASK", "CREATED", "MODEL", "STATUS"}, table)
			return nil
		},
	}
	list.Flags().IntVar(&limit, "limit", 20, "how many tasks to show (0 for all)")

	cmd.AddCommand(get, wait, list)
	return cmd
}

func (a *App) loadTask(id string) (*gen.Task, *engine.Engine, error) {
	t, err := config.LoadTask(id)
	if err != nil {
		return nil, nil, err
	}
	e, err := a.engine(t.Provider, true)
	if err != nil {
		return nil, nil, err
	}
	if t.Host != a.cfg.Hosts[t.Provider] {
		if u, err := e.Provider.HostURL(t.Host); err == nil {
			e.Client.BaseURL = u
		}
	}
	return t, e, nil
}

func (a *App) newVoicesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "voices <provider|provider:model>",
		Short: "List the voices to pass to --voice",
		Long: `List the voices to pass to --voice. A provider that can list the voices
of your account, including the ones you cloned or designed, shows them all;
otherwise give a model to see the voices it lists.`,
		Example: `  ` + config.App + ` voices elevenlabs
  ` + config.App + ` voices vibetoken:minimax/speech-2.8-hd`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			prov, modelID, _ := strings.Cut(args[0], ":")
			e, err := a.engine(prov, false)
			if err != nil {
				return err
			}
			var voices []engine.Voice
			if e.Provider.Voices != nil {
				if err := a.requireKey(e); err != nil {
					return err
				}
				if voices, err = e.Voices(cmd.Context()); err != nil {
					return err
				}
			} else {
				if modelID == "" {
					return usagef("%s cannot list voices; give a model to see the voices it lists: %s voices %s:<model>", prov, config.App, prov)
				}
				m, err := e.Model(cmd.Context(), modelID)
				if err != nil {
					return err
				}
				list, ok := m.Supports[gen.ParamVoice].([]any)
				if !ok {
					return usagef("%s:%s does not list its voices; see the vendor's documentation for voice ids", prov, m.ID)
				}
				for _, v := range list {
					voices = append(voices, engine.Voice{ID: tmpl.Text(v)})
				}
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(voices)
			}
			var table [][]string
			for _, v := range voices {
				table = append(table, []string{v.ID, v.Name})
			}
			a.printer.Table([]string{"VOICE", "NAME"}, table)
			return nil
		},
	}
}

func (a *App) newBalanceCmd() *cobra.Command {
	var provName string
	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Show account balances",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			set, err := a.providers()
			if err != nil {
				return err
			}
			names := set.Names()
			if provName != "" {
				names = []string{provName}
			}
			type row struct {
				Provider string `json:"provider"`
				Amount   string `json:"amount,omitempty"`
				Currency string `json:"currency,omitempty"`
				Error    string `json:"error,omitempty"`
			}
			var rows []row
			for _, n := range names {
				r := row{Provider: n}
				e, err := a.engine(n, true)
				if err == nil {
					r.Amount, r.Currency, err = e.Balance(cmd.Context())
				}
				switch {
				case errors.Is(err, errors.ErrUnsupported):
					r.Error = "the provider file has no [balance]"
				case err != nil:
					if provName != "" {
						return err
					}
					r.Error = err.Error()
				}
				rows = append(rows, r)
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(rows)
			}
			var table [][]string
			for _, r := range rows {
				table = append(table, []string{r.Provider, money(r.Amount), r.Currency, r.Error})
			}
			a.printer.Table([]string{"PROVIDER", "BALANCE", "CURRENCY", ""}, table)
			return nil
		},
	}
	cmd.Flags().StringVar(&provName, "provider", "", "only this provider")
	return cmd
}
