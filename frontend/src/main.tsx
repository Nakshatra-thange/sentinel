import { startCorrection } from "./demo.ts";
import React, { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  ShieldCheck,
  LayoutGrid,
  AudioLines,
  History,
  BookOpen,
  RotateCcw,
  Activity,
  ChartNoAxesCombined,
  LogOut,
  ArrowUpRight,
  RefreshCw,
  Radio,
  ChevronRight,
} from "lucide-react";
import { changed, span, Cursor, Epoch, connect } from "./live.ts";
import "./style.css";
type Row = Record<string, any>;
type API = (path: string, data?: Row, signal?: AbortSignal) => Promise<any>;
const pages = [
  "Overview",
  "Live monitor",
  "History",
  "Policy library",
  "Replay Lab",
  "Infrastructure",
  "Research",
];
const icons = [
  LayoutGrid,
  AudioLines,
  History,
  BookOpen,
  RotateCcw,
  Activity,
  ChartNoAxesCombined,
];
const labels: Row = {
  A: "English guarantee",
  B: "Hindi guarantee",
  C: "Hinglish guarantee",
  D: "Negated guarantee",
  E: "Transcript correction",
  X: "Interactive correction",
  F: "Stale inference",
  G: "Missing disclosure",
  H: "Delayed disclosure",
  U: "Missing coverage",
};
const name = (r: Row) =>
  r.source?.startsWith("55555555-0000-4000-8000-")
    ? String.fromCharCode(+r.source.slice(-12))
    : "";
const title = (r: Row) =>
  labels[name(r)] ? name(r) + " · " + labels[name(r)] : r.id?.slice(0, 12);
const time = (t: string) => (t ? new Date(t).toISOString().slice(11, 23) : "—");
const pct = (v: number) => (v == null ? "—" : (100 * v).toFixed(1) + "%");
const badge = (s: string) => (
  <span
    className={
      "tag " +
      (/CONFIRMED|VIOLATED|blocked|unavailable|mismatch|degraded|failed|obsolete/.test(
        s,
      )
        ? "red"
        : /PENDING|PROVISIONAL|INDETERMINATE|partial|aged|Reconnecting|saturated/.test(
              s,
            )
          ? "gold"
          : /Connected|ready|SATISFIED|matched|available|ACTIVE|accepted|authoritative/.test(
                s,
              )
            ? "green"
            : "")
    }
  >
    {s}
  </span>
);
const brand = (
  <h2 className="brand">
    <ShieldCheck size={29} /> SENTINEL
  </h2>
);
function api(key: string): API {
  return async (path, data, signal) => {
    const r = await fetch("/v1/" + path, {
      method: data ? "POST" : "GET",
      signal,
      headers: {
        Authorization: "Bearer " + key,
        "Content-Type": "application/json",
        ...(path === "conversations"
          ? { "Idempotency-Key": crypto.randomUUID() }
          : {}),
      },
      body: data ? JSON.stringify(data) : undefined,
    });
    const v =
      path === "metrics" ? await r.text() : await r.json().catch(() => null);
    if (!r.ok && !v?.Status)
      throw Error(
        r.status === 401
          ? "Access denied. Check your local key."
          : "Request failed · HTTP " + r.status,
      );
    return v;
  };
}
function Login() {
  const [key, set] = useState(""),
    [msg, say] = useState("");
  if (key)
    return (
      <Desk
        token={key}
        logout={() => {
          set("");
          say("");
        }}
      />
    );
  return (
    <div className="login">
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          const k = String(new FormData(e.currentTarget).get("key")).trim();
          say("Connecting…");
          try {
            await api(k)("desk");
            set(k);
          } catch (e) {
            say(String(e));
          }
        }}
      >
        {brand}
        <h1>Open workspace</h1>
        <p>Connect to your local conversation service.</p>
        <label>
          Tenant access key
          <input autoComplete="off" name="key" type="password" required />
        </label>
        <button className="primary" disabled={msg === "Connecting…"}>
          Sign in <ChevronRight size={17} />
        </button>
        <p role="status">{msg}</p>
      </form>
    </div>
  );
}
function Desk({ token, logout }: { token: string; logout: () => void }) {
  const request = React.useMemo(() => api(token), [token]);
  const [page, go] = useState(0),
    [desk, put] = useState<Row>(),
    [selected, pick] = useState<Row>(),
    [q, filter] = useState<Row>({}),
    [error, fail] = useState(""),
    [diag, health] = useState<Row>({}),
    [pol, policies] = useState<Row[]>([]),
    [tick, update] = useState(0);
  const [demo, stage] = useState<Awaited<ReturnType<typeof startCorrection>>>(),
    [running, lock] = useState(false),
    [problem, issue] = useState("");
  const query = new URLSearchParams(page === 2 ? q : {}).toString();
  useEffect(() => {
    let timer = 0;
    const ctrl = new AbortController(),
      signal = ctrl.signal;
    async function poll() {
      try {
        const [x, d, p] = await Promise.all(
          ["desk?" + query, "diagnostics", "policies?limit=100"].map((k) =>
            request(k, undefined, signal),
          ),
        );
        if (!signal.aborted) {
          put(x);
          health(d);
          policies(p.items);
          fail("");
        }
      } catch (e) {
        if (!signal.aborted) fail(String(e));
      }
      if (!signal.aborted) timer = window.setTimeout(poll, 4000);
    }
    void poll();
    return () => {
      ctrl.abort();
      clearTimeout(timer);
    };
  }, [query, tick, request]);
  const rows: Row[] = desk?.items?.slice(0, 20) ?? [];
  const sel = rows.find((x) => x.id === selected?.id) ?? selected ?? rows[0];
  const open = (r: Row) => {
    pick(r);
    go(1);
  };
  const summary = desk?.summary;
  const bad = Object.values(diag).some((v) =>
    /degraded|unavailable|aged|blocked|saturated/.test(v),
  );
  return (
    <div className="shell">
      <aside>
        {brand}
        <small>Workspace</small>
        {pages.map((x, i) => {
          const Icon = icons[i];
          return (
            <button
              key={x}
              className={page === i ? "active" : ""}
              onClick={() => {
                if (page === 2 && i !== 2) put(undefined);
                go(i);
              }}
            >
              <Icon size={18} />
              {x}
            </button>
          );
        })}
        <footer>
          <small>Environment</small>
          <p>● &nbsp; Local {desk?.demo ? "demo" : "service"}</p>
          <button onClick={logout}>
            <LogOut size={17} /> Sign out
          </button>
        </footer>
      </aside>
      <main>
        <header>
          <span>
            Workspace &nbsp; / &nbsp; <b>{pages[page]}</b>
          </span>
          <span>
            {badge(bad ? "Service degraded" : diag.api ?? "Connecting")} &nbsp;
            Tenant · {desk?.tenant?.slice(-6)}{" "}
            <button aria-label="Refresh" onClick={() => update(tick + 1)}>
              <RefreshCw size={16} />
            </button>
          </span>
        </header>
        <article>
          <div className="line">
            <h1>{pages[page]}</h1>
            {desk?.demo && <small>Local demo &nbsp; / &nbsp; UTC</small>}
          </div>
          {error && (
            <p role="alert" className="warn">
              {error} · Data may be stale
            </p>
          )}
          {!desk ? (
            <p>Loading workspace…</p>
          ) : (
            <>
              {page === 0 && (
                <>
                  <div className="stats">
                    {Object.entries({
                      "Active calls": summary.active,
                      "Events processed": summary.processed,
                      "Pending inference": summary.pending,
                      "Open obligations": summary.due,
                      ...Object.fromEntries(
                        [
                          "Confirmed",
                          "Provisional",
                          "Retracted",
                          "Indeterminate",
                        ].map((k) => [
                          k,
                          summary.alerts?.[k.toUpperCase()] ?? 0,
                        ]),
                      ),
                    }).map(([k, v]) => (
                      <section key={k}>
                        <small>{k}</small>
                        <strong className={k}>{String(v)}</strong>
                      </section>
                    ))}
                  </div>
                  <div className="split">
                    <section>
                      <h3>
                        Worker processing <small>Recent events · ms</small>
                      </h3>
                      {summary.latency?.length ? (
                        <>
                          <div className="bars">
                            {[...summary.latency].reverse().map((v, i) => (
                              <i
                                key={i}
                                title={v / 1000 + " ms"}
                                style={{
                                  height:
                                    (100 * v) /
                                      Math.max(...summary.latency, 1) +
                                    "%",
                                }}
                              />
                            ))}
                          </div>
                          <p>
                            Last {summary.latency.length} events · peak{" "}
                            {Math.max(...summary.latency) / 1000} ms
                          </p>
                        </>
                      ) : (
                        <p>No samples</p>
                      )}
                      <h3>
                        API {badge(diag.api)} Model {badge(diag.model)}
                      </h3>
                    </section>
                    <section>
                      <h3>Recent alert changes</h3>
                      {summary.recent?.slice(0, 5).map((x: Row, i: number) => (
                        <div className="line row" key={i}>
                          <code>{time(x.at)}</code>
                          {x.code}
                          {badge(x.current_state)}
                        </div>
                      )) ?? "No activity"}
                    </section>
                  </div>
                </>
              )}
              {page === 2 && (
                <section className="filters">
                  {[
                    "search",
                    "lifecycle",
                    "alert",
                    "policy",
                    "language",
                    "from",
                    "to",
                    "review",
                    "settled",
                  ].map((k) => {
                    const opts: Row = {
                      lifecycle: [
                        "CREATED",
                        "ACTIVE",
                        "DRAINING",
                        "CLOSED",
                        "INCOMPLETE",
                      ],
                      alert: [
                        "PROVISIONAL",
                        "CONFIRMED",
                        "RETRACTED",
                        "INDETERMINATE",
                      ],
                      policy: [...new Set(pol.map((p) => p.code))],
                      language: ["en", "hi", "mixed", "unknown"],
                      review: ["true", "false"],
                      settled: ["true", "false"],
                    };
                    const props = {
                      value: q[k] ?? "",
                      onChange: (
                        e: React.ChangeEvent<
                          HTMLInputElement | HTMLSelectElement
                        >,
                      ) => filter({ ...q, [k]: e.target.value, offset: 0 }),
                    };
                    return (
                      <label key={k}>
                        {k}
                        {opts[k] ? (
                          <select {...props}>
                            <option value="">Any</option>
                            {opts[k].map((o: string) => (
                              <option key={o}>{o}</option>
                            ))}
                          </select>
                        ) : (
                          <input
                            type={k === "search" ? "search" : "date"}
                            placeholder="Conversation ID"
                            {...props}
                          />
                        )}
                      </label>
                    );
                  })}
                </section>
              )}
              {(page === 0 || page === 2) && (
                <section>
                  <h3>
                    Conversations{" "}
                    <button onClick={() => go(2)}>
                      View history <ArrowUpRight size={14} />
                    </button>
                  </h3>
                  <div className="scroll">
                    <table>
                      <thead>
                        <tr>
                          {[
                            "Conversation",
                            "Created",
                            "Language",
                            "Lifecycle",
                            "Confirmed",
                            "Pending jobs",
                            "Settled",
                            "",
                          ].map((k) => (
                            <th key={k}>{k}</th>
                          ))}
                        </tr>
                      </thead>
                      <tbody>
                        {rows.slice(0, page === 0 ? 6 : 20).map((x) => (
                          <tr key={x.id}>
                            <td>
                              <button onClick={() => open(x)}>
                                {title(x)}
                              </button>
                            </td>
                            <td>
                              {x.created_at.slice(0, 10)} · {time(x.created_at)}
                            </td>
                            <td>{x.langs?.join(", ") ?? "—"}</td>
                            <td>{badge(x.lifecycle)}</td>
                            <td>{x.confirmed}</td>
                            <td>{x.pending_inference}</td>
                            <td>{x.settled ? "Yes" : "No"}</td>
                            <td>
                              <button
                                onClick={() => open(x)}
                                aria-label="Inspect"
                              >
                                <ChevronRight size={16} />
                              </button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                  {!rows.length && <p>No conversations found</p>}
                  {page === 2 && (
                    <div className="line">
                      <button
                        disabled={!q.offset}
                        onClick={() => filter({ ...q, offset: q.offset - 20 })}
                      >
                        Previous
                      </button>
                      <button
                        disabled={desk.items.length <= 20}
                        onClick={() =>
                          filter({ ...q, offset: (q.offset ?? 0) + 20 })
                        }
                      >
                        Next
                      </button>
                    </div>
                  )}
                </section>
              )}
              {page === 1 && desk.demo && (
                <div className="line meta">
                  <button
                    disabled={running}
                    onClick={async () => {
                      lock(true);
                      issue("");
                      try {
                        if (demo) {
                          pick(demo);
                          await demo.correct();
                          stage(undefined);
                        } else {
                          const x = await startCorrection(request);
                          pick(x);
                          stage(x);
                        }
                        update(tick + 1);
                      } catch (e) {
                        issue(String(e));
                      } finally {
                        lock(false);
                      }
                    }}
                  >
                    {demo ? "Finalize corrected text" : "New correction demo"}
                  </button>
                  <small>
                    {problem ||
                      (demo
                        ? "Step 2 · wait for provisional"
                        : "Synthetic events · isolated workspace")}
                  </small>
                </div>
              )}
              {(page === 1 || page === 4) &&
                (sel ? (
                  <>
                    <div className="line picker">
                      <select
                        aria-label="Conversation"
                        value={sel.id}
                        onChange={(e) =>
                          pick(rows.find((x) => x.id === e.target.value))
                        }
                      >
                        {[sel, ...rows.filter((x) => x.id !== sel.id)].map(
                          (x) => (
                            <option key={x.id} value={x.id}>
                              {title(x)}
                            </option>
                          ),
                        )}
                      </select>
                      <code>{sel.id}</code>
                      <button onClick={() => go(page === 1 ? 4 : 1)}>
                        {page === 1 ? "Open replay" : "Inspect call"}{" "}
                        <ArrowUpRight size={15} />
                      </button>
                    </div>
                    {page === 1 ? (
                      <Monitor key={sel.id} {...{ request, sel, pol, token }} />
                    ) : (
                      <Replay key={sel.id} {...{ request, sel, pol }} />
                    )}
                  </>
                ) : (
                  <p>Select a conversation in History.</p>
                ))}
              {page === 3 && (
                <>
                  <p>
                    Synthetic demonstration policies · rules across all
                    categories, local semantic support for I1, I4, F2 and S1.
                  </p>
                  <div className="split">
                    {pol.map(({ config: x, active }) => (
                      <section key={x.code + x.version}>
                        <h3>
                          {x.code} · {x.name} v{x.version}
                          {badge(active ? "ACTIVE" : "Inactive")}
                        </h3>
                        <p>
                          {x.description} · {x.type} · {x.role}
                        </p>
                        {x.detector} → {x.required}{" "}
                        {x.seconds > 0 && "within " + x.seconds + "s"}
                        <p>
                          Exceptions · {x.exceptions?.join(", ")} {x.context}
                        </p>
                      </section>
                    ))}
                  </div>
                </>
              )}
              {page === 5 && <Infra {...{ request, diag }} />}
              {page === 6 && <Research />}
            </>
          )}
        </article>
      </main>
    </div>
  );
}
type Detail = { request: API; sel: Row; pol: Row[] };
function Monitor({ request, sel, pol, token }: Detail & { token: string }) {
  const [x, set] = useState<Row>(),
    [err, fail] = useState(""),
    [status, show] = useState("Connecting"),
    [paused, pause] = useState(false);
  const cursor = useRef(new Cursor()),
    base = "conversations/" + sel.id + "/";
  useEffect(() => {
    let timer = 0;
    const ctrl = new AbortController(),
      signal = ctrl.signal,
      epoch = new Epoch();
    async function load() {
      const current = epoch.begin();
      try {
        const parts = [
          "transcript",
          "alerts",
          "evidence",
          "decisions",
          "obligations",
        ];
        const arr = await Promise.all(
          [
            ...parts.map((k) => base + k + "?limit=100"),
            base + "compliance",
            "desk?id=" + sel.id,
          ].map((k) => request(k, undefined, signal)),
        );
        const history = await Promise.all(
          arr[1].items.map((a: Row) =>
            request(
              "alerts/" + a.id + "/transitions?limit=100",
              undefined,
              signal,
            ),
          ),
        );
        if (current() && !signal.aborted) {
          set({
            turns: arr[0].items,
            alerts: arr[1].items,
            facts: arr[2].items,
            dec: arr[3].items,
            obs: arr[4].items,
            c: arr[5],
            jobs: arr[6].items,
            history,
            limited:
              [...arr, ...history].some((v) => v.next_cursor != null) ||
              arr[6].items.length > 200,
          });
          fail("");
        }
      } catch (e) {
        if (current() && !signal.aborted) fail(String(e));
      }
    }
    const refresh = () => {
      clearTimeout(timer);
      timer = window.setTimeout(load, 80);
    };
    void load();
    const stop = paused
      ? undefined
      : connect("/v1/" + base + "stream", token, cursor.current, show, refresh);
    const poll = paused ? 0 : window.setInterval(load, 5000);
    return () => {
      ctrl.abort();
      stop?.();
      clearTimeout(timer);
      clearInterval(poll);
    };
  }, [request, paused]);
  if (!x) return <p>{err || "Loading transcript…"}</p>;
  const { turns, alerts, facts, obs, c, history, jobs, dec } = x;
  const policy = (p: Row) =>
    pol.find((v) => v.code === p.code && v.version === p.version)?.config;
  function quote(pos: number, code: string) {
    const t = turns.find((u: Row) => u.pos === pos),
      f = facts.find((v: Row) => v.pos === pos && v.code === code);
    if (!t || !f) return <p key={pos}>#{pos} · No span available</p>;
    const [a, b, d] = span(t.speech.text, f.fact.span);
    return (
      <blockquote key={pos} className={t.authoritative ? "" : "old"}>
        {a}
        {b && <mark>{b}</mark>}
        {d}
        <p>
          #{pos} · {t.utterance.slice(0, 8)} · {t.speech.role} · r{t.revision} ·{" "}
          {t.authoritative ? "current" : "invalidated"} · {f.fact.rule}
        </p>
      </blockquote>
    );
  }
  return (
    <>
      {err && <p className="warn">{err} · Snapshot stale</p>}
      {x.limited && (
        <p className="warn">
          Partial view · first 100 per collection and 201 job attempts.
        </p>
      )}
      <div className="line meta">
        <span>
          <Radio size={16} /> {badge(paused ? "Paused" : status)}{" "}
          {badge(c.lifecycle)} {sel.detection} · {c.pending_reviews} reviews
          pending
        </span>
        <button onClick={() => pause(!paused)}>
          {paused ? "Reconnect" : "Disconnect"} SSE
        </button>
      </div>
      <div className="monitor">
        <div>
          <section>
            <h3>
              Transcript <small>{turns.length} revisions</small>
            </h3>
            <p>
              {["A", "B", "C", "D"].includes(name(sel))
                ? "Recorded Sarvam playback + synthetic notice"
                : labels[name(sel)]
                  ? "Synthetic transcript fixture"
                  : "Source unverified"}{" "}
              ·{" "}
              {jobs.length
                ? sel.inference_config?.includes("guard32-targeted")
                  ? "Local model · jobs recorded"
                  : "Inference jobs recorded"
                : "No inference jobs"}
            </p>
            {!turns.length && <p>Waiting for speech</p>}
            {turns.map((t: Row, i: number) => {
              const prev = turns
                .slice(0, i)
                .reverse()
                .find((v: Row) => v.utterance === t.utterance);
              const [a, b, d, e] = changed(
                prev?.speech.text ?? "",
                t.speech.text,
              );
              const attempts = jobs.filter((j: Row) => j.pos === t.pos);
              return (
                <div className="turn" key={t.pos}>
                  <div className={"avatar " + t.speech.role}>
                    {t.speech.role[0].toUpperCase()}
                  </div>
                  <div>
                    <div className="line">
                      <b>
                        {t.speech.role} · {t.speech.language}
                      </b>
                      <code>{time(t.occurred_at)}</code>
                    </div>
                    <div className="tags">
                      #{t.pos} · r{t.revision}{" "}
                      {badge(t.final ? "Final" : "Partial")}{" "}
                      {badge(t.authoritative ? "authoritative" : "Invalidated")}
                    </div>
                    <div className={t.authoritative ? "speech" : "speech old"}>
                      {t.speech.text}
                    </div>
                    {prev && (b || d) && (
                      <p>
                        Change &nbsp; {a}
                        <del>{b}</del>
                        <ins>{d}</ins>
                        {e}
                      </p>
                    )}
                    {t.correction_reason && <p>{t.correction_reason}</p>}
                    {attempts.map((j: Row, k: number) => (
                      <div key={k}>
                        {j.code} {badge(j.disposition || j.state)}{" "}
                        {j.accepted === false && (
                          <p>
                            Rejected ·{" "}
                            {j.disposition === "obsolete"
                              ? "revision or dependency no longer authoritative"
                              : j.disposition}
                          </p>
                        )}
                      </div>
                    ))}
                    <details>
                      <summary>Evidence & provenance</summary>
                      <code>
                        {t.utterance} · {t.event_type} · {t.occurred_at}
                      </code>
                      {facts
                        .filter((f: Row) => f.pos === t.pos)
                        .map((f: Row) => (
                          <p key={f.code}>
                            {f.code} · {f.fact.result} · {f.fact.rule}{" "}
                            {f.fact.exception}
                          </p>
                        ))}
                      {attempts.map((j: Row, k: number) => (
                        <p key={k}>
                          {j.model} · generation {j.attempt ?? j.generation} ·{" "}
                          {j.fingerprint}
                        </p>
                      ))}
                    </details>
                  </div>
                </div>
              );
            })}
          </section>
          <section>
            <h3>Policy pins</h3>
            {Object.entries(c.policies ?? {}).map(([k, v]) => (
              <span className="tag" key={k}>
                {k} v{String(v)}
              </span>
            ))}
            <p>{sel.inference_config || sel.detection}</p>
          </section>
        </div>
        <div>
          <section>
            <h3>
              Alert inspector <small>{alerts.length} records</small>
            </h3>
            {!alerts.length && <p>No alert records</p>}
            {alerts.map((v: Row, i: number) => (
              <div className="alert" key={v.id}>
                <div className="line">
                  <b>
                    {v.code} · {policy(v)?.name} v{v.version}
                  </b>
                  {badge(v.state)}
                </div>
                <code>{v.id}</code>
                {history[i].items.map((h: Row) => (
                  <div className="step" key={h.n}>
                    {badge(h.current_state)} <code>{time(h.at)}</code>
                    <p>
                      {h.reason} · event #{h.cause}
                    </p>
                    {h.evidence_positions?.map((pos: number) =>
                      quote(pos, v.code),
                    )}
                  </div>
                ))}
              </div>
            ))}
          </section>
          <section>
            <h3>Obligations</h3>
            {!obs.length && <p>No obligations</p>}
            {obs.map((o: Row) => (
              <div key={o.code}>
                <div className="line">
                  <b>
                    {o.code} · {policy(o)?.name} v{o.version}
                  </b>
                  {badge(o.state)}
                </div>
                <p>
                  {policy(o)?.intervention} · {policy(o)?.detector} at{" "}
                  {time(sel.started)}
                </p>
                <div className="row line">
                  Deadline <code>{time(o.deadline)}</code>
                </div>
                <div className="row line">
                  Covered through <code>{time(c.coverage)}</code>
                </div>
                <div className="row line">
                  Timer fired <code>{time(o.fired)}</code>
                </div>
                {dec
                  .filter((v: Row) => v.code === o.code)
                  .filter(
                    (v: Row, i: number, a: Row[]) =>
                      !i ||
                      v.reason !== a[i - 1].reason ||
                      v.verdict !== a[i - 1].verdict ||
                      String(v.evidence_positions) !==
                        String(a[i - 1].evidence_positions),
                  )
                  .map((v: Row) => (
                    <div key={v.n}>
                      <p>
                        {v.verdict} · {v.reason} · #{v.cause}
                      </p>
                      {v.evidence_positions.map((n: number) =>
                        quote(n, v.code),
                      )}
                    </div>
                  ))}
              </div>
            ))}
          </section>
        </div>
      </div>
    </>
  );
}
function Replay({ request, sel, pol }: Detail) {
  const [v, set] = useState<Row>(),
    [msg, say] = useState(""),
    [busy, wait] = useState(false);
  const base = "conversations/" + sel.id + "/replays";
  async function run(data: Row) {
    wait(true);
    set(undefined);
    say("Reconstructing…");
    try {
      const result = await request(base, data);
      set(result);
      if (result.Alternative) {
        const check = await request(base, { mode: "recorded" });
        say(
          check.Original === result.Original && check.Original
            ? "Live hash unchanged"
            : "Live state changed or unavailable",
        );
      } else say("");
    } catch (e) {
      say(String(e));
    } finally {
      wait(false);
    }
  }
  const instant = pol.filter(
    (x) => sel.policies?.[x.code] === x.version && x.config.type === "instant",
  );
  const alt = pol.filter(
    (x) =>
      sel.policies?.[x.code] &&
      sel.policies[x.code] !== x.version &&
      ["instant", "temporal"].includes(x.config.type),
  );
  const [choice, choose] = useState("I1"),
    code = instant.find((x) => x.code === choice)?.code ?? instant[0]?.code;
  const [threshold, cut] = useState(0.8);
  return (
    <>
      <section>
        <h3>
          Recorded reconstruction {badge(sel.settled ? "Settled" : "Unsettled")}
        </h3>
        <p>
          Verify metadata and canonical fields against the journal. Partial or
          blocked runs cannot certify the full history.
        </p>
        <button
          className="primary"
          disabled={busy}
          onClick={() => run({ mode: "recorded" })}
        >
          Run recorded replay
        </button>
      </section>
      <section>
        <h3>Hypothetical alternatives</h3>
        <p>Uses recorded evidence and compatible scores. No model rerun.</p>
        <fieldset disabled={busy}>
          {code && (
            <>
              <select
                aria-label="Instant policy"
                value={code}
                onChange={(e) => choose(e.target.value)}
              >
                {instant.map((x) => (
                  <option key={x.code}>{x.code}</option>
                ))}
              </select>
              <button onClick={() => run({ mode: "deterministic", code })}>
                Rules only
              </button>
              {sel.inference_config &&
                !/gemini|reviewed/.test(sel.inference_config) &&
                ["I1", "I4", "F2", "S1"].includes(code) && (
                  <>
                    <button
                      onClick={() => run({ mode: "earlier_hybrid", code })}
                    >
                      Earlier hybrid
                    </button>
                    <input
                      aria-label="Threshold"
                      type="number"
                      step=".01"
                      min=".21"
                      max="1"
                      value={threshold}
                      onChange={(e) => cut(+e.target.value)}
                    />
                    <button
                      disabled={threshold <= 0.2 || threshold > 1}
                      onClick={() =>
                        run({ mode: "threshold", code, threshold })
                      }
                    >
                      Compare threshold
                    </button>
                  </>
                )}
            </>
          )}
          {alt.map((x) => (
            <button
              key={x.code + x.version}
              onClick={() =>
                run({ mode: "policy", code: x.code, version: x.version })
              }
            >
              Compare {x.code} v{x.version}
            </button>
          ))}
        </fieldset>
      </section>
      <p role="status">{msg}</p>
      {v && (
        <section>
          <h3>Replay result {badge(v.Status)}</h3>
          <p>
            {v.Diagnostic} · {v.Steps} steps · {v.ModelConfig} ·{" "}
            {JSON.stringify(v.Options)}
          </p>
          {["Original", "Rebuilt", "Alternative"].map(
            (k) =>
              v[k] && (
                <div key={k} className="row">
                  {k} &nbsp;<code>{v[k]}</code>
                </div>
              ),
          )}
          {v.Original && v.Rebuilt && (
            <p>
              {v.Original === v.Rebuilt
                ? "Canonical hashes match"
                : "Hash mismatch"}
            </p>
          )}
          {v.Differences?.map((s: string) => <p key={s}>{s}</p>)}
          {[...(v.Changes ?? []), ...(v.Window ? [v.Window] : [])].map(
            (r: Row, i: number) => (
              <div key={i}>
                <div className="split">
                  <section>
                    Original {badge(r.Before || "Absent")} {r.PreviousDeadline}
                  </section>
                  <section>
                    Alternative {badge(r.After || "Absent")} {r.Deadline}
                  </section>
                </div>
                {r.Code} {r.Anchor} {r.Reason} · Evidence{" "}
                {JSON.stringify(r.Evidence)}
              </div>
            ),
          )}
          {v.Alternative && !v.Window && !v.Changes?.length && (
            <p>No reported changes</p>
          )}
        </section>
      )}
    </>
  );
}
function Infra({ request, diag }: { request: API; diag: Row }) {
  const [m, set] = useState<Row>({}),
    [err, fail] = useState("");
  useEffect(() => {
    const ctrl = new AbortController();
    let timer = 0,
      prev: Row | undefined;
    async function read() {
      try {
        const text: string = await request("metrics", undefined, ctrl.signal);
        const now = performance.now(),
          next: Row = Object.fromEntries(
            text
              .trim()
              .split("\n")
              .filter((x) => x.startsWith("sentinel_"))
              .map((x) => {
                const [k, v] = x.slice(9).split(" ");
                return [k, +v];
              }),
          );
        const data = { ...next };
        for (const k of ["accepted_events", "processed_events"])
          data[k + "_per_second"] =
            prev && next[k] >= prev[k]
              ? (((next[k] - prev[k]) * 1000) / (now - prev.at)).toFixed(2)
              : "Sampling";
        data.reuse_share =
          next.reuse + next.model_responses
            ? pct(next.reuse / (next.reuse + next.model_responses))
            : "Unavailable";
        data.creation_to_commit = "Unavailable";
        if (!ctrl.signal.aborted) {
          set(data);
          fail("");
          prev = { ...next, at: now };
        }
      } catch (e) {
        if (!ctrl.signal.aborted) fail(String(e));
      }
      if (!ctrl.signal.aborted) timer = window.setTimeout(read, 3000);
    }
    void read();
    return () => {
      ctrl.abort();
      clearTimeout(timer);
    };
  }, [request]);
  return (
    <>
      {err && <p className="warn">{err}</p>}
      <section>
        <h3>Service diagnostics</h3>
        <div className="stats">
          {Object.entries(diag).map(([k, v]) => (
            <div key={k}>
              {k} {badge(v)}
            </div>
          ))}
        </div>
      </section>
      <p>
        Tenant database counts and API process metrics · rates between samples ·
        sums are cumulative. Worker health inferred from backlog.
      </p>
      <div className="split">
        {["State & gauges", "Totals & rates"].map((s, i) => (
          <section key={s}>
            <h3>{s}</h3>
            {Object.entries(m)
              .filter(
                ([k]) =>
                  Number(
                    /sum|total|attempts|events_per|^accepted_events|^processed_events|busy_seconds|pool_wait/.test(
                      k,
                    ),
                  ) === i,
              )
              .map(([k, v]) => (
                <div key={k} className="line row">
                  {k.replaceAll("_", " ")}
                  <code>{typeof v === "number" ? +v.toFixed(4) : v}</code>
                </div>
              ))}
          </section>
        ))}
      </div>
    </>
  );
}
function Research() {
  const [data, set] = useState<Row>(),
    [err, fail] = useState("");
  useEffect(() => {
    fetch("/results-v1.json")
      .then((x) => x.json())
      .then(set)
      .catch(() => fail("Research archive unavailable"));
  }, []);
  if (!data) return <p>{err || "Loading archive…"}</p>;
  const table = (rows: Row) => (
    <div className="scroll">
      <table>
        <thead>
          <tr>
            <th>Method / slice</th>
            {Object.keys(Object.values(rows)[0]).map((k) => (
              <th key={k}>{k}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Object.entries(rows).map(([k, r]) => (
            <tr key={k}>
              <td>{k}</td>
              {Object.values(r).map((v, i) => (
                <td key={i}>
                  {typeof v === "number" && !Number.isInteger(v)
                    ? v.toFixed(3)
                    : String(v ?? "—")}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
  const n = data.tables.Micro.Targeted.n;
  return (
    <>
      <section>
        <h3>Frozen internal holdout · v1</h3>
        <p>
          {n} scored parents +{" "}
          {Object.values<number>(data.ambiguous.Targeted).reduce(
            (a, b) => a + b,
          )}{" "}
          ambiguous probes · one turn each · synthetic, single author · no
          independent human annotation
        </p>
        <code>{data.fingerprint}</code>
        {Object.entries<Row>(data.tables.Micro).map(([k, v]) => (
          <div key={k} className="score">
            <b>{k}</b>
            <div>
              <i style={{ width: pct(v.F1) }} />
            </div>
            {pct(v.F1)} <code>{data.intervals[k].F1.map(pct).join(" – ")}</code>
          </div>
        ))}
        <p>
          F1 · paired parent bootstrap 95% intervals. AP / AN are positive /
          negative abstentions.
        </p>
        {table(data.tables.Micro)}
      </section>
      <section>
        <h3>Targeted hybrid · small slices</h3>
        {table(
          Object.fromEntries(
            Object.entries<Row>(data.tables)
              .filter(([k]) => /^(code|lang|script) /.test(k))
              .map(([k, v]) => [k, v.Targeted]),
          ),
        )}
      </section>
      <section>
        <h3>Revision strategies · synthetic schedules</h3>
        {table(data.revision)}
        <p>
          Times are simulated medians. These traces assume correct final inputs.
        </p>
      </section>
      <section>
        <h3>Historical comparisons and verification</h3>
        <p>
          Development / validation · n, TP, TN, FP, FN, AP, AN, P, R, F1,
          abstention, coverage. Gemini partial only · {data.gemini.valid}/
          {data.gemini.total} responses.
        </p>
        {Object.entries<string[]>(data.archive).map(([k, a]) => (
          <div key={k}>
            <h4>{k}</h4>
            {k === "audio" && (
              <p>
                Historical streams · send, data, final, journal, HTTP, rules,
                local, confirmed, client and SSE lag in ms. Individual examples
                only.
              </p>
            )}
            {k === "bench" && (
              <p>
                Workload, jobs, calls, reuse, queue / compute / creation /
                receipt in ms (p50/95/99), jobs/s, CPU %, RSS MiB, pending.
              </p>
            )}
            <pre>{a.join("\n")}</pre>
          </div>
        ))}
      </section>
    </>
  );
}
createRoot(document.getElementById("root")!).render(<Login />);
