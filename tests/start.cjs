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
let calls = 0,
  report;
const history = [];
w.scrollTo = () => {};
const project = (Key, Name) => ({
  Key,
  Review: { Name, Archive: true, Files: 1, Findings: [] },
});
w.go = {
  main: {
    App: {
      LoadKey: async () => ({}),
      CanRememberKey: async () => false,
      SaveKey: async () => {},
      ForgetKey: async () => {},
      VoiceRequested: async () => false,
      Edits: async () => [],
      Language: async () => "es",
      English: async () => ({}),
      DisplayPacks: async () => ({}),
      Activity: async () => history,
      CancelImport: async () => true,
      Demo: async () => {
        throw Error("unexpected demo");
      },
      ImportFolder: async () => project(1, "local"),
      ImportGitHub: async (url) => {
        calls++;
        const steps = [...w.document.querySelectorAll(".loading li")];
        report = { steps: steps.length, cancel: !!$("#cancelImport") };
        if (url !== "https://github.com/example/repo") throw Error("URL");
        return project(2, "example/repo");
      },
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
  assert.ok($("#folder") && $("#demo"));
  assert.equal($("#activeName").textContent, "");
  click("#folder");
  await wait();
  assert.equal($("h1").textContent, "local");
  click("[data-nav=start]");
  click("#github");
  assert.equal(calls, 0);
  $("#repoURL").value = "https://github.com/example/repo";
  $("#gitForm button").click();
  await wait();
  assert.equal(calls, 1);
  assert.deepEqual(report, { steps: 4, cancel: true });
  assert.equal($("#activeName").textContent, "example/repo");
  assert.equal($("h1").textContent, "example/repo");
  history.push({
    ID: 1,
    Kind: "github",
    Status: "done",
    Review: 2,
    Count: 0,
    Skipped: 0,
    Millis: 1200,
    Started: "2026-01-01T10:00:00Z",
  });
  click("[data-nav=activity]");
  await wait();
  assert.equal(w.document.querySelectorAll(".reviews .project").length, 2);
  click("[data-run='1']");
  await wait();
  assert.ok($(".runDetail").textContent.includes("reglas locales"));
  click("[data-key='1']");
  assert.equal($("h1").textContent, "local");
  console.log("Workspace OK");
})()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
