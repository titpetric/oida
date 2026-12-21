# Using the dashboard

The dashboard is available under `Options.Path`, which defaults to `/debug/oida`.

## Views

| Path          | Contents                                                                                 |
|---------------|------------------------------------------------------------------------------------------|
| `/`           | Hosts seen by the process, request counts, retained traces, failures, routes, and timing |
| `/traces`     | Retained traces with filters and sorting                                                 |
| `/live`       | Running and recently completed traces                                                    |
| `/stats`      | Rolling statistics grouped by host and route                                             |
| `/funnels`    | The funnel DAG of the retained sessions, with per step and per transition tables         |
| `/trace/{id}` | One trace with its spans, attributes, errors, request details, and memory use            |

The landing page helps identify which host needs attention. Selecting a host keeps the trace list and live view focused on that host.

## Trace filters

The `/traces` view accepts:

| Parameter | Values                                  | Default    | Meaning                           |
|-----------|-----------------------------------------|------------|-----------------------------------|
| `limit`   | `20`, `50`, `100`, `200`                | `20`       | Maximum rows shown                |
| `q`       | text                                    | empty      | Match trace name or ID            |
| `kind`    | a span kind                             | empty      | Keep traces containing that kind  |
| `host`    | hostname                                | empty      | Keep traces from that host        |
| `status`  | `all`, `error`                          | `all`      | Show every trace or failures only |
| `sort`    | `age`, `duration`, `spans`, `allocated` | `age`      | Sort column                       |
| `order`   | `asc`                                   | descending | Reverse the selected sort         |

Unknown values fall back to the default.

Examples:

```text
/debug/oida/traces?q=invoice
/debug/oida/traces?kind=database&status=error
/debug/oida/traces?host=api.example&sort=duration
```

## Live activity

The live view shows running and recently completed traces in one feed. Running traces show their current state and elapsed time. Set `Options.LiveStream` to false to use periodic refreshes instead. `Options.RefreshInterval` controls the interval; zero disables periodic refreshes.

## Trace details

A trace detail page shows:

- Trace ID, name, status, duration, service, and start time
- The timing and overlap of recorded spans
- Time grouped by span kind
- The span tree with names, offsets, durations, and errors, plus source locations when `Span.SetSource` recorded them
- Span attributes, including statements recorded as `query`, `sql`, `statement`, or `cql`
- Transaction attributes recorded on the trace, keys read as labels and byte-valued keys read as sizes
- HTTP request and response details when the trace came from a request
- Heap delta, allocated bytes, allocations, GC cycles, and GC pause
- A Log disclosure after the spans, showing the entries recorded with `Info` and `Error`: offset from the trace start, level, the span each entry was written under, and the message with its key/value pairs

The Log disclosure works without scripting, remembers its state when storage is available, and names its entry count. A trace without entries shows how to record one; entries over the `MaxSpansPerTrace` bound are dropped and counted. The plain text rendering carries the same table, and the trace JSON carries the entries under `logs`.

Memory values under System are process-wide observations. Concurrent traces can overlap, so use them to identify trends rather than as isolated accounting.

A trace that recorded `memory_limit` shows it under Transaction, and shows what it used of it as a share once it also recorded `memory_usage`. When its spans recorded `memory_usage`, the span table gains a memory column, each reading drawn against the largest one in the trace. The column is the memory curve of the request, and the row where the curve steps is the span that allocated. How close the request came to its limit is one number, and it is in the Transaction table rather than in every row. Both attributes are optional, and a Go service records neither by default; see [the instrumentation guide](guide-instrumentation.md).

The same readings are drawn as a memory graph after the span and log disclosures: a step line over the trace, one point per span that recorded `memory_usage`, placed where the span finished. The line holds flat between readings and steps where one was taken, so the step is the span that allocated; hovering a stretch of the line names it. A one-line legend compares memory at the start, middle, and end of the trace. The scale runs to the peak, and a `memory_limit` up to twice the peak is drawn as a dashed reference line, so a small request keeps its shape rather than flattening against a distant limit. A trace whose spans recorded no memory draws neither the graph nor the column.

## Funnels

The funnel view groups the funnel steps of the retained sessions and draws the transitions as a DAG. Each step shows its count, its unique sessions, and the host and route where it most often ran. Each transition shows its count, its unique sessions, and the average and median time between the two steps. The `?host=` filter narrows the graph to one domain and follows its step links, and `?format=json` or `?format=text` answers the same graph for a tool or a terminal.

A step is recorded with `funnel.step` on a trace or on every `KindEvent` span. The browser library takes one from `data-oida-event` or the `oida-event` meta tag; a handler records one with `oida.Event`. An empty graph names both.

## Statistics

Statistics group HTTP traces by host and routed pattern. With route patterns configured, requests such as `/users/1` and `/users/2` appear under one `GET /users/{id}` row.

Each row includes count, failures, traffic share, average and maximum duration, average response bytes, average allocated bytes, and average span count. The number of rows is controlled by `Options.TopRequests`. The `?host=` filter narrows the rows to one domain.

## JSON and plain text

Use `?format=json` or request `Accept: application/json` for JSON. Use `?format=text`, request `Accept: text/plain`, or call the endpoint with `curl` for plain text.

JSON responses are specific to each view:

| Path          | JSON value                                       |
|---------------|--------------------------------------------------|
| `/`           | `[]HostStat`                                     |
| `/traces`     | `[]Trace` after filtering, sorting, and limiting |
| `/live`       | `[]Trace` containing traces currently in flight  |
| `/stats`      | `Stats`                                          |
| `/funnels`    | `Funnel`                                         |
| `/trace/{id}` | `Trace`                                          |

Examples:

```bash
curl -s 'http://localhost:8080/debug/oida/traces?format=json' | jq '.[0]'
curl -s 'http://localhost:8080/debug/oida/stats?format=json' | jq '.top'
curl -s 'http://localhost:8080/debug/oida/traces?format=text'
```

## Access control

The dashboard can expose request paths, user agents, errors, and span attributes. Keep it on an internal listener, or gate it with the authentication options before mounting it on a public listener. Checks run in this order:

1. `Options.Authorize`, when set. A rejected request receives a 404 response.
2. `Options.AllowedNetworks`, when set. A peer outside the listed CIDR ranges also receives a 404.
3. Credentials, when `Options.Users`, `Options.UsersFile`, `Options.AuthorizeUser` or `Options.SigningSecret` is set. A request carrying a valid `oida_session` cookie or an `Authorization: Bearer` token signed with `Options.SigningSecret` passes.

```go
opts.Authorize = func(r *http.Request) bool {
	return allowed(r)
}
```

With none of the options set, every request is served.

## The login screen

When credentials are required, a request without them lands on `{OIDA_PATH}/login`: a browser is redirected there with the requested page in `?back` (URL encoded, query included), and a JSON or plain text request receives a 401 instead, since it cannot fill in a form. GET renders the form, POST checks the username and password against the configured users and `AuthorizeUser`, and a successful login sets the `oida_session` cookie and returns to the `back` target. Only a location inside the dashboard qualifies; anything else lands on the overview, so the parameter cannot redirect off the site. A failed login re-renders the form with a 401 and keeps the username.

The screen renders none of the recorded data, and no process facts beyond the wordmark. The embedded assets under `{OIDA_PATH}/assets/` stay reachable without credentials, because the screen loads its stylesheet from there; the asset tree holds nothing recorded.

The fields behind this, and how to mint bearer tokens, are in [the configuration guide](guide-configuration.md).
