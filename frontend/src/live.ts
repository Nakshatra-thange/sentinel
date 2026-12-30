export function span(text: string, p: number[]) {
  const a = Array.from(text),
    [l, r] = p;
  if (
    !Number.isInteger(l) ||
    !Number.isInteger(r) ||
    l < 0 ||
    r <= l ||
    r > a.length
  )
    return [text, "", ""];
  return [a.slice(0, l).join(""), a.slice(l, r).join(""), a.slice(r).join("")];
}
export function changed(a: string, b: string) {
  const x = Array.from(a),
    y = Array.from(b);
  let l = 0,
    r = 0;
  while (l < Math.min(x.length, y.length) && x[l] === y[l]) l++;
  while (r < Math.min(x.length, y.length) - l && x.at(-r - 1) === y.at(-r - 1))
    r++;
  return [
    y.slice(0, l).join(""),
    x.slice(l, x.length - r).join(""),
    y.slice(l, y.length - r).join(""),
    y.slice(y.length - r).join(""),
  ];
}
export class Cursor {
  last = 0n;
  consume(frame: string) {
    const id = /^id: *(\d+)$/m.exec(frame);
    if (!id || BigInt(id[1]) <= this.last) return false;
    this.last = BigInt(id[1]);
    return true;
  }
}
export class Epoch {
  n = 0;
  begin() {
    const token = ++this.n;
    return () => token === this.n;
  }
}
export function connect(
  url: string,
  key: string,
  c: Cursor,
  status: (s: string) => void,
  refresh: () => void,
) {
  const ctrl = new AbortController();
  let timer = 0,
    delay = 500;
  async function run() {
    try {
      status("Connecting");
      const r = await fetch(url, {
        signal: ctrl.signal,
        headers: {
          Authorization: "Bearer " + key,
          ...(c.last ? { "Last-Event-ID": String(c.last) } : {}),
        },
      });
      if (!r.ok || !r.body) {
        if (r.status === 409) c.last = 0n;
        throw Error();
      }
      if (ctrl.signal.aborted) return;
      status("Connected");
      refresh();
      const reader = r.body.pipeThrough(new TextDecoderStream()).getReader();
      let buffer = "";
      while (true) {
        const { value, done } = await reader.read();
        if (done || ctrl.signal.aborted) break;
        delay = 500;
        const frames = (buffer + value).replaceAll("\r\n", "\n").split("\n\n");
        buffer = frames.pop()!;
        let dirty = false;
        for (const frame of frames) if (c.consume(frame)) dirty = true;
        if (dirty) refresh();
      }
    } catch {}
    if (!ctrl.signal.aborted) {
      status("Reconnecting");
      timer = window.setTimeout(run, delay);
      delay = Math.min(delay * 2, 8000);
    }
  }
  void run();
  return () => {
    ctrl.abort();
    clearTimeout(timer);
  };
}
