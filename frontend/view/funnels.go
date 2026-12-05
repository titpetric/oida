package view

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strconv"

	"github.com/titpetric/oida/model"
)

// ViewFunnels is the funnel DAG page.
const ViewFunnels View = "funnels"

// FunnelsURL links the funnel DAG, narrowed to the active host.
func (p Page) FunnelsURL() string {
	path := p.Path + "/funnels"
	if p.Host == "" {
		return path
	}
	return path + "?" + url.Values{"host": {p.Host}}.Encode()
}

// currentPage returns the aria-current value of a navigation link.
func currentPage(active bool) string {
	if active {
		return "page"
	}
	return ""
}

// sortAria returns the aria-sort value of a sortable column header.
func sortAria(active, ascending bool) string {
	switch {
	case !active:
		return "none"
	case ascending:
		return "ascending"
	default:
		return "descending"
	}
}

// FunnelNodeBox is one node of the drawn graph.
type FunnelNodeBox struct {
	Node    model.FunnelNode
	X       float64
	Y       float64
	Width   float64
	Height  float64
	Caption string
	Place   string
}

// FunnelEdgePath is one transition of the drawn graph.
type FunnelEdgePath struct {
	Edge   model.FunnelEdge
	Path   string
	Stroke float64
}

// FunnelGraph holds the drawn nodes and edges and the size of the drawing.
type FunnelGraph struct {
	Width  float64
	Height float64
	Nodes  []FunnelNodeBox
	Edges  []FunnelEdgePath
}

const (
	funnelNodeWidth  = 176
	funnelNodeHeight = 52
	funnelColumnGap  = 56
	funnelRowGap     = 14
	funnelMargin     = 12
)

// NewFunnelGraph places the funnel steps in columns by longest path.
func NewFunnelGraph(funnel model.Funnel) FunnelGraph {
	depths := funnelDepths(funnel)
	columns := make(map[int][]model.FunnelNode, len(depths))
	last := 0
	for _, node := range funnel.Steps {
		column := depths[node.Name]
		if column > last {
			last = column
		}
		columns[column] = append(columns[column], node)
	}
	for column := range columns {
		sort.SliceStable(columns[column], func(i, j int) bool {
			if columns[column][i].Count != columns[column][j].Count {
				return columns[column][i].Count > columns[column][j].Count
			}
			return columns[column][i].Name < columns[column][j].Name
		})
	}

	graph := FunnelGraph{}
	boxes := make(map[string]FunnelNodeBox, len(funnel.Steps))
	rows := 0
	for column := 0; column <= last; column++ {
		if count := len(columns[column]); count > rows {
			rows = count
		}
		for row, node := range columns[column] {
			box := FunnelNodeBox{
				Node:    node,
				X:       funnelMargin + float64(column)*(funnelNodeWidth+funnelColumnGap),
				Y:       funnelMargin + float64(row)*(funnelNodeHeight+funnelRowGap),
				Width:   funnelNodeWidth,
				Height:  funnelNodeHeight,
				Caption: plural(int(node.Count), "visit") + ", " + plural(int(node.Sessions), "session"),
				Place:   funnelPlace(node),
			}
			graph.Nodes = append(graph.Nodes, box)
			boxes[node.Name] = box
		}
	}
	if rows > 0 {
		graph.Width = funnelMargin*2 + float64(last+1)*funnelNodeWidth + float64(last)*funnelColumnGap
		graph.Height = funnelMargin*2 + float64(rows)*funnelNodeHeight + float64(rows-1)*funnelRowGap
	}

	var largest uint64
	for _, edge := range funnel.Edges {
		if edge.Count > largest {
			largest = edge.Count
		}
	}
	if largest == 0 {
		largest = 1
	}
	for _, edge := range funnel.Edges {
		from, ok := boxes[edge.From]
		if !ok {
			continue
		}
		to, ok := boxes[edge.To]
		if !ok {
			continue
		}
		startX := from.X + from.Width
		startY := from.Y + from.Height/2
		endX := to.X
		endY := to.Y + to.Height/2
		middle := (startX + endX) / 2
		graph.Edges = append(graph.Edges, FunnelEdgePath{
			Edge: edge,
			Path: fmt.Sprintf("M%.0f %.0f C%.0f %.0f, %.0f %.0f, %.0f %.0f",
				startX, startY, middle, startY, middle, endY, endX, endY),
			Stroke: 1.5 + 3*float64(edge.Count)/float64(largest),
		})
	}
	return graph
}

// funnelDepths returns the longest path into each node, zero on a cycle.
func funnelDepths(funnel model.Funnel) map[string]int {
	depth := make(map[string]int, len(funnel.Steps))
	indegree := make(map[string]int, len(funnel.Steps))
	children := make(map[string][]string, len(funnel.Steps))
	for _, edge := range funnel.Edges {
		indegree[edge.To]++
		children[edge.From] = append(children[edge.From], edge.To)
	}

	queue := make([]string, 0, len(funnel.Steps))
	for _, node := range funnel.Steps {
		if indegree[node.Name] == 0 {
			queue = append(queue, node.Name)
		}
	}
	seen := make(map[string]struct{}, len(funnel.Steps))
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		for _, child := range children[name] {
			if depth[child] < depth[name]+1 {
				depth[child] = depth[name] + 1
			}
			indegree[child]--
			if indegree[child] == 0 {
				queue = append(queue, child)
			}
		}
	}

	// Nodes the walk never reached sit on or below a cycle. Place them past
	// every reached node so a repeated step does not flatten the whole graph
	// back into the first column.
	if len(seen) > 0 {
		fallback := 0
		for name := range seen {
			fallback = max(fallback, depth[name])
		}
		fallback++
		for _, node := range funnel.Steps {
			if _, ok := seen[node.Name]; !ok && depth[node.Name] < fallback {
				depth[node.Name] = fallback
			}
		}
	}
	return depth
}

// funnelPlace names where a step ran: the route, then the host.
func funnelPlace(node model.FunnelNode) string {
	if node.Route != "" {
		return node.Route
	}
	return node.Host
}

// Funnels renders the funnel DAG page.
func Funnels(ctx context.Context, w io.Writer, page Page, funnel model.Funnel) error {
	return funnels(page, funnel, NewFunnelGraph(funnel)).Render(ctx, w)
}

// FunnelsText renders the funnel DAG as fixed width plain text.
func FunnelsText(w io.Writer, page Page, funnel model.Funnel) {
	writeHeaderText(w, page.Snapshot)
	fmt.Fprintf(w, "Funnel (%s, %s, %s):\n",
		plural(int(funnel.Sessions), "session"),
		plural(len(funnel.Steps), "step"),
		plural(len(funnel.Edges), "transition"))
	if len(funnel.Steps) == 0 {
		fmt.Fprintln(w, "No funnel steps recorded.")
		fmt.Fprintln(w, "Record one with oida.Event on the server, oidaTrace.event in script,")
		fmt.Fprintln(w, "data-oida-event on a link, or an oida-event meta tag.")
		fmt.Fprintln(w, "Markup and script steps need the browser library.")
		fmt.Fprintln(w)
		return
	}

	fmt.Fprintln(w, "STEP                     COUNT  SESSIONS  HOST                 ROUTE")
	for _, node := range funnel.Steps {
		fmt.Fprintf(w, "%-24s %-6d %-9d %-20s %s\n",
			truncate(node.Name, 24), node.Count, node.Sessions, truncate(node.Host, 20), node.Route)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "FROM                     TO                       COUNT  SESSIONS  AVERAGE       MEDIAN")
	for _, edge := range funnel.Edges {
		fmt.Fprintf(w, "%-24s %-24s %-6d %-9d %-13s %s\n",
			truncate(edge.From, 24), truncate(edge.To, 24), edge.Count, edge.Sessions,
			preciseText(edge.AverageDuration), preciseText(edge.MedianDuration))
	}
	fmt.Fprintln(w)
}

// funnelViewBox returns the viewBox of the drawn graph.
func funnelViewBox(graph FunnelGraph) string {
	return fmt.Sprintf("0 0 %.0f %.0f", graph.Width, graph.Height)
}

// funnelNumber returns a coordinate for an SVG attribute.
func funnelNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', 0, 64)
}

// funnelStroke returns the stroke-width of one edge.
func funnelStroke(width float64) string {
	return fmt.Sprintf("stroke-width:%.2f", width)
}
