// The browser library runs over a stub of the DOM it reads: the globals it
// expects, the recorder it posts into and the handles a test fires events with.
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { test } from "node:test";
import vm from "node:vm";

const library = path.join(__dirname, "..", "dist", "oida-trace.js");

type Attributes = Record<string, string>;

interface StubElement {
  tagName: string;
  own: Attributes;
  textContent: string;
  attributes: { name: string; value: string }[];
  listeners: Record<string, ((event?: unknown) => void)[]>;
  getAttribute(name: string): string | null;
  hasAttribute(name: string): boolean;
  setAttribute(name: string, value: string): void;
  removeAttribute(name: string): void;
  closest(selector: string): StubElement | null;
  addEventListener(type: string, fn: (event?: unknown) => void): void;
  sync(): void;
}

interface Post {
  transactions: Record<string, any>[];
}

interface World {
  sandbox: any;
  posted: Post[];
  beacons: { url: string; body: Post }[];
  calls: { url: string; init: any }[];
  storage: Map<string, string>;
  local: Map<string, string>;
  fire(target: "window" | "document", type: string, event?: any): void;
  mutate(node: StubElement): void;
  tick(): void;
  advance(ms: number): void;
}

interface WorldOptions {
  meta?: Attributes;
  attributes?: Attributes;
  local?: Attributes;
  navigation?: Record<string, unknown>;
}

// element returns a stub node carrying attributes and text.
function element(tag: string, attributes?: Attributes, text?: string): StubElement {
  const node: StubElement = {
    tagName: tag.toUpperCase(),
    own: Object.assign({}, attributes),
    textContent: text || "",
    attributes: [],
    listeners: {},
    getAttribute(name: string): string | null {
      return name in this.own ? this.own[name] : null;
    },
    hasAttribute(name: string): boolean {
      return name in this.own;
    },
    setAttribute(name: string, value: string): void {
      this.own[name] = value;
      this.sync();
    },
    removeAttribute(name: string): void {
      delete this.own[name];
      this.sync();
    },
    closest(selector: string): StubElement | null {
      return matches(this, selector) ? this : null;
    },
    addEventListener(type: string, fn: (event?: unknown) => void): void {
      (this.listeners[type] = this.listeners[type] || []).push(fn);
    },
    sync(): void {
      this.attributes = Object.keys(this.own).map((name) => ({ name, value: this.own[name] }));
    },
  };
  node.sync();
  return node;
}

// matches tests a node against the comma separated selector the library uses.
function matches(node: StubElement, selector: string): boolean {
  return selector.split(",").some((part) => {
    part = part.trim();
    if (part.startsWith("[")) {
      const name = part.slice(1, -1).split("=")[0];
      return node.hasAttribute(name);
    }
    return node.tagName.toLowerCase() === part;
  });
}

// world returns the globals the library reads, the recorder it posts into and
// the handles a test fires events with.
function world(options: WorldOptions = {}): World {
  const posted: Post[] = [];
  const beacons: { url: string; body: Post }[] = [];
  const calls: { url: string; init: any }[] = [];
  const timers: { fn: () => void; delay: number; id: number; cleared?: boolean; ran?: boolean }[] = [];
  const documentListeners: Record<string, ((event?: unknown) => void)[]> = {};
  const windowListeners: Record<string, ((event?: unknown) => void)[]> = {};
  const observers: { fn: (records: any[]) => void }[] = [];
  const storage = new Map<string, string>();
  const local = new Map<string, string>(Object.entries(options.local || {}));
  let counter = 0;
  let clock = 100;

  const documentElement = element("html", {});
  const body = element("body", {});
  const navigation = Object.assign(
    {
      type: "navigate",
      redirectCount: 0,
      nextHopProtocol: "h2",
      transferSize: 4096,
      activationStart: 0,
      redirectStart: 0,
      redirectEnd: 0,
      workerStart: 0,
      fetchStart: 1,
      domainLookupStart: 2,
      domainLookupEnd: 6,
      connectStart: 6,
      secureConnectionStart: 9,
      connectEnd: 20,
      requestStart: 21,
      responseStart: 140,
      responseEnd: 152,
      domContentLoadedEventEnd: 420,
      domComplete: 800,
      loadEventStart: 800,
      loadEventEnd: 820,
    },
    options.navigation || {},
  );

  const sandbox: any = {
    console,
    JSON,
    Math: Object.create(Math),
    Object,
    Number,
    String,
    RegExp,
    Date,
    Uint8Array,
    URL,
    Headers: global.Headers,
    Blob: class Blob {
      parts: string[];
      constructor(parts: string[]) {
        this.parts = parts;
      }
    },
    location: { href: "https://task.cdn.si/runs?page=2", pathname: "/runs", search: "?page=2", host: "task.cdn.si", origin: "https://task.cdn.si" },
  };

  sandbox.Math.random = () => 0.5;

  sandbox.performance = {
    timeOrigin: 1700000000000,
    now: () => clock,
    getEntriesByType: (type: string) => (type === "navigation" ? [navigation] : []),
  };

  sandbox.navigator = {
    sendBeacon(url: string, blob: { parts: string[] }) {
      beacons.push({ url, body: JSON.parse(blob.parts[0]) });
      return true;
    },
  };

  sandbox.document = {
    currentScript: {
      src: "https://task.cdn.si/debug/oida/assets/oida-trace.js",
      getAttribute: (name: string) => (options.attributes && name in options.attributes ? options.attributes[name] : null),
    },
    documentElement,
    body,
    title: "Runs",
    referrer: "https://task.cdn.si/",
    readyState: "loading",
    visibilityState: "visible",
    querySelector(selector: string) {
      const name = /name="([^"]+)"/.exec(selector);
      const tags = options.meta || {};
      if (name && name[1] in tags) {
        return element("meta", { name: name[1], content: tags[name[1]] });
      }
      return null;
    },
    addEventListener(type: string, fn: (event?: unknown) => void) {
      (documentListeners[type] = documentListeners[type] || []).push(fn);
    },
  };

  sandbox.window = {
    performance: sandbox.performance,
    crypto: {
      // A counter rather than randomness, so a test asserts on the exact
      // identifiers the library wrote.
      getRandomValues(data: Uint8Array) {
        for (let i = 0; i < data.length; i++) {
          data[i] = i === data.length - 1 ? ++counter : 0xaa;
        }
        return data;
      },
    },
    sessionStorage: {
      getItem: (key: string) => (storage.has(key) ? storage.get(key) : null),
      setItem: (key: string, value: string) => storage.set(key, value),
      removeItem: (key: string) => storage.delete(key),
    },
    localStorage: {
      getItem: (key: string) => (local.has(key) ? local.get(key) : null),
      setItem: (key: string, value: string) => local.set(key, value),
      removeItem: (key: string) => local.delete(key),
    },
    history: {
      pushState(_state: unknown, _title: string, url: string) {
        const next = new URL(url, sandbox.location.href);
        Object.assign(sandbox.location, { href: next.href, pathname: next.pathname, search: next.search, hash: next.hash });
      },
      replaceState() {},
    },
    MutationObserver: class MutationObserver {
      fn: (records: any[]) => void;
      constructor(fn: (records: any[]) => void) {
        this.fn = fn;
        observers.push(this);
      }
      observe() {}
    },
    setTimeout(fn: () => void, delay: number) {
      timers.push({ fn, delay, id: timers.length + 1 });
      return timers.length;
    },
    clearTimeout(id: number) {
      const timer = timers.find((entry) => entry.id === id);
      if (timer) {
        timer.cleared = true;
      }
    },
    addEventListener(type: string, fn: (event?: unknown) => void) {
      (windowListeners[type] = windowListeners[type] || []).push(fn);
    },
    fetch(url: string, init: any) {
      calls.push({ url: String(url), init });
      if (String(url).indexOf("/collect") >= 0) {
        posted.push(JSON.parse(init.body));
        return Promise.resolve({ ok: true, json: () => Promise.resolve({ transactions: [{ id: "01K0RECORDED0000000000000A", traceparent: "00-" + "0".repeat(31) + "1-" + "0".repeat(15) + "1-01" }] }) });
      }
      return Promise.resolve({ ok: true, status: 200, json: () => Promise.resolve({}) });
    },
  };

  sandbox.window.window = sandbox.window;
  sandbox.Headers = global.Headers;

  vm.runInNewContext(fs.readFileSync(library, "utf8"), sandbox, { filename: "oida-trace.js" });

  return {
    sandbox,
    posted,
    beacons,
    calls,
    storage,
    local,
    fire(target: "window" | "document", type: string, event?: any) {
      const listeners = (target === "window" ? windowListeners : documentListeners)[type] || [];
      listeners.forEach((fn) => fn(event || {}));
    },
    mutate(node: StubElement) {
      observers.forEach((observer) => observer.fn([{ target: node }]));
    },
    tick() {
      const due = timers.filter((timer) => !timer.cleared && !timer.ran);
      due.forEach((timer) => {
        timer.ran = true;
        timer.fn();
      });
    },
    advance(ms: number) {
      clock += ms;
    },
  };
}

// loaded returns a world with its pageload queued and posted.
function loaded(options?: WorldOptions): World {
  const page = world(options);
  page.fire("window", "load");
  page.tick();
  return page;
}

// tx returns one posted transaction.
function tx(world: World, index: number): Record<string, any> {
  return world.posted[index].transactions[0];
}

// stored returns the session map the library wrote.
function stored(world: World): { id: string; seen: number } {
  return JSON.parse(world.local.get("oida.session") || "{}");
}

// The pageload.
test("a load posts one browser transaction", () => {
  const page = loaded();
  assert.equal(page.posted.length, 1);
  assert.equal(page.posted[0].transactions.length, 1);

  const pageTx = tx(page, 0);
  assert.equal(pageTx.name, "pageload /runs");
  assert.equal(pageTx.kind, "browser");
  assert.match(pageTx.trace_id, /^[0-9a-f]{32}$/);
  assert.match(pageTx.span_id, /^[0-9a-f]{16}$/);
  assert.equal(pageTx.parent_id, undefined);
  assert.equal(pageTx.started_at, 1700000000000);
  assert.equal(pageTx.duration_ms, 820);
  assert.equal(pageTx.attributes.url, "https://task.cdn.si/runs?page=2");
  assert.equal(pageTx.attributes.title, "Runs");
  assert.equal(pageTx.attributes.referrer, "https://task.cdn.si/");
  assert.equal(pageTx.attributes["navigation.type"], "navigate");
  assert.equal(pageTx.http.host, "task.cdn.si");
});

test("the Navigation Timing entry becomes spans", () => {
  const names = (tx(loaded(), 0).spans || []).map((span: any) => span.name).join(",");
  assert.equal(names, "dns,connect,tls,request,response,dom,interactive,load");

  const spans = tx(loaded(), 0).spans || [];
  assert.equal(spans.some((span: any) => span.name === "redirect" || span.name === "worker"), false);
  assert.equal(spans.some((span: any) => span.name === "request" && span.start_ms === 21 && span.duration_ms === 119), true);
});

// The server request that served the page.
test("a traceparent meta tag links the request that served the page", () => {
  const served = loaded({ meta: { traceparent: "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01", tracestate: "rojo=1" } });
  const servedTx = tx(served, 0);
  assert.match(servedTx.trace_id, /^[0-9a-f]{32}$/);
  assert.notEqual(servedTx.trace_id, "4bf92f3577b34da6a3ce929d0e0e4736");
  assert.equal(servedTx.attributes.served, "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01");
  assert.equal(servedTx.parent_id, undefined);
  assert.equal(servedTx.tracestate, "oida=" + servedTx.session_id + ",rojo=1");
});

// The session.
test("a pageload mints a ULID session and keeps it in localStorage", () => {
  const first = loaded();
  const firstTx = tx(first, 0);
  assert.match(firstTx.session_id, /^[0-9A-HJKMNP-TV-Z]{26}$/);
  assert.equal(stored(first).id, firstTx.session_id);
  assert.equal(first.sandbox.window.oidaTrace.session(), firstTx.session_id);

  const tp = first.sandbox.window.oidaTrace.traceparent();
  assert.equal(tp.split("-")[1], firstTx.trace_id);
});

test("a known session's trace is its ULID in hex", () => {
  const known = loaded({ local: { "oida.session": JSON.stringify({ id: "01ARZ3NDEKTSV4RRFFQ69G5FAV", seen: Date.now() }) } });
  assert.equal(tx(known, 0).trace_id, "01563e3ab5d3d6764c61efb99302bd5b");
});

test("a second pageload joins the same session and trace", () => {
  const first = loaded();
  const firstTx = tx(first, 0);
  const second = loaded({ local: { "oida.session": first.local.get("oida.session") as string } });
  const secondTx = tx(second, 0);
  assert.equal(secondTx.session_id, firstTx.session_id);
  assert.equal(secondTx.trace_id, firstTx.trace_id);
  assert.notEqual(secondTx.span_id, firstTx.span_id);
});

test("a session idle past the window is replaced", () => {
  const previous = "01ARZ3NDEKTSV4RRFFQ69G5FAV";
  const stale = loaded({
    local: { "oida.session": JSON.stringify({ id: previous, seen: Date.now() - 31 * 60 * 1000 }) },
  });
  const staleTx = tx(stale, 0);
  assert.match(staleTx.session_id, /^[0-9A-HJKMNP-TV-Z]{26}$/);
  assert.notEqual(staleTx.session_id, previous);
});

test("an idle window of 0 never expires the session", () => {
  const first = loaded();
  const firstTx = tx(first, 0);
  const never = loaded({
    attributes: { "data-session-idle": "0" },
    local: { "oida.session": JSON.stringify({ id: firstTx.session_id, seen: 1 }) },
  });
  assert.equal(tx(never, 0).session_id, firstTx.session_id);
});

// Routes.
test("a fragment or history change posts a route in the session", () => {
  const routing = loaded();
  const routed = tx(routing, 0);
  Object.assign(routing.sandbox.location, { href: "https://task.cdn.si/runs?page=2#home", hash: "#home" });
  routing.fire("window", "hashchange");
  const hashTx = tx(routing, 1);
  assert.equal(hashTx.name, "route /runs?page=2#home");
  assert.equal(hashTx.session_id, routed.session_id);
  assert.equal(hashTx.trace_id, routed.trace_id);
  assert.equal(hashTx.parent_id, undefined);
  assert.equal(hashTx.attributes.event, "hashchange");
  assert.equal(hashTx.attributes.from, "https://task.cdn.si/runs?page=2");

  routing.sandbox.window.history.pushState({}, "", "/inventory");
  const pushTx = tx(routing, 2);
  assert.equal(pushTx.attributes.event, "pushState");
  assert.equal(pushTx.name, "route /inventory");
  assert.equal(pushTx.session_id, routed.session_id);
  assert.equal(pushTx.trace_id, routed.trace_id);

  routing.fire("window", "popstate");
  assert.equal(routing.posted.length, 3);
});

// Actions.
test("a click posts an action under the pageload", () => {
  const click = loaded();
  click.advance(5);
  click.fire("document", "click", { target: element("button", { id: "run", class: "btn primary", "data-job": "go:test", "data-folder": "oida" }, " Run  tests ") });
  const inflight = click.sandbox.window.oidaTrace.traceparent();
  click.advance(30);
  click.tick();

  const actionTx = tx(click, 1);
  assert.equal(click.posted.length, 2);
  assert.equal(actionTx.name, "button event=click");
  assert.equal(actionTx.trace_id, tx(click, 0).trace_id);
  assert.equal(actionTx.session_id, tx(click, 0).session_id);
  assert.equal(actionTx.parent_id, tx(click, 0).span_id);
  assert.equal(inflight, "00-" + actionTx.trace_id + "-" + actionTx.span_id + "-01");
  assert.equal(actionTx.attributes.event, "click");
  assert.equal(actionTx.attributes.label, "Run tests");
  assert.equal(actionTx.attributes.id, "run");
  assert.equal(actionTx.attributes.class, "btn primary");
  assert.equal(actionTx.attributes["data-job"], "go:test");
  assert.equal(actionTx.attributes["data-folder"], "oida");
  assert.equal(actionTx.duration_ms, 30);
});

test("a click inside a link names the link", () => {
  const inner = loaded();
  const span = element("span", {}, "Run");
  span.closest = (selector: string) => (matches(span, selector) ? span : element("a", { href: "/runs/42" }, "Run"));
  inner.fire("document", "click", { target: span });
  inner.tick();
  const linkTx = tx(inner, 1);
  assert.equal(linkTx.name, "a event=click");
  assert.equal(linkTx.attributes.href, "/runs/42");
  assert.equal(inner.storage.has("oida.handoff"), false);
});

test("a click inside data-oida-event names the step", () => {
  const product = loaded();
  const card = element("div", { "data-oida-event": "product:open" });
  const buy = element("span", {}, "Buy");
  buy.closest = (selector: string) => (matches(buy, selector) ? buy : matches(card, selector) ? card : null);
  product.fire("document", "click", { target: buy });
  product.tick();
  assert.equal(tx(product, 1).attributes["funnel.step"], "product:open");
});

// Funnels.
test("a pageload meta tag names its funnel step", () => {
  const funnel = loaded({ meta: { "oida-event": "article:read" } });
  assert.equal(tx(funnel, 0).attributes["funnel.step"], "article:read");
});

test("a click with data-oida-event names its step and predecessor", () => {
  const funnel = loaded({ meta: { "oida-event": "article:read" } });
  funnel.fire("document", "click", {
    target: element("a", { href: "/login", "data-oida-event": "user:login", "data-oida-from": "article:read" }, "Sign in"),
  });
  funnel.advance(10);
  funnel.tick();
  const loginTx = tx(funnel, 1);
  assert.equal(loginTx.attributes["funnel.step"], "user:login");
  assert.equal(loginTx.attributes["funnel.from"], "article:read");
});

test("funnel names are trimmed and overlong names are dropped", () => {
  const trimmed = loaded({ meta: { "oida-event": " article:read ", "oida-from": " landing " } });
  assert.equal(tx(trimmed, 0).attributes["funnel.step"], "article:read");
  assert.equal(tx(trimmed, 0).attributes["funnel.from"], "landing");

  const long = "x".repeat(257);
  const dropped = loaded({ meta: { "oida-event": long, "oida-from": long } });
  assert.equal("funnel.step" in tx(dropped, 0).attributes, false);
  assert.equal("funnel.from" in tx(dropped, 0).attributes, false);

  const click = loaded();
  click.fire("document", "click", {
    target: element("a", { href: "/login", "data-oida-event": "  ", "data-oida-from": " " }, "Sign in"),
  });
  click.advance(10);
  click.tick();
  assert.equal("funnel.step" in tx(click, 1).attributes, false);
  assert.equal("funnel.from" in tx(click, 1).attributes, false);
});

test("oidaTrace.event posts an event in the session under the pageload", () => {
  const funnel = loaded({ meta: { "oida-event": "article:read" } });
  const custom = funnel.sandbox.window.oidaTrace.event("user:login", "article:read");
  funnel.tick();
  const customTx = tx(funnel, 1);
  const pageTx = tx(funnel, 0);
  assert.equal(customTx.kind, "event");
  assert.equal(customTx.name, "event user:login");
  assert.equal(customTx.attributes["funnel.step"], "user:login");
  assert.equal(customTx.attributes["funnel.from"], "article:read");
  assert.equal(customTx.session_id, pageTx.session_id);
  assert.equal(customTx.trace_id, pageTx.trace_id);
  assert.equal(customTx.parent_id, pageTx.span_id);
  assert.equal(custom && custom.kind, "event");
  assert.equal(funnel.sandbox.window.oidaTrace.event(" ", "article:read"), null);
  assert.equal(funnel.sandbox.window.oidaTrace.event("x".repeat(257)), null);
});

test("oidaTrace.event trims and drops empty predecessors", () => {
  const funnel = loaded();
  const custom = funnel.sandbox.window.oidaTrace.event(" user:login ", "  ");
  funnel.tick();
  const eventTx = tx(funnel, 1);
  assert.equal(eventTx.attributes["funnel.step"], "user:login");
  assert.equal("funnel.from" in eventTx.attributes, false);
  assert.equal(custom && custom.attributes["funnel.from"], undefined);
});

// Calls.
test("a call carries the action's traceparent and lands on it as a span", async () => {
  const fetching = loaded();
  fetching.fire("document", "click", { target: element("button", { id: "refresh" }, "Refresh") });
  const pending = fetching.sandbox.window.fetch("/api/runs", { method: "GET" });
  await pending;
  fetching.tick();

  const call = fetching.calls.find((entry) => entry.url === "/api/runs");
  const header = call && call.init && call.init.headers ? call.init.headers.get("traceparent") : "";
  assert.match(header, /^00-[0-9a-f]{32}-[0-9a-f]{16}-01$/);

  const action = tx(fetching, 1);
  assert.equal((action.spans || []).some((span: any) => span.name === "fetch /api/runs"), true);
  assert.equal(fetching.calls.some((entry) => entry.url.indexOf("/collect") >= 0 && entry.init.headers && entry.init.headers.get && entry.init.headers.get("traceparent")), false);
});

// Dialogs.
test("a dialog that opened and closed is an action", () => {
  const dialog = loaded();
  const form = element("dialog", { id: "folder", open: "" }, "");
  dialog.mutate(form);
  dialog.tick();
  assert.equal(tx(dialog, 1).name, "dialog event=open");

  form.removeAttribute("open");
  dialog.mutate(form);
  dialog.tick();
  assert.equal(tx(dialog, 2).name, "dialog event=close");
});

// The close.
test("the page is flushed with a beacon when it goes hidden", () => {
  const going = loaded();
  going.fire("document", "click", { target: element("a", { href: "/runs/42" }, "Open") });
  going.advance(1200);
  going.sandbox.document.visibilityState = "hidden";
  going.fire("document", "visibilitychange");

  assert.equal(going.beacons.length, 1);
  const closeTx = going.beacons[0].body.transactions.pop() || {};
  assert.equal(closeTx.attributes.event, "hidden");
  assert.equal(closeTx.attributes.visible_ms, 1300);
  assert.equal(going.beacons[0].body.transactions.some((entry: any) => entry.name === "a event=click"), true);
  assert.equal(closeTx.session_id, going.sandbox.window.oidaTrace.session());
});
