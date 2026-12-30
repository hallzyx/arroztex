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
  wait = () => new Promise((r) => setTimeout(r, 10));
w.scrollTo = () => {};
let closed = 0;
const nodes = Array.from({ length: 30 }, (_, i) => ({
  ID: i + 1,
  Name: i ? "Leaf " + i : "<img src=x>",
  Group: "",
  Version: "1",
  Type: "library",
  Origin: "list",
  Cluster: 1,
  Outgoing: i ? null : [2, 3, 4, 5, 6],
  Incoming: i ? [1] : null,
  Isolated: i > 5,
  Cycle: 0,
}));
w.go = {
  main: {
    App: {
      Language: async () => "es",
      English: async () => ({}),
      Demo: async () => ({
        Key: 1,
        Review: { Demo: true, Name: "Atlas", Files: 1, Findings: [] },
      }),
      ImportInventory: async (slot, demo) =>
        demo
          ? {
              Key: slot + 2,
              Demo: true,
              Spec: "1.6",
              Nodes: nodes,
              Stats: {
                Edges: 5,
                Clusters: 25,
                Isolated: 24,
                Cycles: 0,
                SelfLinks: 0,
                Unresolved: 1,
              },
            }
          : { Key: 0 },
      CloseInventory: async (k) => (closed = k),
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
  click("[data-nav=inventory]");
  assert.ok($("#save").disabled);
  click('[data-demo-inv="0"]');
  await wait();
  assert.equal($("#invArea img"), null);
  const stats = $("#invStats").textContent;
  assert.ok(stats.includes("Aislados"));
  assert.equal(w.document.querySelectorAll("#invRows tbody tr").length, 25);
  click("#invNext");
  assert.equal(w.document.querySelectorAll("#invRows tbody tr").length, 5);
  click("#invPrev");
  click('[data-node="1"]');
  assert.equal($("#invStats").textContent, stats);
  assert.equal($("#invArea img"), null);
  assert.equal(w.document.activeElement, $("#invFocus"));
  click('[data-side="right"]');
  click('[data-neighbor="6"]');
  assert.equal($("#invFocus").value, "6");
  $("#lang").value = "en";
  $("#lang").onchange();
  assert.ok($("#invMain").textContent.includes("Unresolved edges"));
  click('[data-neighbor="1"]');
  click("[data-inv-mode=table]");
  $("#invSearch").value = "leaf 13";
  $("#invSearch").oninput();
  assert.equal(w.document.querySelectorAll("#invRows tbody tr").length, 1);
  click('[data-pick="0"]');
  await wait();
  assert.equal($("#invSearch").value, "leaf 13");
  click('[data-demo-inv="1"]');
  await wait();
  click('[data-drop="0"]');
  await wait();
  assert.equal(closed, 2);
  assert.ok($("#invStats"));
  console.log("Inventory UI OK");
})()
  .catch((e) => {
    console.error(e, $("#toast").textContent);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
