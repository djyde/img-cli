package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/djyde/vibetoken-cli/internal/api"
	"github.com/djyde/vibetoken-cli/internal/output"
)

// modalities are the model kinds this CLI supports. Chat completion models
// are not supported yet, so they are hidden.
var modalities = []string{"image", "video", "audio", "3d"}

func (a *App) newModelsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "models",
		Aliases: []string{"model"},
		Short:   "Browse models, their parameters, and pricing",
	}
	cmd.AddCommand(a.newModelsListCmd(), a.newModelsGetCmd(), a.newModelsSchemaCmd(), a.newModelsPricingCmd(), a.newModelsPopularCmd())
	return cmd
}

// openAIModel is one entry of GET /v1/models.
type openAIModel struct {
	ID                  string            `json:"id"`
	OwnedBy             string            `json:"owned_by"`
	Modality            string            `json:"modality"`
	OfficialName        string            `json:"official_name"`
	Aliases             []string          `json:"aliases"`
	ContextLength       int               `json:"context_length"`
	MaxOutputTokens     int               `json:"max_output_tokens"`
	InputModalities     []string          `json:"input_modalities"`
	SupportedParameters []string          `json:"supported_parameters"`
	Pricing             map[string]string `json:"pricing"`
}

func (a *App) newModelsListCmd() *cobra.Command {
	var modality, provider, search string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List model ids you can pass to -m (GET /v1/models)",
		Long: `List model ids you can pass to -m, with their prices in CNY.
Chat completion models are not supported yet and are not listed.`,
		Example: `  vibetoken models list --modality video
  vibetoken models list --search kling --json`,
		Args: maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if modality != "" && !contains(modalities, modality) {
				return usagef("--modality must be one of %s", strings.Join(modalities, ", "))
			}
			var list struct {
				Data []json.RawMessage `json:"data"`
			}
			if _, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/v1/models", Auth: api.AuthOptional}, &list); err != nil {
				return err
			}
			var raws []json.RawMessage
			var rows []openAIModel
			for _, r := range list.Data {
				var m openAIModel
				if err := json.Unmarshal(r, &m); err != nil {
					return err
				}
				if (modality != "" && m.Modality != modality) || (modality == "" && !contains(modalities, m.Modality)) {
					continue
				}
				if provider != "" && !strings.EqualFold(m.OwnedBy, provider) {
					continue
				}
				if search != "" && !matchesSearch(search, m.ID, m.OfficialName, m.OwnedBy, strings.Join(m.Aliases, " ")) {
					continue
				}
				raws = append(raws, r)
				rows = append(rows, m)
			}
			if a.printer.IsJSON() {
				if raws == nil {
					raws = []json.RawMessage{}
				}
				return a.printer.JSON(raws)
			}
			table := make([][]string, 0, len(rows))
			for _, m := range rows {
				table = append(table, []string{m.ID, m.Modality, m.OwnedBy, formatPricing(m.Pricing)})
			}
			a.printer.Table([]string{"ID", "MODALITY", "PROVIDER", "PRICE (CNY)"}, table)
			a.printer.Infof("%d models", len(rows))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&modality, "modality", "", "only this modality: "+strings.Join(modalities, ", "))
	f.StringVar(&provider, "provider", "", "only this provider, such as ByteDance or Kuaishou")
	f.StringVar(&search, "search", "", "only ids, names, or aliases containing every word")
	return cmd
}

func (a *App) newModelsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <model>",
		Short: "Show a model's catalog entry (GET /v1/models/{id})",
		Long: `Show a model's catalog entry: provider, modality, aliases, and price. The
id may be a VibeToken id, an official name, or an alias. For the request
fields a model accepts, use "vibetoken models schema".`,
		Example: "  vibetoken models get bytedance/seedream-4.0",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var m openAIModel
			resp, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/v1/models/" + args[0], Auth: api.AuthOptional}, &m)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(resp.Body)
			}
			ints := func(n int) string {
				if n == 0 {
					return ""
				}
				return strconv.Itoa(n)
			}
			a.printer.KV([][2]string{
				{"id", m.ID}, {"official_name", m.OfficialName}, {"aliases", strings.Join(m.Aliases, ", ")},
				{"provider", m.OwnedBy}, {"modality", m.Modality},
				{"context_length", ints(m.ContextLength)}, {"max_output_tokens", ints(m.MaxOutputTokens)},
				{"input_modalities", strings.Join(m.InputModalities, ", ")},
				{"supported_parameters", strings.Join(m.SupportedParameters, ", ")},
				{"pricing", formatPricing(m.Pricing)},
			})
			return nil
		},
	}
}

// schemaField is one field of a model's parameter_schema.
type schemaField struct {
	Type     string         `json:"type"`
	Optional *bool          `json:"optional"`
	Default  any            `json:"default"`
	Rules    map[string]any `json:"rules"`
	Items    map[string]any `json:"items"`
	MaxItems any            `json:"max_items"`
}

func (a *App) newModelsSchemaCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "schema <model>",
		Short: "Show the request fields a model accepts",
		Long: `Show the request fields a model (image, video, 3D, audio) accepts:
type, required or optional, default, and allowed values or range. Pass these
fields to "create" with flags, -P key=value, or --body.`,
		Example: `  vibetoken models schema bytedance/seedream-4.0
  vibetoken models schema bytedance/seedance-2-t2v --json`,
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var m struct {
				ID     string `json:"id"`
				Name   string `json:"name"`
				Task   string `json:"task"`
				Schema *struct {
					Fields map[string]schemaField `json:"fields"`
				} `json:"parameter_schema"`
				ParameterSchema json.RawMessage `json:"-"`
			}
			resp, err := a.client.JSON(cmd.Context(), catalogModelRequest(args[0], ""), &m)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				var raw struct {
					ID              string          `json:"id"`
					Name            string          `json:"name"`
					Task            string          `json:"task"`
					Modality        string          `json:"modality"`
					ParameterSchema json.RawMessage `json:"parameter_schema"`
				}
				if err := json.Unmarshal(resp.Body, &raw); err != nil {
					return err
				}
				return a.printer.JSON(raw)
			}
			fmt.Fprintf(a.Out, "%s (%s)\n", m.Name, firstNonEmpty(m.Task, m.ID))
			if m.Schema == nil || len(m.Schema.Fields) == 0 {
				fmt.Fprintln(a.Out, "this model publishes no parameter schema")
				return nil
			}
			names := make([]string, 0, len(m.Schema.Fields))
			for n := range m.Schema.Fields {
				names = append(names, n)
			}
			sort.Slice(names, func(i, j int) bool {
				ri, rj := isRequired(m.Schema.Fields[names[i]]), isRequired(m.Schema.Fields[names[j]])
				if ri != rj {
					return ri
				}
				return names[i] < names[j]
			})
			rows := make([][]string, 0, len(names))
			for _, n := range names {
				f := m.Schema.Fields[n]
				req := "optional"
				if isRequired(f) {
					req = "required"
				}
				def := ""
				if f.Default != nil {
					b, _ := json.Marshal(f.Default)
					def = string(b)
				}
				rows = append(rows, []string{n, f.Type, req, def, describeRules(f)})
			}
			a.printer.Table([]string{"FIELD", "TYPE", "REQUIRED", "DEFAULT", "ALLOWED"}, rows)
			return nil
		},
	}
}

func isRequired(f schemaField) bool { return f.Optional != nil && !*f.Optional }

func describeRules(f schemaField) string {
	var parts []string
	r := f.Rules
	if vals, ok := r["values"].([]any); ok {
		s := make([]string, len(vals))
		for i, v := range vals {
			s[i] = str(v)
		}
		parts = append(parts, strings.Join(s, "|"))
	}
	if lo, hi := r["min"], r["max"]; lo != nil || hi != nil {
		parts = append(parts, fmt.Sprintf("%s..%s", str(lo), str(hi)))
	}
	if v := r["max_length"]; v != nil {
		parts = append(parts, "max length "+str(v))
	}
	maxItems := firstAny(r["max_items"], f.MaxItems)
	if maxItems != nil {
		parts = append(parts, "max items "+str(maxItems))
	}
	if v := r["integer"]; v == true {
		parts = append(parts, "integer")
	}
	return strings.Join(parts, "; ")
}

func (a *App) newModelsPricingCmd() *cobra.Command {
	var modality string
	cmd := &cobra.Command{
		Use:   "pricing [model]",
		Short: "Show prices for one model or all models (CNY)",
		Long: `Show prices for one model or all models, in CNY. The MODEL_ID column
is the catalog's internal id; "vibetoken models list" shows prices next to the
ids you pass to -m.`,
		Example: `  vibetoken models pricing bytedance/seedream-4.0
  vibetoken models pricing --modality video`,
		Args: maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				resp, err := a.client.Do(cmd.Context(), catalogModelRequest(args[0], "/pricing"))
				if err != nil {
					return err
				}
				if a.printer.IsJSON() {
					return a.printer.JSON(resp.Body)
				}
				var p map[string]any
				if err := json.Unmarshal(resp.Body, &p); err != nil {
					return err
				}
				keys := make([]string, 0, len(p))
				for k := range p {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				pairs := make([][2]string, 0, len(keys))
				for _, k := range keys {
					pairs = append(pairs, [2]string{k, str(p[k])})
				}
				a.printer.KV(pairs)
				return nil
			}
			// The endpoint is paginated; read every page.
			var all []map[string]any
			for page := 1; ; page++ {
				var list struct {
					Data       []map[string]any `json:"data"`
					TotalPages int              `json:"total_pages"`
				}
				q := url.Values{"page": {strconv.Itoa(page)}, "per_page": {"100"}}
				if _, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/api/v1/pricing", Query: q, Auth: api.AuthOptional}, &list); err != nil {
					return err
				}
				all = append(all, list.Data...)
				if page >= list.TotalPages || len(list.Data) == 0 {
					break
				}
			}
			var rows []map[string]any
			for _, p := range all {
				if (modality == "" && contains(modalities, str(p["modality"]))) || p["modality"] == modality {
					rows = append(rows, p)
				}
			}
			if a.printer.IsJSON() {
				if rows == nil {
					rows = []map[string]any{}
				}
				return a.printer.JSON(map[string]any{"data": rows})
			}
			table := make([][]string, 0, len(rows))
			for _, p := range rows {
				price := ""
				switch {
				case p["per_generation"] != nil:
					price = str(p["per_generation"]) + " / generation"
				case p["input_per_1m"] != nil || p["output_per_1m"] != nil:
					price = fmt.Sprintf("in %s / out %s per 1M tokens", str(p["input_per_1m"]), str(p["output_per_1m"]))
				default:
					price = fmt.Sprintf("%s / %s", str(p["input_price_per_unit"]), str(p["unit_type"]))
				}
				table = append(table, []string{str(p["model_id"]), output.Truncate(str(p["model_name"]), 50), str(p["modality"]), price})
			}
			a.printer.Table([]string{"MODEL_ID", "NAME", "MODALITY", "PRICE (CNY)"}, table)
			return nil
		},
	}
	cmd.Flags().StringVar(&modality, "modality", "", "only this modality: "+strings.Join(modalities, ", "))
	return cmd
}

func (a *App) newModelsPopularCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "popular",
		Short: "List recommended models",
		Args:  maxArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			var list []map[string]any
			resp, err := a.client.JSON(cmd.Context(), api.Request{Method: http.MethodGet, Path: "/api/v1/models/popular", Auth: api.AuthOptional}, &list)
			if err != nil {
				return err
			}
			if a.printer.IsJSON() {
				return a.printer.JSON(resp.Body)
			}
			rows := make([][]string, 0, len(list))
			for _, m := range list {
				rows = append(rows, []string{str(m["name"]), str(m["modality"]), str(m["task"]), str(m["provider"])})
			}
			a.printer.Table([]string{"NAME", "MODALITY", "TASK", "PROVIDER"}, rows)
			return nil
		},
	}
}

// catalogModelRequest addresses /api/v1/models/{id}, which needs the slash in
// a VibeToken id encoded as %2F.
func catalogModelRequest(id, suffix string) api.Request {
	return api.Request{Method: http.MethodGet, Path: "/api/v1/models/" + url.PathEscape(id) + suffix, Auth: api.AuthOptional}
}

func formatPricing(p map[string]string) string {
	if len(p) == 0 {
		return ""
	}
	if v := p["per_generation"]; v != "" {
		return v + " / " + firstNonEmpty(p["unit"], "generation")
	}
	if p["prompt"] != "" || p["completion"] != "" {
		return fmt.Sprintf("in %s / out %s per %s", p["prompt"], p["completion"], firstNonEmpty(p["unit"], "1M tokens"))
	}
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+p[k])
	}
	return strings.Join(parts, " ")
}

func matchesSearch(query string, fields ...string) bool {
	hay := strings.ToLower(strings.Join(fields, " "))
	for _, w := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
