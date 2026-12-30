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
let sends = 0,
  generation = 1,
  tickets = 0,
  saved,
  active,
  late,
  status = ["ready", "ready", "ready"];
w.scrollTo = () => {};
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
      Demo: async () => ({
        Key: 1,
        Review: { Demo: true, Name: "Atlas", Files: 1, Findings: [] },
      }),
      ProjectSource: async () => ({}),
      RememberSource: async () => ({}),
      Sessions: async () => [],
      Workspaces: async () => [{ Name: "Demo", ID: 2, Reviews: 0 }],
      History: async () => [],
      SaveReview: async (w, k, b, m) => {
        saved = JSON.stringify(m);
      },
      ReadPlan: async (inpt, restart) => {
        if (restart) {
          generation++;
          status.fill("ready");
        }
        return {
          Generation: generation,
          Steps: ["Triage", "Remediation", "Verification"].map((Title) => ({
            Title,
            Goal: "Example",
            Items: ["Local item"],
          })),
          Status: [...status],
          Coverage: "Partial",
          Limit: 3,
          Used: status.filter((s) => s !== "ready").length,
        };
      },
      PreviewStage: async (Input, g, p) => ({
        Input,
        Generation: g,
        Model: p.Model,
        Destination: "https://example.invalid",
        Text: "aggregate only",
        Ticket: ++tickets,
      }),
      SendStage: async (v, p) => {
        sends++;
        active = v.Ticket;
        status[v.Input.Stage] = "running";
        if (sends === 1) {
          status[0] = "received";
          return "<img src=x> private suggestion";
        }
        return await new Promise((r) => (late = r));
      },
      CancelStage: async (k, id) => {
        if (id === active) {
          status[1] = "canceled";
          late?.("late result");
        }
        return true;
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
  click("#demo");
  await wait();
  click("[data-nav=home]");
  click("#guide");
  await wait();
  assert.equal($("h1").textContent, "Guía de corrección");
  assert.equal(w.document.querySelectorAll("[data-step]").length, 3);
  assert.equal(sends, 0);
  const lane = (i) =>
    $('[data-step="' + i + '"]').closest("[data-lane]").dataset.lane;
  assert.equal(lane(0), "1");
  assert.equal(lane(1), "0");
  click("#checkedStage");
  assert.equal(lane(0), "2");
  click("#checkedStage");
  $("#evidence").value = "local observation";
  $("#evidence").dispatchEvent(new w.Event("input"));
  assert.equal($("#previewStage"), null, "no second assistant");
  click("#checkedStage");
  click("#nextStage");
  await wait();
  assert.equal($("#checkedStage").checked, false);
  assert.equal(lane(1), "1");
  click("#checkedStage");
  assert.equal(lane(1), "2");
  $("#lang").value = "en";
  $("#lang").onchange();
  await wait();
  assert.equal($("h1").textContent, "Fix guide");
  click("[data-step='0']");
  await wait();
  assert.equal($("#checkedStage").checked, true);
  click("#askAgent");
  await wait();
  assert.ok($("#steps"));
  click("[data-nav=home]");
  click("#guide");
  await wait();
  click("#planSave");
  await wait();
  click("#saveReview");
  await wait();
  assert.ok(saved.includes("local observation"));
  assert.equal(sends, 0);
  console.log("Workflow OK • offline checklist, lanes, agent link, evidence");
})()
  .catch((e) => {
    console.error(e, $("#toast").textContent);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
