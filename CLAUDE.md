# oida

In-process telemetry for Go: traces and spans in a ring buffer, with a
server-side rendered front end at `/debug/oida`. See [README.md](README.md) and
[docs/](docs/).

## Packages

- `model/` holds the recorded data, the configuration and the interfaces
  between them. It imports nothing from this project, which is what keeps the
  other packages apart.
- `frontend/` serves: the HTTP handler, its routing, the event stream and
  content negotiation. It imports `model` and `frontend/view`, never the root
  package; an `oida.` reference from `frontend` is an import cycle.
- `frontend/view/` renders: the templ views, the view model they bind to, the
  plain text renderer and the embedded assets. One export per view,
  `view.Detail(ctx, w, page)`, with the templ component behind it.
- `storage/` holds the retention drivers. It imports `model` alone.
- `internal/` is the composition space: the utilities and the private
  components the root package is built from, closed to importers outside the
  module. See [internal/README.md](internal/README.md) for what may move there.
- `oida` (root) records and serves: tracer, middleware, instrumentation. It
  imports the other three and serves the front end, so a service instruments
  and mounts with one import.

The dependency runs one way: `oida` to `frontend`, `storage` and `internal`,
`frontend` to `frontend/view`, and all of them to `model`.

The root package is the public API. `docs/api.md` is its generated reference,
and the sub-packages carry no compatibility promise of their own: what an
integration needs from them gets an alias or a wrapper in the root.

## Verifying changes

Run one command per step. Never chain with `;` or `&&`, and never inline
`$(...)` around another command: use the scripts below, which are allowlisted.

**Front end (anything visual) uses `scripts/chromium.sh`:**

```
scripts/chromium.sh /debug/oida list dark
scripts/chromium.sh /debug/oida/live live light 1440x900
```

It writes `/tmp/oida-<name>.png` and prints the path. Read that file to look at
the result. Chromium renders the light theme by default, so pass `dark`
explicitly when checking the dark palette. Always check both.

The script appends `?stream=off` to `/live` automatically: the event stream
keeps the connection open, so `load` never fires and a screenshot would hang.

**APIs, JSON and plain text use `scripts/inspect.sh`:**

```
scripts/inspect.sh seed 8            send demo traffic
scripts/inspect.sh json              trace list as JSON
scripts/inspect.sh jq '.[0].spans'   jq filter over the trace list
scripts/inspect.sh id 2              id of the third recorded trace
scripts/inspect.sh trace 2           that trace in full
scripts/inspect.sh text /debug/oida/stats
scripts/inspect.sh stream 5          read the SSE stream for five seconds
```

Target another instance with `OIDA_BASE` and `OIDA_PATH`.

## Pipeline

`atkins` runs everything: `go mod tidy`, `templ generate`, formatting,
`gotestsum ./...`, the JavaScript suite, `go build ./...`, `examples`,
`docs:api`, `docs:coverage`, `gen`, `docker:build`. Individual steps:
`atkins templ`, `atkins templ:verify`, `atkins examples`, `atkins gen`,
`atkins docker:build`, `atkins deploy`.

`examples` builds the wiring programs under `testdata/examples` against this
checkout, which is what keeps the documented wiring honest. `docs:api` and
`gen` regenerate `docs/api.md` and the diagrams under `docs/assets`.
`atkins deploy` publishes the README, the docs and the gitignored
`screenshots/` folder to <https://cdn.si/titpetric/oida/>.

**The service only ever runs under docker compose.** Never `go run ./cmd/oida`,
never a stray binary on another port, never `pkill`. One loop, always:

```
atkins
docker compose up -d --force-recreate --wait
scripts/inspect.sh seed 8
```

The demo service is `cmd/oida`, published as `titpetric/oida:latest` and served
by `compose.yml` on <http://localhost:8097>.

## Conventions

- One struct per file, data models in the `model.go` of their package.
- Nothing writes to stdout or stderr. Failures return, or go to
  `Options.OnError`.
- The front end makes no external requests: no webfonts, no CDN, no analytics.
  Assets live in `frontend/view/assets/`, are embedded with `//go:embed
  all:assets`,
  and are served at `{Options.Path}/assets/`. Dropping a file in that folder is
  all it takes to serve it.
- Generated templ output (`*_templ.go`) is committed. Regenerate after
  editing a `.templ` file.
- Instrumentation is nil-safe: every `*Span` and `*Trace` method tolerates a nil
  receiver.

## Front end rules

- Dark and light are both first-class, driven by `prefers-color-scheme` and one
  set of custom properties. One theme per page, never per section.
- One accent (`--signal`, amber). Span kinds are the only other saturated ink,
  because kind is the data. One corner radius (`--radius`).
- No em-dashes or en-dashes in visible copy. Middle dots are rationed to one per
  line.
- Labels sit above inputs. Placeholder-as-label is never acceptable.
- Motion has to mean something: state, feedback or hierarchy. Everything is
  wrapped in `prefers-reduced-motion`.
- Empty states say what to do next, not just that something is empty.
