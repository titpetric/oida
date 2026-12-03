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

// TestFunnelNodeBox records one drawn step.
func TestFunnelNodeBox(t *testing.T) {
	box := FunnelNodeBox{Node: model.FunnelNode{Name: "article:read"}, Width: 10, Height: 4}
	if box.Node.Name != "article:read" || box.Width != 10 || box.Height != 4 {
		t.Fatalf("unexpected box: %+v", box)
	}
}

// TestFunnelEdgePath records one drawn transition.
func TestFunnelEdgePath(t *testing.T) {
	edge := FunnelEdgePath{Edge: model.FunnelEdge{From: "a", To: "b"}, Path: "M0 0", Stroke: 2}
	if edge.Edge.From != "a" || edge.Path != "M0 0" || edge.Stroke != 2 {
		t.Fatalf("unexpected edge: %+v", edge)
	}
}

// TestFunnelGraph records the size of an empty graph.
func TestFunnelGraph(t *testing.T) {
	graph := FunnelGraph{}
	if graph.Width != 0 || graph.Height != 0 {
		t.Fatalf("unexpected graph: %+v", graph)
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

// TestFunnelDepthsCycle places a cycle past the reached nodes.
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
	if depths["root"] != 0 {
		t.Fatalf("the root sat in column %d", depths["root"])
	}
	for _, name := range []string{"a", "b", "c"} {
		if depths[name] != 1 {
			t.Fatalf("%s sat in column %d", name, depths[name])
		}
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
