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
let ticket = 0,
  discarded = [];
const example = {
  Pack: {
    ID: "pack.study",
    Revision: 1,
    Name: "Study",
    Author: "<img src=x>",
    Mappings: { S01: { Label: "a", Category: "b" } },
    Labels: { a: { ES: "Prueba", EN: "Example" } },
    Categories: { b: { ES: "Categoría", EN: "Category" } },
  },
  Digest: "f".repeat(64),
};
let changes = [],
  state = {};
const app = {
  DisplayPacks: async () => state,
  ChangePack: async (action, token, ticket, digest) => {
    changes.push([action, token, ticket, digest]);
    state =
      action === "remove"
        ? {}
        : { Token: "current", Current: example, Enabled: action !== "disable" };
    return state;
  },
  LoadKey: async () => ({}),
  VoiceRequested: async () => false,
  CanRememberKey: async () => false,
  ForgetKey: async () => {},
  Edits: async () => [],
  Language: async () => "es",
  English: async () => ({}),
  Demo: async () => ({
    Key: 1,
    Review: {
      Name: "Atlas",
      Demo: true,
      Files: 1,
      Findings: [
        {
          ID: "S01",
          Area: "Privacidad",
          File: "A",
          Level: "Alta",
          Title: "Original",
          Line: 1,
        },
      ],
    },
  }),
  PreviewPack: async (demo) =>
    demo ? { ...example, Ticket: ++ticket, Demo: true } : { Ticket: 0 },
  DiscardPack: async (id) => discarded.push(id),
};
w.go = { main: { App: app } };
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
  click("[data-nav=packs]");
  click("#packOpen");
  await wait();
  assert.ok($("#packPreview").hidden);
  click("#packDemo");
  await wait();
  assert.equal($("#packArea img"), null);
  assert.ok($("#packPreview").textContent.includes("Autor sin verificar"));
  assert.ok($("#packPreview").textContent.includes("Category"));
  $("#lang").value = "en";
  $("#lang").onchange();
  assert.ok($("#packPreview").textContent.includes("Unverified author"));
  assert.equal($(".packDigest").textContent, example.Digest);
  click("#discardPack");
  assert.deepEqual(discarded, [1]);
  click("#packDemo");
  await wait();
  click("[data-nav=home]");
  assert.deepEqual(discarded, [1, 2]);
  click("[data-nav=packs]");
  click("#packDemo");
  await wait();
  assert.equal(changes.length, 0);
  click("#activatePack");
  await wait();
  assert.deepEqual(changes[0], ["activate", "", 3, example.Digest]);
  click("[data-nav=home]");
  assert.ok($(".packCaption").textContent.includes("Example"));
  assert.ok($(".row").textContent.includes("Original"));
  click("[data-nav=packs]");
  click("#togglePack");
  await wait();
  click("[data-nav=home]");
  assert.equal($(".packCaption"), null);
  click("[data-nav=packs]");
  click("#removePack");
  assert.equal(changes.length, 2);
  click("#confirmDelete");
  await wait();
  assert.equal(changes[2][0], "remove");
  console.log("Pack UI OK");
})()
  .catch((e) => {
    console.error(e, $("#toast").textContent);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
