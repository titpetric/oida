package model

import (
	"slices"
	"sort"
	"strings"
	"time"
)

// The attribute keys a funnel step records. The set is open like the rest.
const (
	// AttrFunnelStep names the funnel step a trace records.
	AttrFunnelStep = "funnel.step"

	// AttrFunnelFrom names the explicit predecessor of a funnel step.
	AttrFunnelFrom = "funnel.from"
)

// Funnel is the graph of the steps one window of traces recorded.
type Funnel struct {
	Session  string       `json:"session,omitempty"`
	Sessions uint64       `json:"sessions"`
	Steps    []FunnelNode `json:"steps"`
	Edges    []FunnelEdge `json:"edges"`
}

// FunnelNode records how often a step happened, how many sessions reached
// the step, and the host and route where the step most often ran.
type FunnelNode struct {
	Name     string `json:"name"`
	Host     string `json:"host,omitempty"`
	Route    string `json:"route,omitempty"`
	Count    uint64 `json:"count"`
	Sessions uint64 `json:"sessions"`
}

// FunnelEdge records an ordered transition between two steps.
type FunnelEdge struct {
	From            string        `json:"from"`
	To              string        `json:"to"`
	Count           uint64        `json:"count"`
	Sessions        uint64        `json:"sessions"`
	AverageDuration time.Duration `json:"average_transition_ns"`
	MedianDuration  time.Duration `json:"median_transition_ns"`
}

// BuildFunnel returns the aggregate funnel graph of the traces.
func BuildFunnel(traces []Trace) Funnel {
	return buildFunnel(funnelSteps(traces))
}

// Funnels returns one funnel per session, newest first.
func Funnels(traces []Trace) []Funnel {
	sessions := funnelSteps(traces)
	starts := make(map[string]time.Time, len(sessions))
	keys := make([]string, 0, len(sessions))
	for key, steps := range sessions {
		keys = append(keys, key)
		for _, step := range steps {
			if start, ok := starts[key]; !ok || step.at.Before(start) {
				starts[key] = step.at
			}
		}
	}
	sort.SliceStable(keys, func(i, j int) bool {
		left, right := starts[keys[i]], starts[keys[j]]
		if !left.Equal(right) {
			return left.After(right)
		}
		return keys[i] < keys[j]
	})

	out := make([]Funnel, 0, len(keys))
	for _, key := range keys {
		funnel := buildFunnel(map[string][]funnelStep{key: sessions[key]})
		funnel.Session = key
		out = append(out, funnel)
	}
	return out
}

// funnelStep records one step read off a trace.
type funnelStep struct {
	name  string
	from  string
	at    time.Time
	seq   int
	host  string
	route string
}

// funnelSteps groups the steps the traces recorded by session.
func funnelSteps(traces []Trace) map[string][]funnelStep {
	sessions := make(map[string][]funnelStep, len(traces))
	for i := range traces {
		trace := &traces[i]
		step, ok := funnelStepOf(trace)
		if !ok {
			continue
		}
		session := trace.SessionID
		if session == "" {
			session = trace.TraceID
		}
		if session == "" {
			continue
		}
		step.seq = i
		sessions[session] = append(sessions[session], step)
	}
	return sessions
}

// funnelStepOf reads the step a trace recorded from an attribute or event span.
func funnelStepOf(trace *Trace) (funnelStep, bool) {
	name := funnelAttribute(trace.Attributes, AttrFunnelStep)
	from := funnelAttribute(trace.Attributes, AttrFunnelFrom)
	at := trace.StartedAt
	if name == "" {
		for _, span := range trace.Spans {
			if span == nil || span.Kind != KindEvent {
				continue
			}
			if value := funnelAttribute(span.Attributes, AttrFunnelStep); value != "" {
				name = value
				if from == "" {
					from = funnelAttribute(span.Attributes, AttrFunnelFrom)
				}
				at = span.StartedAt
				break
			}
		}
	}
	if name == "" {
		return funnelStep{}, false
	}

	host := TraceHost(trace)
	route := ""
	if trace.HTTP != nil {
		route = trace.HTTP.Route
		if route == "" {
			route = trace.HTTP.URI
		}
	}
	return funnelStep{name: name, from: from, at: at, host: host, route: route}, true
}

// funnelAttribute returns a trimmed string attribute, empty for other values.
func funnelAttribute(attributes Attributes, key string) string {
	value, ok := attributes[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

// funnelNode accumulates one step across sessions.
type funnelNode struct {
	count    uint64
	sessions map[string]struct{}
	hosts    map[string]uint64
	routes   map[string]uint64
}

func newFunnelNode() *funnelNode {
	return &funnelNode{
		sessions: make(map[string]struct{}),
		hosts:    make(map[string]uint64),
		routes:   make(map[string]uint64),
	}
}

// funnelKey names one edge.
type funnelKey struct {
	from string
	to   string
}

// funnelEdge accumulates one transition across sessions.
type funnelEdge struct {
	count     uint64
	sessions  map[string]struct{}
	durations []time.Duration
}

func newFunnelEdge() *funnelEdge {
	return &funnelEdge{sessions: make(map[string]struct{})}
}

// buildFunnel aggregates the steps of every session into one graph.
func buildFunnel(sessions map[string][]funnelStep) Funnel {
	nodes := make(map[string]*funnelNode, len(sessions)*2)
	edges := make(map[funnelKey]*funnelEdge, len(sessions)*2)
	funnel := Funnel{}

	keys := make([]string, 0, len(sessions))
	for key := range sessions {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, session := range keys {
		steps := sessions[session]
		sort.SliceStable(steps, func(i, j int) bool {
			if !steps[i].at.Equal(steps[j].at) {
				return steps[i].at.Before(steps[j].at)
			}
			return steps[i].seq < steps[j].seq
		})
		funnel.Sessions++

		previous := ""
		last := make(map[string]time.Time, len(steps))
		for _, step := range steps {
			if step.name == previous {
				continue
			}
			node := nodes[step.name]
			if node == nil {
				node = newFunnelNode()
				nodes[step.name] = node
			}
			node.count++
			node.sessions[session] = struct{}{}
			node.hosts[step.host]++
			if step.route != "" {
				node.routes[step.route]++
			}

			from := step.from
			if from == "" {
				from = previous
			}
			if from != "" && from != step.name {
				if _, ok := nodes[from]; !ok {
					nodes[from] = newFunnelNode()
				}
				key := funnelKey{from: from, to: step.name}
				edge := edges[key]
				if edge == nil {
					edge = newFunnelEdge()
					edges[key] = edge
				}
				edge.count++
				edge.sessions[session] = struct{}{}
				if at, ok := last[from]; ok && !step.at.Before(at) {
					edge.durations = append(edge.durations, step.at.Sub(at))
				}
			}

			last[step.name] = step.at
			previous = step.name
		}
	}

	funnel.Steps = make([]FunnelNode, 0, len(nodes))
	for name, node := range nodes {
		// A predecessor named only by funnel.from has no visit of its own; the
		// edge still draws, but a zero step in the table reads as a lost one.
		if node.count == 0 {
			continue
		}
		funnel.Steps = append(funnel.Steps, FunnelNode{
			Name:     name,
			Host:     topKey(node.hosts),
			Route:    topKey(node.routes),
			Count:    node.count,
			Sessions: uint64(len(node.sessions)),
		})
	}
	sort.SliceStable(funnel.Steps, func(i, j int) bool {
		if funnel.Steps[i].Count != funnel.Steps[j].Count {
			return funnel.Steps[i].Count > funnel.Steps[j].Count
		}
		return funnel.Steps[i].Name < funnel.Steps[j].Name
	})

	funnel.Edges = make([]FunnelEdge, 0, len(edges))
	for key, edge := range edges {
		var total time.Duration
		for _, duration := range edge.durations {
			total += duration
		}
		average := time.Duration(0)
		if len(edge.durations) > 0 {
			average = total / time.Duration(len(edge.durations))
		}
		funnel.Edges = append(funnel.Edges, FunnelEdge{
			From:            key.from,
			To:              key.to,
			Count:           edge.count,
			Sessions:        uint64(len(edge.sessions)),
			AverageDuration: average,
			MedianDuration:  medianDuration(edge.durations),
		})
	}
	sort.SliceStable(funnel.Edges, func(i, j int) bool {
		if funnel.Edges[i].From != funnel.Edges[j].From {
			return funnel.Edges[i].From < funnel.Edges[j].From
		}
		return funnel.Edges[i].To < funnel.Edges[j].To
	})
	return funnel
}

// topKey returns the most frequent key, the smallest one on a tie.
func topKey(counts map[string]uint64) string {
	var best string
	var bestCount uint64
	for key, count := range counts {
		if count > bestCount || (count == bestCount && key < best) {
			best, bestCount = key, count
		}
	}
	return best
}

// medianDuration returns the middle reading of the durations, or zero.
func medianDuration(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	sorted := slices.Clone(durations)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}
