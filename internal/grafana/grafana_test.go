package grafana

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const dashboardJSON = `{
  "dashboard": {
    "title": "Prometheus Overview",
    "panels": [
      {"title": "QPS", "targets": [{"expr": "sum(rate(prometheus_http_requests_total[5m]))"}]},
      {"type": "row", "panels": [
        {"title": "Smoothed load", "targets": [{"expr": "holt_winters(node_load1[10m:1m], 0.5, 0.5)"}]}
      ]}
    ],
    "templating": {"list": [
      {"name": "job", "query": "label_values(up, job)"},
      {"name": "ds", "query": {"query": "prometheus_build_info"}}
    ]}
  }
}`

func newServer(t *testing.T, alertStatus int) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"uid":"abc","title":"Prometheus Overview"}]`))
	})
	mux.HandleFunc("/api/dashboards/uid/abc", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(dashboardJSON))
	})
	mux.HandleFunc("/api/v1/provisioning/alert-rules", func(w http.ResponseWriter, r *http.Request) {
		if alertStatus != http.StatusOK {
			w.WriteHeader(alertStatus)
			return
		}
		w.Write([]byte(`[{"title":"SLO burn","data":[{"model":{"expr":"1 - avail"}},{"model":{"expr":""}}]}]`))
	})
	return httptest.NewServer(mux)
}

func TestQueriesWalksPanelsVariablesAndAlerts(t *testing.T) {
	srv := newServer(t, http.StatusOK)
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	got, err := c.Queries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := 5 // 2 panels (one nested in a row) + 2 variables + 1 alert expr
	if len(got) != want {
		t.Fatalf("got %d queries, want %d: %+v", len(got), want, got)
	}
}

func TestQueriesToleratesMissingAlertAPI(t *testing.T) {
	srv := newServer(t, http.StatusNotFound)
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	got, err := c.Queries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("got %d queries, want 4 (dashboards only)", len(got))
	}
}
