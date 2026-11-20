package frontend

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/titpetric/oida/frontend/view"
	"github.com/titpetric/oida/model"
)

const (

	// streamDebounce is the quiet period the live stream waits out before
	// redrawing, so a burst of traces produces one event.
	streamDebounce = 250 * time.Millisecond

	// streamHeartbeat is the comment interval keeping proxies from closing an
	// idle stream.
	streamHeartbeat = 20 * time.Second
)

// handler serves the debug front end of one recorder.
type handler struct {
	opts model.Options

	// recorder is the recorder the handler was bound to. A nil recorder is
	// resolved on every request, so a dashboard mounted before the tracer is
	// configured picks it up as soon as it exists.
	recorder model.Recorder

	// auth carries the authentication options: the network allow list and
	// the credentials behind the sign in screen. Nil when none are set.
	auth *model.Auth
}

var _ http.Handler = (*handler)(nil)

// Handler returns the debug front end handler of one recorder, configured
// the way that recorder is. It is the shortest path from a tracer to a
// dashboard, and it is what the tracer's own ServeHTTP builds.
func Handler(recorder model.Recorder) http.Handler {
	opts := model.NewOptions("")
	if recorder != nil {
		opts = recorder.Options()
	}
	opts = opts.WithDefaults()
	return newHandler(opts, recorder)
}

// newHandler returns the front end handler bound to a recorder.
func newHandler(opts model.Options, recorder model.Recorder) *handler {
	// NewAuth reports what it dropped through Options.OnError; what loaded
	// stays in force, and a dropped allow list entry only narrows access.
	auth, _ := model.NewAuth(opts)
	return &handler{opts: opts, recorder: recorder, auth: auth}
}

// tracer returns the recorder the request reads: the bound one, or an empty
// recorder while the dashboard is mounted without one.
func (h *handler) tracer() model.Recorder {
	if h.recorder != nil {
		return h.recorder
	}
	return nopRecorder{}
}

// ServeHTTP routes one front end request. The route handlers report their
// failures through Options.OnError themselves, so serveHTTP returning an
// error is the exception, reported the same way.
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h.serveHTTP(w, r); err != nil {
		h.tracer().ReportError(err)
	}
}

// serveHTTP routes one front end request.
func (h *handler) serveHTTP(w http.ResponseWriter, r *http.Request) error {
	// The dashboard can be mounted without authentication and exposes what
	// the process recorded, so no representation of it may be indexed. The
	// header covers the JSON, plain text, stream and asset responses the
	// layout's meta tag cannot reach, and the 401 and 404 answers too.
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")

	if !h.opts.Authorized(r) {
		http.NotFound(w, r)
		return nil
	}

	// The network allow list is a hard filter: a peer outside it receives
	// the same 404 a failed Authorize sends.
	if !h.auth.NetworkAllowed(r) {
		http.NotFound(w, r)
		return nil
	}

	route := h.relative(r)
	if h.auth.LoginRequired() {
		if route == "/login" || route == "/login/" {
			h.serveLogin(w, r)
			return nil
		}
		// The embedded assets stay reachable: the sign in screen needs its
		// stylesheet, and the tree holds nothing recorded.
		if _, ok := h.auth.RequestUser(r); !ok && !strings.HasPrefix(route, view.AssetPrefix) {
			h.serveUnauthorized(w, r)
			return nil
		}
	}

	switch {
	case route == "" || route == "/":
		h.serveHosts(w, r)
	case route == "/traces":
		h.serveList(w, r)
	case route == "/live":
		h.serveLive(w, r)
	case route == "/live/events":
		h.serveEvents(w, r)
	case route == "/stats":
		h.serveStats(w, r)
	case route == model.CollectRoute:
		h.serveCollect(w, r)
	case strings.HasPrefix(route, view.AssetPrefix):
		h.serveAsset(w, r, route)
	default:
		if id, ok := strings.CutPrefix(route, "/trace/"); ok {
			h.serveDetail(w, r, strings.Trim(id, "/"))
			return nil
		}
		http.NotFound(w, r)
	}
	return nil
}

// relative strips the mount path from the request path, so the same handler
// works under chi's Mount, a ServeMux pattern and http.StripPrefix.
func (h *handler) relative(r *http.Request) string {
	path := r.URL.Path
	if rest, ok := strings.CutPrefix(path, h.opts.Path); ok {
		return rest
	}
	return path
}

// serveHosts renders the landing page: the domains this process serves.
func (h *handler) serveHosts(w http.ResponseWriter, r *http.Request) {
	snapshot := h.tracer().Snapshot()
	page := view.NewPage(h.opts, snapshot, view.ViewHosts, r)
	page.Refresh = 0

	switch negotiate(r) {
	case formatJSON:
		writeJSON(w, snapshot.Statistics.Hosts)
	case formatText:
		view.Text(w, page)
	default:
		h.render(w, r, view.Hosts, page)
	}
}

// serveList renders the completed trace log.
func (h *handler) serveList(w http.ResponseWriter, r *http.Request) {
	snapshot := h.tracer().Snapshot()
	page := view.NewPage(h.opts, snapshot, view.ViewList, r)
	snapshot.Log = view.Filter(snapshot.Log, page)
	view.Sort(snapshot.Log, page.Sort, page.Ascending)
	if page.Limit > 0 && len(snapshot.Log) > page.Limit {
		snapshot.Log = snapshot.Log[:page.Limit]
	}
	page.Snapshot = snapshot
	page.Slowest = view.Slowest(snapshot.Log)
	page.Refresh = 0

	switch negotiate(r) {
	case formatJSON:
		writeJSON(w, snapshot.Log)
	case formatText:
		view.Text(w, page)
	default:
		h.render(w, r, view.List, page)
	}
}

// serveLive renders the live feed.
func (h *handler) serveLive(w http.ResponseWriter, r *http.Request) {
	page := view.NewLivePage(h.opts, h.tracer().Snapshot(), r)
	snapshot := page.Snapshot

	switch negotiate(r) {
	case formatJSON:
		writeJSON(w, snapshot.Live)
	case formatText:
		view.Text(w, page)
	default:
		h.render(w, r, view.Live, page)
	}
}

// serveStats renders the rolling statistics.
func (h *handler) serveStats(w http.ResponseWriter, r *http.Request) {
	snapshot := h.tracer().Snapshot()
	page := view.NewPage(h.opts, snapshot, view.ViewStats, r)
	page.Refresh = 0

	switch negotiate(r) {
	case formatJSON:
		writeJSON(w, snapshot.Statistics)
	case formatText:
		view.Text(w, page)
	default:
		h.render(w, r, view.Statistics, page)
	}
}

// serveDetail renders one trace.
func (h *handler) serveDetail(w http.ResponseWriter, r *http.Request, id string) {
	if !model.ValidID(id) {
		http.NotFound(w, r)
		return
	}
	trace, ok := h.tracer().Trace(id)
	if !ok {
		http.NotFound(w, r)
		return
	}

	page := view.NewPage(h.opts, h.tracer().Snapshot(), view.ViewDetail, r)
	// A trace belongs to a host whether or not the reader arrived through a
	// host filter, so the masthead keeps naming it and the views around it stay
	// narrowed to the same domain.
	if page.Host == "" {
		page.Host = model.TraceHost(&trace)
	}
	page.Trace = &trace
	page.Related = view.Related(trace, page.Snapshot.Log)
	page.Rows = view.Rows(trace)
	page.Segments = view.Timeline(trace)
	page.Memory = view.TraceMemory(trace, page.Rows)
	page.Title = trace.Name
	page.Refresh = 0

	switch negotiate(r) {
	case formatJSON:
		writeJSON(w, trace)
	case formatText:
		view.Text(w, page)
	default:
		h.render(w, r, view.Detail, page)
	}
}

// serveAsset serves a file from the embedded asset tree. The file server
// resolves content types and rejects traversal, so anything dropped into
// frontend/assets is served without further wiring.
func (h *handler) serveAsset(w http.ResponseWriter, r *http.Request, route string) {
	w.Header().Set("Cache-Control", "max-age=3600")

	// The stylesheet carries asset URLs of its own, which have to point at this
	// mount path.
	if strings.HasSuffix(route, ".css") {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = io.WriteString(w, view.StyleSheet(h.opts.Path+view.AssetPrefix))
		return
	}

	request := r.Clone(r.Context())
	request.URL.Path = route
	http.FileServerFS(view.Assets()).ServeHTTP(w, request)
}

// serveEvents streams the live view over server sent events. The stream is
// driven by trace activity, not by a timer: the tracer wakes it when a trace
// starts or completes, and a burst of traces produces one redraw.
func (h *handler) serveEvents(w http.ResponseWriter, r *http.Request) {
	if !h.opts.LiveStream {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	controller := http.NewResponseController(w)
	// The stream outlives any sane write deadline.
	_ = controller.SetWriteDeadline(time.Time{})

	events, cancel := h.tracer().Subscribe()
	defer cancel()

	ctx := r.Context()
	if !h.writeLiveEvent(ctx, w, r, controller) {
		return
	}

	heartbeat := time.NewTicker(streamHeartbeat)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
				return
			}
			if err := controller.Flush(); err != nil {
				return
			}
		case _, ok := <-events:
			if !ok {
				return
			}
			// Coalesce a burst into one redraw.
			select {
			case <-ctx.Done():
				return
			case <-time.After(streamDebounce):
			}
			drain(events)

			if !h.writeLiveEvent(ctx, w, r, controller) {
				return
			}
		}
	}
}

// writeLiveEvent renders the live section and writes it as one event. It
// reports whether the stream is still usable.
func (h *handler) writeLiveEvent(ctx context.Context, w io.Writer, r *http.Request, controller *http.ResponseController) bool {
	page := view.NewLivePage(h.opts, h.tracer().Snapshot(), r)

	var buffer bytes.Buffer
	if err := view.LiveSection(ctx, &buffer, page); err != nil {
		h.tracer().ReportError(err)
		return false
	}
	if err := writeSSE(w, buffer.String()); err != nil {
		return false
	}
	return controller.Flush() == nil
}

// writeSSE writes one server sent event, splitting the payload across the data
// lines the protocol requires.
func writeSSE(w io.Writer, payload string) error {
	for line := range strings.SplitSeq(payload, "\n") {
		if _, err := io.WriteString(w, "data: "+line+"\n"); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "\n")
	return err
}

// viewFunc renders one page of the front end, which is the one export each
// view file carries.
type viewFunc func(ctx context.Context, w io.Writer, page view.Page) error

// render writes an HTML component, reporting failures to the error handler.
func (h *handler) render(w http.ResponseWriter, r *http.Request, render viewFunc, page view.Page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := render(r.Context(), w, page); err != nil {
		h.tracer().ReportError(err)
	}
}

// writeJSON encodes a document as JSON.
func writeJSON(w http.ResponseWriter, document any) {
	w.Header().Set("Content-Type", "text/json; charset=utf-8")
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(document)
}
