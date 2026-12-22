package view

import (
	"fmt"
	"io"
	"strings"

	"github.com/titpetric/oida/model"
)

// Text renders a page as fixed width plain text, for terminals and curl.
func Text(w io.Writer, page Page) {
	writeHeaderText(w, page.Snapshot)

	switch page.View {
	case ViewHosts:
		writeHostsText(w, page.Snapshot.Statistics)
	case ViewLive:
		writeTraceTableText(w, "Traces in flight", page.Snapshot.Live)
		writeStateText(w, page.Snapshot.StateTime)
	case ViewStats:
		writeStatsText(w, page.Snapshot.Statistics)
	case ViewDetail:
		writeDetailText(w, page)
	default:
		writeTraceTableText(w, "Recorded traces", page.Snapshot.Log)
	}
}

// writeHeaderText renders the process summary.
func writeHeaderText(w io.Writer, s model.Snapshot) {
	service := s.Service
	if service == "" {
		service = "unnamed service"
	}
	fmt.Fprintf(w, "oida · %s\n", service)
	fmt.Fprintf(w, "Uptime: %s  PID: %d  Go: %s  GOMAXPROCS: %d  Goroutines: %d\n",
		uptimeText(s.Uptime), s.PID, s.GoVersion, s.GOMAXPROCS, s.Goroutines)
	fmt.Fprintf(w, "Requests: %d seen, %d recorded, %d dropped, %d in flight\n",
		s.Total, s.Sampled, s.Dropped, s.Active)
	fmt.Fprintf(w, "SLA: %.4f%% over %d recorded traces, %d failed\n",
		s.SLA, s.Sampled, s.Errors)
	fmt.Fprintf(w, "Heap: %s / next GC %s  GC: %d cycles, %.2f%% CPU\n",
		bytesText(s.Memory.HeapAlloc), bytesText(s.Memory.NextGC), s.Memory.NumGC, s.Memory.GCCPUFraction*100)
	fmt.Fprintf(w, "Pool estimate: %d samples, %s per trace, %d before GC, %d within limit\n\n",
		s.Pool.Samples, bytesText(s.Pool.AverageAllocatedBytes), s.Pool.BeforeNextGC, s.Pool.WithinMemoryLimit)
}

// writeTraceTableText renders a list of traces.
func writeTraceTableText(w io.Writer, title string, traces []model.Trace) {
	fmt.Fprintf(w, "%s (%d):\n", title, len(traces))
	fmt.Fprintln(w, "TRACE-ID                   S  TIME          NAME                                     STATUS  DURATION      SPANS  BYTES      HEAP       ALLOCATED  REMOTE")
	for _, trace := range traces {
		var status int
		var bytes int64
		remote := ""
		if trace.HTTP != nil {
			status, bytes, remote = trace.HTTP.Status, trace.HTTP.ResponseBytes, trace.HTTP.RemoteAddress
		}
		fmt.Fprintf(w, "%-26s %-2s %-13s %-40s %-7d %-13s %-6d %-10d %-10s %-10s %s\n",
			trace.ID, trace.State, timeText(trace.StartedAt), truncate(trace.Name, 40), status,
			preciseText(trace.Duration), len(trace.Spans), bytes,
			signedBytesText(trace.Memory.HeapDelta), bytesText(trace.Memory.AllocatedBytes), remote)
	}
	if len(traces) == 0 {
		fmt.Fprintln(w, "No traces.")
		fmt.Fprintln(w, "Send a request through the instrumented router.")
	}
	fmt.Fprintln(w)
}

// writeStateText renders the lifetime time in state.
func writeStateText(w io.Writer, durations []model.StateDuration) {
	fmt.Fprintln(w, "Lifetime trace state time:")
	for _, state := range durations {
		fmt.Fprintf(w, "%-12s (%s) %-13s %6.2f%%\n", state.Label, state.State, durationText(state.Duration), state.Share)
	}
	fmt.Fprintln(w)
}

// writeHostsText renders the per host traffic overview.
func writeHostsText(w io.Writer, stats model.Stats) {
	fmt.Fprintf(w, "Hosts (%d):\n", len(stats.Hosts))
	fmt.Fprintln(w, "REQUESTS  RECORDED  ERRORS  ROUTES  SHARE    AVG TIME      MAX TIME      SPANS  HOST")
	for _, host := range stats.Hosts {
		fmt.Fprintf(w, "%-9d %-9d %-7d %-7d %6.2f%%  %-13s %-13s %-6d %s\n",
			host.Requests, host.Traces, host.Errors, host.Routes, host.Share,
			preciseText(host.AverageDuration), preciseText(host.MaxDuration), host.Spans, host.Host)
	}
	if len(stats.Hosts) == 0 {
		fmt.Fprintln(w, "No traffic yet.")
		fmt.Fprintln(w, "Hosts appear here as requests reach the instrumented router.")
		fmt.Fprintln(w, "Work that does not arrive over HTTP groups under "+model.BackgroundHost+".")
	}
	fmt.Fprintln(w)
}

// writeStatsText renders the rolling statistics.
func writeStatsText(w io.Writer, stats model.Stats) {
	fmt.Fprintf(w, "Top %d of %d traces in a %d trace window:\n", stats.TopLimit, stats.WindowSize, stats.WindowLimit)
	fmt.Fprintln(w, "SHARE    COUNT  ERRORS  AVG TIME      MAX TIME      AVG BYTES  AVG ALLOC  AVG SPANS  NAME")
	for _, stat := range stats.Top {
		fmt.Fprintf(w, "%6.2f%%  %-5d  %-6d  %-13s %-13s %-10s %-10s %-10s %s\n",
			stat.Share, stat.Count, stat.Errors, preciseText(stat.AverageDuration), preciseText(stat.MaxDuration),
			bytesText(stat.AverageResponseBytes), bytesText(stat.AverageAllocatedBytes),
			countText(stat.AverageSpans), stat.Name)
	}
	if len(stats.Top) == 0 {
		fmt.Fprintln(w, "No traces in the window.")
		fmt.Fprintln(w, "Statistics aggregate the retained traces. Record some first.")
	}
	fmt.Fprintln(w)
}

// writeDetailText renders one trace with its spans.
func writeDetailText(w io.Writer, page Page) {
	trace := page.Trace
	if trace == nil {
		return
	}

	fmt.Fprintf(w, "%s\nTrace %s · %s · %s\n", trace.Name, trace.ID, trace.State.Label(), durationText(trace.Duration))
	if trace.HTTP != nil {
		fmt.Fprintf(w, "HTTP %d · %s · %s · %s\n", trace.HTTP.Status, trace.HTTP.Method, trace.HTTP.URI, trace.HTTP.RemoteAddress)
	}
	if trace.ErrorText != "" {
		fmt.Fprintf(w, "Error: %s\n", trace.ErrorText)
	}
	fmt.Fprintln(w)

	if trace.TraceID != "" {
		fmt.Fprintln(w, "Trace:")
		fmt.Fprintf(w, "%-20s %s\n", "trace", trace.TraceID)
		fmt.Fprintf(w, "%-20s %s\n", "span", trace.SpanID)
		if trace.ParentSpanID != "" {
			fmt.Fprintf(w, "%-20s %s\n", "called by", trace.ParentSpanID)
		}
		if trace.SessionID != "" {
			fmt.Fprintf(w, "%-20s %s\n", "session", trace.SessionID)
		}
		if trace.TraceState != "" {
			fmt.Fprintf(w, "%-20s %s\n", "vendor state", trace.TraceState)
		}
		for _, related := range page.Related {
			fmt.Fprintf(w, "%-20s %s · %s · %s\n", "with", serviceLabel(related), preciseText(related.Duration), related.Name)
		}
		fmt.Fprintln(w)
	}

	if len(trace.Attributes) > 0 {
		fmt.Fprintln(w, "Transaction:")
		for _, key := range sortedKeys(trace.Attributes) {
			fmt.Fprintf(w, "%-20s %s\n", key, attributeValue(trace.Attributes, key))
		}
		if page.Memory.HasLimit && page.Memory.HasUsed && page.Memory.Limit > 0 {
			fmt.Fprintf(w, "%-20s %s\n", "of limit", percentText(page.Memory.Share))
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w, "Timeline:")
	for _, segment := range page.Segments {
		fmt.Fprintf(w, "%-12s at %-13s %-13s %6.2f%%\n",
			segment.Kind, preciseText(segment.Offset), preciseText(segment.Duration), segment.Share)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "KIND          OFFSET        DURATION        SOURCE                         NAME")
	for _, row := range page.Rows {
		duration := preciseText(row.Duration)
		if row.Open {
			duration = "(open)"
		}
		fmt.Fprintf(w, "%-13s %-13s %-15s %-30s %s%s\n",
			row.Kind, preciseText(row.Offset), duration, row.SourceText(),
			strings.Repeat("  ", min(row.Depth, 12)), row.Name)
		for _, key := range sortedKeys(row.Attributes) {
			fmt.Fprintf(w, "%s%s = %s\n", strings.Repeat(" ", 74), key, attributeValue(row.Attributes, key))
		}
		if row.ErrorText != "" {
			fmt.Fprintf(w, "%s! %s\n", strings.Repeat(" ", 74), row.ErrorText)
		}
	}
	fmt.Fprintln(w)

	writeLogsText(w, page)

	fmt.Fprintf(w, "Memory: heap %s · allocated %s · %d allocations · %d GC cycles / %s\n",
		signedBytesText(trace.Memory.HeapDelta), bytesText(trace.Memory.AllocatedBytes),
		trace.Memory.Allocations, trace.Memory.GCCycles, durationText(trace.Memory.GCPause))
	fmt.Fprintln(w, "Memory deltas are process wide and overlap when traces run concurrently.")
}

// truncate shortens a value to width characters, marking the cut with an
// ellipsis. Width counts runes so a UTF-8 name is never cut mid-character.
func truncate(value string, width int) string {
	if width <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width == 1 {
		return string(runes[:1])
	}
	return string(runes[:width-1]) + "…"
}
