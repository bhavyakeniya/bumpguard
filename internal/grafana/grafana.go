// Package grafana pulls every PromQL expression out of a Grafana instance:
// dashboard panels, template variables, and provisioned alert rules.
package grafana

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// Query is one PromQL expression and where it lives.
type Query struct {
	Expr   string
	Source string // e.g. `dashboard "Prometheus Overview", panel "QPS"`
}

// Client talks to the Grafana HTTP API.
type Client struct {
	BaseURL string
	Token   string // service account token; empty for anonymous instances
	HTTP    *http.Client
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	httpc := c.HTTP
	if httpc == nil {
		httpc = http.DefaultClient
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return fmt.Errorf("grafana %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &StatusError{Path: path, Code: resp.StatusCode}
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// StatusError reports a non-200 Grafana response.
type StatusError struct {
	Path string
	Code int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("grafana %s: status %d", e.Path, e.Code)
}

// Queries returns every PromQL expression in the instance.
func (c *Client) Queries(ctx context.Context) ([]Query, error) {
	var out []Query

	var hits []struct {
		UID   string `json:"uid"`
		Title string `json:"title"`
	}
	if err := c.get(ctx, "/api/search?type=dash-db&limit=5000", &hits); err != nil {
		return nil, err
	}
	for _, h := range hits {
		var body struct {
			Dashboard map[string]any `json:"dashboard"`
		}
		if err := c.get(ctx, "/api/dashboards/uid/"+url.PathEscape(h.UID), &body); err != nil {
			return nil, err
		}
		out = append(out, dashboardQueries(h.Title, body.Dashboard)...)
	}

	alerts, err := c.alertRuleQueries(ctx)
	if err != nil {
		// Older Grafana or no permission for provisioning API: report
		// dashboards anyway, the caller decides how loudly to warn.
		var se *StatusError
		if errors.As(err, &se) && (se.Code == http.StatusNotFound || se.Code == http.StatusForbidden || se.Code == http.StatusUnauthorized) {
			return out, nil
		}
		return nil, err
	}
	return append(out, alerts...), nil
}

func (c *Client) alertRuleQueries(ctx context.Context) ([]Query, error) {
	var rules []struct {
		Title string `json:"title"`
		Data  []struct {
			Model struct {
				Expr string `json:"expr"`
			} `json:"model"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/api/v1/provisioning/alert-rules", &rules); err != nil {
		return nil, err
	}
	var out []Query
	for _, r := range rules {
		for _, d := range r.Data {
			if d.Model.Expr != "" {
				out = append(out, Query{Expr: d.Model.Expr, Source: fmt.Sprintf("alert rule %q", r.Title)})
			}
		}
	}
	return out, nil
}

// dashboardQueries walks panels (including panels nested in rows) and
// template variables.
func dashboardQueries(title string, dash map[string]any) []Query {
	var out []Query
	var walkPanels func(panels []any)
	walkPanels = func(panels []any) {
		for _, p := range panels {
			panel, ok := p.(map[string]any)
			if !ok {
				continue
			}
			panelTitle, _ := panel["title"].(string)
			if targets, ok := panel["targets"].([]any); ok {
				for _, t := range targets {
					target, ok := t.(map[string]any)
					if !ok {
						continue
					}
					if expr, ok := target["expr"].(string); ok && expr != "" {
						out = append(out, Query{
							Expr:   expr,
							Source: fmt.Sprintf("dashboard %q, panel %q", title, panelTitle),
						})
					}
				}
			}
			if nested, ok := panel["panels"].([]any); ok {
				walkPanels(nested)
			}
		}
	}
	if panels, ok := dash["panels"].([]any); ok {
		walkPanels(panels)
	}
	if templating, ok := dash["templating"].(map[string]any); ok {
		if list, ok := templating["list"].([]any); ok {
			for _, v := range list {
				variable, ok := v.(map[string]any)
				if !ok {
					continue
				}
				name, _ := variable["name"].(string)
				switch q := variable["query"].(type) {
				case string:
					if q != "" {
						out = append(out, Query{Expr: q, Source: fmt.Sprintf("dashboard %q, variable %q", title, name)})
					}
				case map[string]any:
					if expr, ok := q["query"].(string); ok && expr != "" {
						out = append(out, Query{Expr: expr, Source: fmt.Sprintf("dashboard %q, variable %q", title, name)})
					}
				}
			}
		}
	}
	return out
}
