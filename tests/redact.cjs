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
let approvals = 0,
  saved;
let rejected = [],
  ticket = 0;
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
        const r = {
          Demo: true,
          Name: "A",
          CopyPair: "test",
          Findings: [],
          Files: 1,
        };
        return {
          Saved: approvals > 1,
          Before: { Key: 2, Review: r },
          After: { Key: 3, Review: { ...r, Name: "B", Redactions: 2 } },
          Changes: {
            New: 0,
            Absent: 1,
            Unknown: 0,
            Persistent: 0,
            Partial: true,
          },
        };
      },
      ProjectSource: async () => ({}),
      RememberSource: async () => ({}),
      Sessions: async () => [],
      Workspaces: async () => [{ ID: 7, Name: "Practice" }],
      History: async () => [],
      SaveReview: async (...args) => (saved = args),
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
  click("#demo");
  await wait();
  (click("[data-nav=tools]"), click("#page [data-go=redact]"));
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
  (click("[data-nav=tools]"), click("#page [data-go=redact]"));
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
  click("#demoCopy");
  await wait();
  click("#approveFields");
  click("#saveTextCopy");
  await wait();
  assert.ok($("#page").textContent.includes("Partial coverage"));
  assert.equal(saved, undefined);
  $("#copyNote").value = "<img src=x>";
  $("#copyNote").oninput();
  click("[data-nav=home]");
  await wait();
  assert.equal($("#copyNote").value, "<img src=x>");
  assert.equal($("#page img"), null);
  click("[data-nav=work]");
  await wait();
  click("#saveReview");
  await wait();
  assert.deepEqual(saved.slice(0, 3), [7, 3, 2]);
  assert.equal(saved[3].CopyNote, "<img src=x>");
  console.log("Redaction UI OK");
})()
  .catch((e) => {
    console.error(e, $("#toast").textContent);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
