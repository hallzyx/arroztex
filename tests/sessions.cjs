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
w.scrollTo = () => {};
const copy = (v) => JSON.parse(JSON.stringify(v));
const spaces = [],
  sessions = [],
  sent = [];
w.go = {
  main: {
    App: {
      Language: async () => "es",
      English: async () => ({}),
      DisplayPacks: async () => ({}),
      Workspaces: async () => copy(spaces),
      SaveWorkspace: async (_, Name) => (spaces.push({ ID: 1, Name }), 1),
      Sessions: async () => copy(sessions),
      SaveSession: async (s) => {
        const saved = copy({ Goal: "", Scope: "", ...s, ID: s.ID || 1 });
        sessions[0] = saved;
        return saved;
      },
      PreviewTasks: async (s) => "PREVIEW " + s.Goal,
      ProposeTasks: async (s, review, provider, preview) => {
        sent.push(preview);
        return ["<img src=x> Revisar claves", "Verificar permisos"];
      },
      CancelTasks: async () => true,
    },
  },
};
for (const script of w.document.scripts) {
  const name = script.getAttribute("src");
  new vm.Script(fs.readFileSync(folder + name, "utf8"), {
    filename: name,
  }).runInContext(dom.getInternalVMContext());
}
const submit = async (form) => {
  $(form).dispatchEvent(
    new w.Event("submit", { bubbles: true, cancelable: true }),
  );
  await wait();
};
(async () => {
  await wait();
  click("[data-nav=plan]");
  await wait();
  $("#planProject input").value = "Atlas";
  await submit("#planProject");
  $("#newTitle").value = "Secretos";
  await submit("#newSession");
  $("#sGoal").value = "Buscar secretos";
  click("#previewPlan");
  await wait();
  assert.equal(sent.length, 0);
  assert.ok($("#agentPlan .info").textContent.includes("PREVIEW Buscar"));
  // Editing the goal discards the preview.
  $("#sGoal").dispatchEvent(new w.Event("input", { bubbles: true }));
  assert.equal($("#sendPlan"), null);
  click("#previewPlan");
  await wait();
  // Without a key, sending opens settings and nothing leaves the app.
  click("#sendPlan");
  await wait();
  assert.equal(sent.length, 0);
  assert.ok($("#key"));
  $("#key").value = "synthetic";
  click("#apply");
  await wait();
  click("#previewPlan");
  await wait();
  click("#sendPlan");
  await wait();
  assert.equal(sent.length, 1);
  assert.equal(sessions[0].Tasks.length, 0, "a proposal is not a plan");
  assert.equal($("#sGoal").value, "Buscar secretos", "typed goal is kept");
  assert.equal($("#agentPlan img"), null, "model text stays text");
  $('[data-pick="1"]').checked = false;
  click("#acceptTasks");
  await wait();
  assert.equal(sessions[0].Tasks.length, 1);
  assert.equal(sessions[0].Tasks[0].Source, "agent");
  const move = $('[data-move="0"]');
  move.value = "done";
  move.dispatchEvent(new w.Event("change"));
  await wait();
  assert.equal(sessions[0].Tasks[0].Status, "done");
  assert.ok($('[data-lane="done"] .task'));
  $("#newTask input").value = "Propia";
  await submit("#newTask");
  assert.equal(sessions[0].Tasks[1].Source, "user");
  click('[data-remove="0"]');
  await wait();
  assert.equal(sessions[0].Tasks.length, 1);
  console.log("Sessions UI OK");
})()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
