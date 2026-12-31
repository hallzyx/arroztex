const { JSDOM } = require("jsdom"),
  fs = require("node:fs"),
  vm = require("node:vm"),
  assert = require("node:assert/strict");
const folder = __dirname + "/../ui/";
const dom = new JSDOM(fs.readFileSync(folder + "index.html", "utf8"), {
  runScripts: "outside-only",
  url: "https://wails.localhost",
});
const w = dom.window,
  $ = (s) => w.document.querySelector(s),
  click = (s) => $(s).click(),
  wait = () => new Promise((resolve) => setTimeout(resolve, 10));
const calls = [];
let copied = "";
w.scrollTo = () => {};
w.localStorage.setItem("arroztex-tour-seen", "1");
Object.defineProperty(w.navigator, "clipboard", {
  value: { writeText: async (s) => (copied = s) },
});
const incident = {
  Name: "<img src=x>",
  Lines: 2,
  Parsed: 2,
  Skipped: 0,
  From: "a",
  To: "b",
  Others: 1,
  Sources: [
    {
      Address: "203.0.113.9",
      Level: "Alta",
      Requests: 2,
      Errors: 1,
      First: "a",
      Last: "b",
      Signals: [
        {
          ID: "Q02",
          Title: "Sensitive",
          Why: "why",
          Count: 1,
          Examples: ["<img src=x onerror=alert(1)>"],
        },
      ],
    },
  ],
  Timeline: [{ Time: "a", Source: "203.0.113.9", Level: "Alta", Text: "t" }],
  Plan: [
    {
      Phase: "contener",
      Title: "Block",
      Why: "w",
      Changes: "c",
      Command: "sudo ufw insert 1 deny from 203.0.113.9",
      Undo: "u",
    },
  ],
};
const result = {
  Summary: "1",
  Checks: [{ Level: "Alta", Title: "<img>", Detail: "d", Fix: "f" }],
  Output: "",
};
const tool = async (v) => (calls.push(v), result);
w.go = {
  main: {
    App: {
      LoadKey: async () => ({}),
      VoiceRequested: async () => false,
      Language: async () => "es",
      English: async () => ({}),
      Workspaces: async () => [],
      AnalyzeLogText: async (text) => (calls.push(text), incident),
      AnalyzeLogFile: async () => ({}),
      ExportIncident: async () => true,
      CheckHeaders: tool,
      CheckMailHeaders: tool,
      ExtractIndicators: tool,
      InspectToken: tool,
      CheckIntegrity: async () => ({
        Folder: "web",
        Total: 2,
        First: false,
        Before: "x",
        Added: ["<img>.php"],
        Changed: [],
        Removed: [],
        Skipped: 0,
      }),
      SaveSnapshot: async () => ({}),
      AgentBrief: async (k, done, inc) => (calls.push([k, inc]), "brief"),
      SaveBrief: async () => true,
      AgentConnection: async (k, pick) =>
        pick
          ? {
              Folder: "<img>",
              Claude: "claude <img>",
              Codex: "c",
              Cursor: "{}",
            }
          : {},
    },
  },
};
for (const script of w.document.scripts) {
  const name = script.getAttribute("src");
  new vm.Script(fs.readFileSync(folder + name, "utf8"), {
    filename: name,
  }).runInContext(dom.getInternalVMContext());
}
(async () => {
  await wait();
  click("[data-nav=quarantine]");
  click("#sampleLog");
  await wait();
  assert.ok(calls[0].includes("/.env"), "practice attack is sent as text");
  assert.equal($("#page img"), null);
  click("[data-copy]");
  await wait();
  assert.equal(copied, incident.Plan[0].Command);
  click("#exportIncident");
  click("#repairCode");
  await wait();
  assert.ok($("#steps"), "repair leads to the one assistant");
  for (const id of ["headers", "mail", "indicators", "token"]) {
    click("[data-nav=tools]");
    click(`[data-tool=${id}]`);
    calls.length = 0;
    click("#toolSample");
    await wait();
    assert.equal(calls.length, 1, id);
    assert.equal($("#page img"), null, id);
  }
  assert.equal($("[data-nav=tools]").getAttribute("aria-current"), "page");
  click("[data-nav=tools]");
  click("[data-go=integrity]");
  click("#watch");
  await wait();
  assert.ok($("#accept"));
  assert.equal($("#page img"), null);
  click("[data-nav=tools]");
  calls.length = 0;
  click("[data-go=bridge]");
  await wait();
  assert.equal($("#brief").value, "brief");
  assert.deepEqual(calls.at(-1), [0, true], "incident only, no review open");
  click("#copyBrief");
  await wait();
  assert.equal(copied, "brief");
  $("#withIncident").click();
  await wait();
  assert.ok($("#copyBrief").disabled, "nothing selected, nothing to copy");
  click("#pickFolder");
  await wait();
  click("[data-link=Claude]");
  await wait();
  assert.equal(copied, "claude <img>");
  assert.equal($("#page img"), null);
  console.log("Defense UI OK");
})()
  .catch((e) => {
    console.error(e, $("#toast").textContent);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
