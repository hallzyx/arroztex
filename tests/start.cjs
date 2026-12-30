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
let calls = 0;
w.scrollTo = () => {};
const project = (Key, Name) => ({
  Key,
  Review: { Name, Archive: true, Files: 1, Findings: [] },
});
w.go = {
  main: {
    App: {
      Language: async () => "es",
      English: async () => ({}),
      DisplayPacks: async () => ({}),
      Demo: async () => {
        throw Error("unexpected demo");
      },
      ImportFolder: async () => project(1, "local"),
      ImportGitHub: async (url) => {
        calls++;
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
  assert.equal($("#projects").children.length, 0);
  click("#folder");
  await wait();
  assert.equal($("h1").textContent, "local");
  click("#open");
  click("#github");
  assert.equal(calls, 0);
  $("#repoURL").value = "https://github.com/example/repo";
  $("#gitForm button").click();
  await wait();
  assert.equal(calls, 1);
  assert.equal($("#projects").children.length, 2);
  assert.equal($("h1").textContent, "example/repo");
  click("[data-key='1']");
  assert.equal($("h1").textContent, "local");
  console.log("Workspace OK");
})()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
