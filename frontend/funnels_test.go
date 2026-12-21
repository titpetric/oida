package frontend_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/titpetric/oida"
	"github.com/titpetric/oida/model"
)

// readFunnelBody reads a rendered page.
func readFunnelBody(t *testing.T, response *http.Response) string {
	t.Helper()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(body)
}

// funnelTracer returns a tracer holding one article:read to user:login
// session.
func funnelTracer(t *testing.T) *oida.Tracer {
	t.Helper()

	tracer, clock := newTestTracer(t, func(o *oida.Options) { o.Collect = true })
	base := clock.Now().UnixMilli() - 2000
	session := "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	for i, step := range []string{"article:read", "user:login"} {
		_, err := tracer.Record(context.Background(), oida.Transaction{
			SessionID: session,
			Name:      "pageload /" + step,
			StartedAt: float64(base + int64(i)*1000),
			Duration:  10,
			Attributes: oida.Attributes{
				model.AttrFunnelStep: step,
			},
			HTTP: &model.HTTPInfo{Method: "GET", URI: "/" + step, Host: "example.com"},
		})
		if err != nil {
			t.Fatalf("record %s: %v", step, err)
		}
	}
	return tracer
}

// TestFunnelsJSON renders the aggregate graph.
func TestFunnelsJSON(t *testing.T) {
	tracer := funnelTracer(t)
	server := httptest.NewServer(tracer)

	response, err := server.Client().Get(server.URL + oida.DefaultPath + "/funnels?format=json")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the route answered %d", response.StatusCode)
	}

	var funnel model.Funnel
	if err := json.NewDecoder(response.Body).Decode(&funnel); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if funnel.Sessions != 1 || len(funnel.Steps) != 2 || len(funnel.Edges) != 1 {
		t.Fatalf("unexpected graph: %+v", funnel)
	}
	if funnel.Edges[0].From != "article:read" || funnel.Edges[0].To != "user:login" {
		t.Fatalf("unexpected graph: %+v", funnel)
	}
}

// TestFunnelsHTML renders the DAG and its tables.
func TestFunnelsHTML(t *testing.T) {
	tracer := funnelTracer(t)
	server := httptest.NewServer(tracer)

	response, err := server.Client().Get(server.URL + oida.DefaultPath + "/funnels")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()
	body := readFunnelBody(t, response)

	for _, want := range []string{"funnel-graph", "article:read", "user:login", "transitions"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the page is missing %q", want)
		}
	}
}

// TestFunnelsText renders the graph as plain text.
func TestFunnelsText(t *testing.T) {
	tracer := funnelTracer(t)
	server := httptest.NewServer(tracer)

	request, _ := http.NewRequest(http.MethodGet, server.URL+oida.DefaultPath+"/funnels?format=text", nil)
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()

	body := readFunnelBody(t, response)
	if !strings.Contains(body, "Funnel (1 session, 2 steps, 1 transition)") || !strings.Contains(body, "article:read") {
		t.Fatalf("unexpected text: %s", body)
	}
}

// TestFunnelsEmpty renders how to record a step.
func TestFunnelsEmpty(t *testing.T) {
	tracer, _ := newTestTracer(t, nil)
	server := httptest.NewServer(tracer)

	response, err := server.Client().Get(server.URL + oida.DefaultPath + "/funnels")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()

	body := readFunnelBody(t, response)
	if !strings.Contains(body, "No funnel steps recorded") || !strings.Contains(body, "data-oida-event") {
		t.Fatalf("unexpected empty state: %s", body)
	}
}

// TestFunnelsHostFilter narrows JSON, HTML and text to one host and keeps the
// host filter on the page's own links.
func TestFunnelsHostFilter(t *testing.T) {
	tracer, clock := newTestTracer(t, func(o *oida.Options) { o.Collect = true })
	base := clock.Now().UnixMilli() - 5000
	record := func(session, host string, offset int64, steps ...string) {
		t.Helper()
		for i, step := range steps {
			attrs := oida.Attributes{model.AttrFunnelStep: step}
			_, err := tracer.Record(context.Background(), oida.Transaction{
				SessionID:  session,
				Name:       "pageload " + step,
				StartedAt:  float64(base + offset + int64(i)*10),
				Duration:   10,
				Attributes: attrs,
				HTTP:       &model.HTTPInfo{Method: "GET", URI: "/" + step, Host: host},
			})
			if err != nil {
				t.Fatalf("record %s: %v", step, err)
			}
		}
	}
	record("01ARZ3NDEKTSV4RRFFQ69G5FAV", "example.com", 0, "article:read", "user:login")
	record("01ARZ3NDEKTSV4RRFFQ69G5FAW", "example.com", 1000, "article:read", "user:login")
	record("01ARZ3NDEKTSV4RRFFQ69G5FAX", "other.example", 2000, "checkout:only")
	server := httptest.NewServer(tracer)
	defer server.Close()

	response, err := server.Client().Get(server.URL + oida.DefaultPath + "/funnels?format=json&host=example.com")
	if err != nil {
		t.Fatalf("get json: %v", err)
	}
	defer response.Body.Close()
	var funnel model.Funnel
	if err := json.NewDecoder(response.Body).Decode(&funnel); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if funnel.Sessions != 2 || len(funnel.Steps) != 2 || len(funnel.Edges) != 1 || funnel.Edges[0].Sessions != 2 {
		t.Fatalf("unexpected filtered graph: %+v", funnel)
	}

	html, err := server.Client().Get(server.URL + oida.DefaultPath + "/funnels?host=example.com")
	if err != nil {
		t.Fatalf("get html: %v", err)
	}
	body := readFunnelBody(t, html)
	html.Body.Close()
	if strings.Contains(body, "checkout:only") {
		t.Fatalf("the host filter leaked another host: %s", body)
	}
	if !strings.Contains(body, "/funnels?host=example.com") {
		t.Fatalf("the filtered page lost its host links")
	}

	text, err := server.Client().Get(server.URL + oida.DefaultPath + "/funnels?format=text&host=other.example")
	if err != nil {
		t.Fatalf("get text: %v", err)
	}
	body = readFunnelBody(t, text)
	text.Body.Close()
	if !strings.Contains(body, "checkout:only") || strings.Contains(body, "article:read") {
		t.Fatalf("unexpected filtered text: %s", body)
	}
}
