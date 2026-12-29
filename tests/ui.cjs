const { JSDOM } = require("jsdom"),
  fs = require("node:fs"),
  assert = require("node:assert/strict");
const ui = __dirname + "/../ui/";
const dom = new JSDOM(fs.readFileSync(ui + "index.html", "utf8"), {
  runScripts: "outside-only",
  url: "https://wails.localhost",
});
const w = dom.window,
  $ = (s) => w.document.querySelector(s),
  click = (s) =>
    $(s).dispatchEvent(new w.MouseEvent("click", { bubbles: true })),
  wait = () => new Promise((r) => setTimeout(r, 10));
let calls = 0,
  exported,
  closed;
const report = {
  Key: 1,
  Review: {
    Demo: true,
    Name: "Ejemplo",
    Files: 7,
    Skipped: 0,
    Truncated: 0,
    Findings: [
      {
        ID: "S01",
        File: "<img src=x>",
        Line: 3,
        Title: "Ejemplo",
        Area: "IA",
        Why: "Texto",
        Fix: "Solución",
        Level: "Alta",
      },
    ],
  },
};
w.scrollTo = () => {};
w.go = {
  main: {
    App: {
      Language: async () => "es",
      English: async () => ({ S01: { Title: "Test", Why: "Why", Fix: "Fix" } }),
      RecheckDemo: async () => ({ ...report, Key: 2 }),
      Compare: async () => ({
        Rows: [{ Status: "persistent", Index: 0, Previous: false }],
      }),
      Demo: async () => report,
      Import: async () => ({
        ...report,
        Key: 2,
        Review: { ...report.Review, Name: "<img src=x>", Demo: false },
      }),
      CloseReview: async (key) => (closed = key),
      Preview: async () => "<preview>",
      Ask: async (k, m, c, p) => {
        calls++;
        assert.equal(c.Key, "prueba");
        assert.equal(p, "<preview>");
        return "<img src=x>";
      },
      Export: async (k, done) => {
        exported = [k, ...done];
        return true;
      },
    },
  },
};
w.eval(fs.readFileSync(ui + "app.js", "utf8"));
(async () => {
  await wait();
  assert.equal($("#num").textContent, "1");
  assert.ok($(".map"));
  click("#plan");
  await wait();
  click("#recheck");
  await wait();
  assert.ok($("#tasks button"));
  $("#lang").value = "en";
  $("#lang").onchange();
  await wait();
  assert.equal($("h1").textContent, "Remediation plan");
  assert.ok($("#tasks").textContent.includes("Persistent"));
  click("#ask");
  await wait();
  assert.equal($("#mode").value, "3");
  click("[data-nav=home]");
  click("#close");
  await wait();
  $("#lang").value = "auto";
  $("#lang").onchange();
  await wait();
  click("[data-area=IA]");
  assert.ok($("#mark"));
  click("#mark");
  click("#save");
  await wait();
  assert.deepEqual(exported, [1, 0]);
  click("#open");
  await wait();
  assert.equal($("#page img"), null);
  click("#plan");
  await wait();
  click("#ask");
  await wait();
  assert.equal(calls, 0);
  click("#send");
  $("#key").value = "prueba";
  click("#apply");
  await wait();
  assert.equal(calls, 0);
  click("#send");
  await wait();
  assert.equal(calls, 1);
  assert.equal($(".answer").textContent, "<img src=x>");
  assert.equal($("#page img"), null);
  click("[data-nav=settings]");
  click("#forget");
  assert.equal($("#key").value, "");
  click("[data-nav=home]");
  click("#close");
  await wait();
  assert.equal(closed, 2);
  click("[data-nav=help]");
  assert.ok($("#demo"));
  assert.equal(w.localStorage.length, 1);
  assert.equal(w.localStorage.getItem("language"), "auto");
  console.log(
    "UI OK • demo, filter, status, export, open, consent, escape, clear, close, help",
  );
  dom.window.close();
})().catch((e) => {
  console.error(e, $("#toast").textContent);
  process.exitCode = 1;
  dom.window.close();
});
