import { chromium } from "playwright";
import fs from "node:fs";
import assert from "node:assert/strict";
const root = fs.readFileSync("../.tmp/console5", "utf8").trim();
const keys = fs
  .readFileSync(root + "/keys", "utf8")
  .trim()
  .split(",");
const browser = await chromium.launch({
  executablePath:
    process.env.CHROME ||
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  args: [
    "--disable-background-networking",
    "--disable-component-update",
    "--no-first-run",
  ],
});
const p = await browser.newPage({ viewport: { width: 1440, height: 1050 } });
const origin = "http://127.0.0.1:18081";
await p.route("**/*", (r) =>
  new URL(r.request().url()).origin === origin ? r.continue() : r.abort(),
);
p.setDefaultTimeout(8500);
const errors = [];
p.on("pageerror", (e) => errors.push(e.message));
let resumed = false;
p.on("request", (r) => {
  if (r.url().endsWith("/stream") && r.headers()["last-event-id"])
    resumed = true;
});
const click = (name) =>
  p.getByRole("button", { name, exact: true }).first().click();
const see = (text) => p.getByText(text, { exact: false }).first().waitFor();
const shot = async (name) => {
  await p.waitForTimeout(330);
  await p.screenshot({
    path: "../docs/screenshots/" + name + ".png",
    fullPage: true,
  });
  console.log(name, "OK");
};
const login = async (key) => {
  await p.locator("input").fill(key);
  await click("Sign in");
};
const select = async (key) => {
  const s = p.getByLabel("Conversation", { exact: true });
  const v = await s
    .locator("option")
    .filter({ hasText: key + " ·" })
    .first()
    .getAttribute("value");
  await s.selectOption(v);
  return v;
};
try {
  await p.goto(origin);
  await login("invalid");
  await see("Access denied");
  await login(keys[0]);
  await see("Events processed");
  await shot("overview");
  await click("Live monitor");
  const id = await select("E");
  await see("Connected");
  await see("Invalidated");
  await see("PROVISIONAL");
  await see("RETRACTED");
  await p.locator("mark").first().waitFor();
  await shot("monitor");
  await click("Disconnect SSE");
  await see("Paused");
  await click("Reconnect SSE");
  await see("Connected");
  assert(resumed);
  await click("New correction demo");
  await see("Finalize corrected text");
  await p.getByText(id, { exact: true }).waitFor({ state: "hidden" });
  await see("PROVISIONAL");
  await see("Connected");
  await click("Disconnect SSE");
  await see("Paused");
  await click("Finalize corrected text");
  await p.waitForTimeout(500);
  await click("Reconnect SSE");
  await see("RETRACTED");
  await see("Invalidated");
  console.log("Live correction during disconnect recovered");
  await select("F");
  await see("Rejected");
  await shot("stale");
  await select("H");
  await see("SATISFIED");
  await shot("deadline");
  await select("U");
  await see("INDETERMINATE");
  await select("G");
  await see("VIOLATED");
  for (const k of ["B", "C", "D", "A"]) {
    await select(k);
    await see("Recorded Sarvam");
    console.log(
      k,
      await p.locator(".alert b").allTextContents(),
      await p.locator(".alert>.line .tag").allTextContents(),
    );
  }
  await click("Open replay");
  await click("Run recorded replay");
  await see("Canonical hashes match");
  await shot("replay");
  await click("Compare I2 v2");
  await see("Live hash unchanged");
  await see("INDETERMINATE");
  await shot("alternative");
  await click("History");
  await p.locator("input[type=search]").fill(id);
  await p.waitForFunction(
    () => document.querySelectorAll("tbody tr").length === 1,
  );
  await shot("history");
  await click("Policy library");
  await see("Synthetic demonstration");
  await shot("policies");
  await click("Research");
  await see("Targeted hybrid");
  await shot("research");
  await click("Infrastructure");
  await see("queued");
  await shot("infrastructure");
  fs.writeFileSync(root + "/pause", "");
  try {
    await see("Service degraded");
    await shot("degraded");
  } finally {
    fs.unlinkSync(root + "/pause");
  }
  await p
    .getByText("Service degraded")
    .waitFor({ state: "hidden", timeout: 15000 });
  await click("Sign out");
  await login(keys[1]);
  await see("No conversations found");
  assert(!(await p.locator("body").innerText()).includes(id));
  for (const [path, method] of [
    ["transcript", "GET"],
    ["replays", "POST"],
  ]) {
    const res = await p.request.fetch(
      origin + "/v1/conversations/" + id + "/" + path,
      {
        method,
        headers: { Authorization: "Bearer " + keys[1] },
        ...(method === "POST" ? { data: { mode: "recorded" } } : {}),
      },
    );
    assert.equal(res.status(), 404);
  }
  await click("Sign out");
  await login(keys[0]);
  await see("Events processed");
  await p.setViewportSize({ width: 390, height: 844 });
  await click("Live monitor");
  await see("Connected");
  await shot("mobile");
  assert(
    await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
  );
  assert.deepEqual(errors, []);
  console.log(
    "PASS authentication, SSE resume, revision, replay, service recovery, tenant denial, mobile",
  );
} catch (e) {
  console.log(errors, (await p.locator("body").innerText()).slice(0, 700));
  throw e;
} finally {
  await browser.close();
}
