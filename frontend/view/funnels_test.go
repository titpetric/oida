package view

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/titpetric/oida/model"
)

// testFunnel returns two steps and the transition between them.
func testFunnel() model.Funnel {
	return model.Funnel{
		Sessions: 2,
		Steps: []model.FunnelNode{
			{Name: "article:read", Count: 2, Sessions: 2, Host: "example.com", Route: "/article"},
			{Name: "user:login", Count: 1, Sessions: 1, Host: "example.com", Route: "/login"},
		},
		Edges: []model.FunnelEdge{
			{From: "article:read", To: "user:login", Count: 1, Sessions: 1, MedianDuration: 1000000000},
		},
	}
}

// TestFunnelsURL records the page link.
func TestFunnelsURL(t *testing.T) {
	page := Page{Path: "/debug/oida"}
	if got := page.FunnelsURL(); got != "/debug/oida/funnels" {
		t.Fatalf("FunnelsURL is %q", got)
	}
	page.Host = "example.com"
	if got, want := page.FunnelsURL(), "/debug/oida/funnels?host=example.com"; got != want {
		t.Fatalf("FunnelsURL is %q, want %q", got, want)
	}
}

// TestNewFunnelGraph places each step in its own column.
func TestNewFunnelGraph(t *testing.T) {
	graph := NewFunnelGraph(testFunnel())
	if len(graph.Nodes) != 2 || len(graph.Edges) != 1 {
		t.Fatalf("unexpected graph: %+v", graph)
	}
	if graph.Nodes[0].X >= graph.Nodes[1].X {
		t.Fatalf("the steps did not take separate columns: %+v", graph.Nodes)
	}
	if graph.Width <= 0 || graph.Height <= 0 {
		t.Fatalf("unexpected size: %+v", graph)
	}
	for _, box := range graph.Nodes {
		if strings.Contains(box.Caption, "1 visits") || strings.Contains(box.Caption, "1 sessions") {
			t.Fatalf("unpluralized caption: %q", box.Caption)
		}
	}
}

// TestNewFunnelGraphCycle lays a cycle out left to right and arcs the return
// edge above the boxes instead of overlapping them.
func TestNewFunnelGraphCycle(t *testing.T) {
	funnel := model.Funnel{
		Steps: []model.FunnelNode{
			{Name: "loop:a", Count: 2, Sessions: 1},
			{Name: "loop:b", Count: 1, Sessions: 1},
		},
		Edges: []model.FunnelEdge{
			{From: "loop:a", To: "loop:b", Count: 1, Sessions: 1},
			{From: "loop:b", To: "loop:a", Count: 1, Sessions: 1},
		},
	}
	graph := NewFunnelGraph(funnel)
	if len(graph.Nodes) != 2 || len(graph.Edges) != 2 {
		t.Fatalf("unexpected graph: %+v", graph)
	}
	if graph.Nodes[0].X >= graph.Nodes[1].X {
		t.Fatalf("a cycle stayed in one column: %+v", graph.Nodes)
	}
	back := graph.Edges[1]
	if strings.Contains(back.Path, "C") == false || back.Path == graph.Edges[0].Path {
		t.Fatalf("the back edge was not routed apart: %+v", graph.Edges)
	}
}

// TestFunnelDepthsCycle assigns each step a following column.
func TestFunnelDepthsCycle(t *testing.T) {
	funnel := model.Funnel{
		Steps: []model.FunnelNode{
			{Name: "root"},
			{Name: "a"},
			{Name: "b"},
			{Name: "c"},
		},
		Edges: []model.FunnelEdge{
			{From: "root", To: "a"},
			{From: "a", To: "b"},
			{From: "b", To: "a"},
			{From: "a", To: "c"},
		},
	}

	depths := funnelDepths(funnel)
	if depths["root"] != 0 || depths["a"] != 1 || depths["b"] != 2 || depths["c"] != 2 {
		t.Fatalf("unexpected depths: %+v", depths)
	}
}

// TestFunnelDepthsPureCycle starts the cycle in column zero.
func TestFunnelDepthsPureCycle(t *testing.T) {
	funnel := model.Funnel{
		Steps: []model.FunnelNode{
			{Name: "a"},
			{Name: "b"},
		},
		Edges: []model.FunnelEdge{
			{From: "a", To: "b"},
			{From: "b", To: "a"},
		},
	}
	depths := funnelDepths(funnel)
	if depths["a"] != 0 || depths["b"] != 1 {
		t.Fatalf("unexpected depths: %+v", depths)
	}
}

// TestFunnels renders the page.
func TestFunnels(t *testing.T) {
	var buffer bytes.Buffer
	page := Page{Path: "/debug/oida", Snapshot: model.Snapshot{Service: "test"}}
	if err := Funnels(context.Background(), &buffer, page, testFunnel()); err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{"funnel-graph", "article:read", "user:login"} {
		if !strings.Contains(buffer.String(), want) {
			t.Fatalf("the page is missing %q", want)
		}
	}
}

// TestFunnelsLongLabels truncates the drawn labels and keeps the full text
// in the tooltip.
func TestFunnelsLongLabels(t *testing.T) {
	long := strings.Repeat("very:long:step:name:", 4)
	funnel := model.Funnel{
		Sessions: 1,
		Steps:    []model.FunnelNode{{Name: long, Route: strings.Repeat("/route", 12), Count: 1, Sessions: 1}},
	}
	var buffer bytes.Buffer
	page := Page{Path: "/debug/oida", Snapshot: model.Snapshot{Service: "test"}}
	if err := Funnels(context.Background(), &buffer, page, funnel); err != nil {
		t.Fatalf("render: %v", err)
	}
	body := buffer.String()
	if !strings.Contains(body, long) {
		t.Fatalf("the full step name is missing from the title")
	}
	if !strings.Contains(body, "…") {
		t.Fatalf("the drawn step name was not truncated")
	}
}

// TestFunnelsText renders the graph as plain text.
func TestFunnelsText(t *testing.T) {
	var buffer bytes.Buffer
	page := Page{Snapshot: model.Snapshot{Service: "test"}}
	FunnelsText(&buffer, page, testFunnel())
	for _, want := range []string{"Funnel (2 sessions, 2 steps, 1 transition)", "article:read", "user:login", "1.00s"} {
		if !strings.Contains(buffer.String(), want) {
			t.Fatalf("the text is missing %q", want)
		}
	}
}

// TestFunnelsTextEmpty names the ways to record a step.
func TestFunnelsTextEmpty(t *testing.T) {
	var buffer bytes.Buffer
	page := Page{Snapshot: model.Snapshot{Service: "test"}}
	FunnelsText(&buffer, page, model.Funnel{})
	if !strings.Contains(buffer.String(), "No funnel steps recorded.") {
		t.Fatalf("the empty text is missing: %s", buffer.String())
	}
}

// TestTruncateRuns truncates on rune boundaries.
func TestTruncateRuns(t *testing.T) {
	if got, want := truncate("čšž:checkout", 5), "čšž:…"; got != want {
		t.Fatalf("truncate = %q, want %q", got, want)
	}
	if got := truncate("abc", 0); got != "" {
		t.Fatalf("truncate width 0 = %q", got)
	}
	if got := truncate("abc", 1); got != "a" {
		t.Fatalf("truncate width 1 = %q", got)
	}
}
