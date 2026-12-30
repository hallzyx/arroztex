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
let approvals = 0;
let rejected = [],
  ticket = 0;
w.go = {
  main: {
    App: {
      Language: async () => "es",
      English: async () => ({}),
      Demo: async () => ({
        Key: 1,
        Review: { Demo: true, Name: "Atlas", Files: 1, Findings: [] },
      }),
      PreviewCopy: async (demo) => ({
        Ticket: ++ticket,
        Demo: demo,
        Edits: demo
          ? [
              {
                Line: 1,
                Field: "password",
                Reason: "secret",
                Value: "PRIVATE",
              },
              { Line: 2, Field: "<img src=x>", Reason: "session" },
            ]
          : [],
      }),
      ApproveCopy: async (id) => {
        approvals++;
        return { Saved: approvals > 1 };
      },
      RejectCopy: async (id) => rejected.push(id),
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
  click("[data-nav=redact]");
  click("#demoCopy");
  await wait();
  assert.equal(w.document.querySelectorAll(".copyDiff tbody tr").length, 2);
  assert.equal($("#page img"), null);
  assert.ok(!$("#page").textContent.includes("PRIVATE"));
  assert.ok($("#page").textContent.includes("Datos de sesión"));
  $("#lang").value = "en";
  $("#lang").onchange();
  await wait();
  assert.ok($("#page").textContent.includes("Session data"));
  click("#rejectCopy");
  assert.deepEqual(rejected, [1]);
  click("#openCopy");
  await wait();
  assert.equal($("#copyActions"), null);
  click("#rejectCopy");
  click("#demoCopy");
  await wait();
  click("[data-nav=home]");
  assert.deepEqual(rejected, [1, 2, 3]);
  click("[data-nav=redact]");
  click("#demoCopy");
  await wait();
  assert.equal($("#saveTextCopy").disabled, true);
  click("#approveFields");
  click("#saveTextCopy");
  click("#saveTextCopy");
  await wait();
  assert.equal(approvals, 1);
  assert.ok($("#demoCopy"));
  assert.ok($("#toast").textContent.includes("canceled"));
  console.log("Redaction UI OK");
})()
  .catch((e) => {
    console.error(e, $("#toast").textContent);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
