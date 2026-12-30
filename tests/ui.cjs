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
let copies = 0,
  calls = 0,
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
      History: async () => [
        {
          ID: 5,
          Saved: "2026-01-01",
          Reviewed: 1,
          Working: 1,
          High: 1,
          Total: 3,
          Pair: true,
          New: 1,
          Persistent: 2,
          Absent: 2,
          Unknown: 0,
          Partial: true,
        },
        { ID: 4, Saved: "2025-12-30", Reviewed: 0, Total: 0 },
        { ID: 3, Saved: "2025-12-28", Demo: true, Reviewed: 0, Total: 7 },
      ],
      SaveReview: async (id, key) => {
        assert.equal(id, 1);
        assert.equal(key, 1);
      },
      ImportReport: async () => ({
        Key: 4,
        Review: {
          ...report.Review,
          Demo: false,
          External: true,
          Details: ["<img src=x>"],
          Findings: [
            { ...report.Review.Findings[0], ID: "X01", Area: "Externo" },
          ],
        },
      }),
      ProjectSource: async () => ({}),
      RememberSource: async () => ({}),
      Sessions: async () => [],
      Workspaces: async () => [{ ID: 1, Name: "<img src=x>", Reviews: 0 }],
      LoadKey: async () => ({}),
      CanRememberKey: async () => false,
      SaveKey: async () => {},
      ForgetKey: async () => {},
      VoiceRequested: async () => false,
      Edits: async () => [],
      Language: async () => "es",
      English: async () => ({ S01: { Title: "Test", Why: "Why", Fix: "Fix" } }),
      RecheckDemo: async () => ({ ...report, Key: 2 }),
      Compare: async () => ({
        Rows: [{ Status: "persistent", Index: 0, Previous: false }],
      }),
      Demo: async () => report,
      DemoHAR: async () => ({
        ...report,
        Key: 3,
        Review: {
          ...report.Review,
          Name: "Atlas.har",
          Capture: {
            Entries: 2,
            Headers: 1,
            Cookies: 2,
            Parameters: 3,
            Bodies: 4,
          },
        },
      }),
      PreviewHAR: async (k, opts) => ({
        Sample: opts.Methods ? "POST" : "GET",
        Methods: opts.Methods ? 2 : 0,
        Statuses: 0,
        Bytes: 100,
        Digest: opts.Methods ? "new" : "old",
      }),
      SaveHAR: async (k, opts, digest) => {
        assert.equal(k, 3);
        assert.equal(digest, "new");
        assert.equal(opts.Methods, true);
        copies++;
        return { Saved: copies > 1, Entries: 2 };
      },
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
w.eval(
  [
    "activity.js",
    "sessions.js",
    "voice.js",
    "guide.js",
    "projects.js",
    "workflow.js",
    "redact.js",
    "inventory.js",
    "packs.js",
    "app.js",
  ]
    .map((f) => fs.readFileSync(ui + f, "utf8"))
    .join("\n"),
);
(async () => {
  await wait();
  click("#demo");
  await wait();
  assert.equal($("#num").textContent, "1");
  assert.ok($(".map"));
  const key = (target, key) =>
    target.dispatchEvent(
      new w.KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }),
    );
  key(w.document, "F6");
  assert.equal(w.document.activeElement, $("[data-nav=home]"));
  $("[data-nav=home]").focus();
  key(w.document.activeElement, "ArrowDown");
  assert.equal(w.document.activeElement, $("[data-nav=list]"));
  key(w.document.activeElement, "F6");
  assert.equal(w.document.activeElement, $("#page"));
  key($("[data-area]"), " ");
  assert.equal($("[aria-current=page]").dataset.nav, "list");
  click("[data-nav=home]");
  click("[data-nav=work]");
  await wait();
  assert.ok($("#newWork"));
  assert.equal(w.document.querySelectorAll(".trendBar").length, 2);
  assert.ok($("#trendInfo").textContent.includes("Cobertura parcial"));
  assert.ok($("#trendInfo").textContent.includes("1 en curso"));
  assert.equal(w.document.querySelectorAll(".changeCounts strong").length, 4);
  click(".trendBar");
  assert.ok($("#trendInfo").textContent.includes("0 / 0"));
  $("#trendScope").value = "demo";
  $("#trendScope").dispatchEvent(new w.Event("change"));
  assert.ok($("#trendInfo").textContent.includes("#3"));
  assert.ok($("[data-restore]"));
  const save = w.go.main.App.SaveReview;
  w.go.main.App.SaveReview = async () => {
    throw new Error("storage");
  };
  click("#saveReview");
  await wait();
  assert.equal($("#saveRecovery").hidden, false);
  assert.equal($("#saveReview").disabled, false);
  w.go.main.App.SaveReview = save;
  click("#saveReview");
  await wait();
  assert.equal($("#page img"), null);
  click("#editWork");
  assert.equal($("#renameWork").hidden, false);
  click("[data-remove]");
  assert.ok($("#delete-5 #confirmDelete"));
  click("#deleteWork");
  assert.equal($("#delete-5 #confirmDelete"), null);
  assert.ok($("#confirmWork #confirmDelete"));
  assert.equal(w.document.querySelectorAll("#confirmDelete").length, 1);
  click("#cancelDelete");
  click("[data-nav=home]");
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
  $("#noteEdit").value = "<img src=x>";
  $("#noteEdit").dispatchEvent(new w.Event("input"));
  $("#stateEdit").value = "working";
  $("#stateEdit").dispatchEvent(new w.Event("change"));
  $("#priorityEdit").value = "Media";
  $("#priorityEdit").dispatchEvent(new w.Event("change"));
  assert.equal($("#noteEdit").value, "<img src=x>");
  assert.equal($("#page img"), null);
  assert.equal($("#stateEdit").value, "working");
  click("#mark");
  click("#save");
  await wait();
  assert.deepEqual(exported, [1, 0]);
  click("[data-nav=start]");
  click("#file");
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
  $("#kind").value = "custom";
  $("#kind").dispatchEvent(new w.Event("change"));
  assert.equal($("#key").value, "");
  $("#key").value = "synthetic";
  $("#base").value = "https://example.invalid";
  $("#base").dispatchEvent(new w.Event("input"));
  assert.equal($("#key").value, "");
  assert.equal(calls, 1);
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
  click("[data-nav=har]");
  click("#harDemo");
  await wait();
  assert.equal($("#harSample").textContent, "GET");
  assert.equal($("#statuses").checked, false);
  $("#methods").click();
  assert.ok($("#saveHAR").disabled);
  await wait();
  assert.equal($("#harSample").textContent, "POST");
  click("#saveHAR");
  await wait();
  assert.equal($("#harResult").textContent, "");
  click("#saveHAR");
  await wait();
  assert.ok($("#harResult").textContent.includes("verificada"));
  assert.equal(copies, 2);
  assert.equal(calls, 1);
  $("#lang").value = "en";
  $("#lang").onchange();
  await wait();
  assert.equal($("#saveHAR").textContent, "Save and verify copy");
  assert.equal($("#methods").checked, true);
  click("[data-nav=work]");
  await wait();
  click("#importReport");
  await wait();
  click("#extResults");
  assert.ok($("#results .notice").textContent.includes("<img"));
  assert.equal($("#page img"), null);
  console.log(
    "UI OK • demo, filter, status, export, open, consent, escape, clear, close, help, HAR preview, cancellation, save",
  );
  dom.window.close();
})().catch((e) => {
  console.error(e, $("#toast").textContent);
  process.exitCode = 1;
  dom.window.close();
});
