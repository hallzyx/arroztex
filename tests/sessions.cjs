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
let stopped = 0,
  continued = 0,
  released = 0;
const heard = [],
  linkedCode = [],
  exported = [],
  followed = [],
  permissions = [],
  edits = [];
const speech = {
  Engine: true,
  Source: "",
  Size: 527797280,
  ModelName: "Model",
  ModelLicense: "Apache 2.0",
  DownloadOwner: "host",
};
const step = (n) => ({
  ID: 7,
  Status: n === 1 ? "review" : "done",
  Answer: n === 1 ? "" : "<img src=x> answer",
  Used: n,
  Limit: 8,
  Model: "example",
  Refs: n === 1 ? [] : ["src/key.js:3"],
  Calls: [
    {
      Tool: "search",
      Input: '{"query":"key"}',
      Output: "<img src=x> line",
      Sent: n > 1,
    },
  ],
});
w.go = {
  main: {
    App: {
      LoadKey: async () => ({}),
      CanRememberKey: async () => false,
      SaveKey: async () => {},
      ForgetKey: async () => {},
      VoiceRequested: async () => false,
      Edits: async () => copy(edits),
      ApplyEdit: async () => (edits[0].Status = "applied"),
      UndoEdit: async () => (edits[0].Status = "undone"),
      RejectEdit: async () => (edits[0].Status = "rejected"),
      FollowUp: async (id, question) => (
        followed.push(question),
        { ...copy(step(2)), Used: 3, CanEdit: true, Tasks: ["<img> Rotar"] }
      ),
      Language: async () => "es",
      English: async () => ({}),
      DisplayPacks: async () => ({}),
      Workspaces: async () => copy(spaces),
      SaveWorkspace: async (_, Name) => (spaces.push({ ID: 1, Name }), 1),
      History: async () => [],
      ProjectSource: async () =>
        linkedCode.length ? { Kind: "folder", Name: "Atlas" } : {},
      RememberSource: async (review, workspace) => (
        linkedCode.push([review, workspace]),
        { Kind: "folder", Name: "Atlas" }
      ),
      ReloadSource: async () => ({
        Key: 2,
        Review: { Name: "Atlas", Demo: true, Files: 1, Findings: [] },
      }),
      ForgetSource: async () => (linkedCode.length = 0),
      ExportSession: async (...args) => (exported.push(args), true),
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
      Speech: async () => ({ ...speech }),
      Transcribe: async (audio, language) => {
        heard.push([Buffer.from(audio, "base64"), language]);
        return "texto dictado";
      },
      DownloadModel: async () => (speech.Source = "app"),
      Demo: async () => ({
        Key: 1,
        Review: { Name: "Atlas", Demo: true, Files: 1, Findings: [] },
      }),
      Stats: async () => ({}),
      PreviewAgent: async (review, goal, lang, canEdit) => "AGENT " + goal,
      StartAgent: async (...args) => (permissions.push(args[5]), copy(step(1))),
      ContinueAgent: async () => (continued++, copy(step(2))),
      StopAgent: async () => (stopped++, true),
    },
  },
};
for (const script of w.document.scripts) {
  const name = script.getAttribute("src");
  new vm.Script(fs.readFileSync(folder + name, "utf8"), {
    filename: name,
  }).runInContext(dom.getInternalVMContext());
}
const goSession = async () => {
  click("[data-nav=work]");
  await wait();
  click("#sessions [data-session]");
  await wait();
};
const submit = async (form) => {
  $(form).dispatchEvent(
    new w.Event("submit", { bubbles: true, cancelable: true }),
  );
  await wait();
};
(async () => {
  await wait();
  assert.ok($("#tour"), "first run shows the tour");
  click("#tourSkip");
  assert.equal($("#reviewNav").hidden, true, "no review, no review screens");
  click("[data-nav=work]");
  await wait();
  $("#newWork input").value = "Atlas";
  await submit("#newWork");
  await wait();
  $("#newSession input").value = "Secretos";
  await submit("#newSession");
  assert.ok($("#backProject").textContent.includes("Atlas"));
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
  // The agent needs the code of this project.
  assert.equal($("#previewAgent"), null);
  assert.ok($(".code").textContent.includes("Falta el código"));
  click("[data-investigate]");
  await wait();
  assert.equal($("#startAgent"), null);
  await w.eval(
    "api().Demo().then(p => { cur = { ...p, statuses: {}, mode: 0, base: 0 }; })",
  );
  await goSession();
  assert.equal($("#previewAgent"), null, "code of no project is not read");
  click("#useCode");
  await wait();
  assert.deepEqual(linkedCode.at(-1), [1, 1]);
  assert.ok($("#previewAgent"));
  click("#previewAgent");
  await wait();
  assert.ok($("#agentRead .info").textContent.startsWith("AGENT Buscar"));
  click("#startAgent");
  await wait();
  assert.ok($("#continueAgent"));
  assert.ok($("#agentRead .step[open] summary"));
  assert.equal($("#agentRead img"), null, "tool output stays text");
  click("#continueAgent");
  await wait();
  assert.ok($("#s4 .result .info").textContent.includes("answer"));
  assert.equal($("#agentRead img"), null);
  // The answer stays with the session, unverified.
  assert.equal(sessions[0].Results.length, 1);
  assert.equal(sessions[0].Results[0].Status, "pending");
  assert.equal($("#s4 img"), null);
  assert.ok($("#s4").textContent.includes("src/key.js:3"));
  const verdict = $("[data-verdict]");
  verdict.value = "confirmed";
  verdict.dispatchEvent(new w.Event("change"));
  await wait();
  assert.equal(sessions[0].Results[0].Status, "confirmed");
  click("#exportSession");
  await wait();
  assert.equal(exported[0][2], false, "file names are opt-in");
  assert.equal(permissions[0], false, "editing is off until allowed");
  // Follow up in the same investigation and take a suggested task.
  $("#followText").value = "¿Y ahora?";
  await submit("#followForm");
  await wait();
  assert.deepEqual(followed, ["¿Y ahora?"]);
  assert.equal($("#s3 img"), null);
  const tasks = sessions[0].Tasks.length;
  click("[data-suggest]");
  await wait();
  assert.equal(sessions[0].Tasks.length, tasks + 1);
  assert.equal(sessions[0].Tasks.at(-1).Source, "agent");
  // A proposed change is shown as text and waits for Apply.
  edits.push({
    ID: 1,
    Path: "src/key.js",
    Start: 3,
    End: 3,
    Old: "<img src=x> old",
    New: "const key = process.env.KEY;",
    Reason: "<img src=x>",
    Status: "proposed",
    Caution: "",
  });
  await goSession();
  assert.equal($("#s4 img"), null);
  assert.ok($(".edit .before").textContent.includes("- <img"));
  assert.equal(edits[0].Status, "proposed");
  click("[data-apply]");
  await wait();
  assert.equal(edits[0].Status, "applied");
  assert.ok($("#recheck"));
  click("[data-undo]");
  await wait();
  assert.equal(edits[0].Status, "undone");
  click("#endAgent");
  await wait();
  assert.equal(stopped, 1);
  assert.ok($("#previewAgent"));
  $("#canEdit").checked = true;
  $("#canEdit").dispatchEvent(new w.Event("change"));
  await wait();
  assert.equal(sessions[0].CanEdit, true);
  // One task from the board goes to review, never straight to done.
  $("#newTask input").value = "Revisar claves";
  await submit("#newTask");
  click(`[data-investigate="${sessions[0].Tasks.length - 1}"]`);
  await wait();
  assert.ok($("#agentRead .info").textContent.includes("Revisar claves"));
  click("#startAgent");
  await wait();
  assert.equal(sessions[0].Tasks.at(-1).Status, "doing");
  assert.equal(permissions.at(-1), true);
  click("#continueAgent");
  await wait();
  assert.equal(sessions[0].Tasks.at(-1).Status, "review");
  assert.equal(sessions[0].Results[0].Task, "Revisar claves");
  click("#endAgent");
  await wait();
  // Other helpers open from the session and lead back to it.
  click('[data-helper="workflow"]');
  await wait();
  assert.equal($("#backFrom").hidden, false);
  assert.equal($("[aria-current=page]").dataset.nav, "work");
  click("#backFrom");
  await wait();
  assert.ok($("#s3"));
  assert.equal($("#backFrom").hidden, true);
  // Autonomous mode warns once, then continues without further clicks.
  const choose = async (mode) => {
    const radio = $(`input[value="${mode}"]`);
    radio.checked = true;
    radio.dispatchEvent(new w.Event("change"));
    await wait();
  };
  await choose("auto");
  assert.equal(sessions[0].Mode, "auto");
  click("#previewAgent");
  await wait();
  assert.ok(
    $("#agentRead .notice").textContent.includes("sin que los revises"),
  );
  continued = 0;
  click("#startAgent");
  await wait();
  await wait();
  assert.equal(continued, 1);
  assert.ok($("#s4 .result .info").textContent.includes("answer"));
  await choose("manual");
  assert.equal($("#agentRead"), null);
  assert.equal($("#agentPlan"), null);
  assert.ok($("#newTask"), "the board stays");
  await choose("assist");
  assert.ok($("#previewAgent"));
  // Dictation: without a model the person is taken to Settings to opt in.
  w.navigator.mediaDevices = {
    getUserMedia: async () => ({
      getTracks: () => [{ stop: () => released++ }],
    }),
  };
  const node = { connect() {}, disconnect() {} };
  w.AudioContext = class {
    sampleRate = 48000;
    destination = {};
    createMediaStreamSource = () => node;
    createScriptProcessor = () => {
      const processor = { ...node };
      setTimeout(() =>
        processor.onaudioprocess?.({
          inputBuffer: {
            getChannelData: () => new Float32Array(4800).fill(0.5),
          },
        }),
      );
      return processor;
    };
    close() {}
  };
  click(".voice .mic");
  await wait();
  assert.ok($(".voiceOffer"), "offered where it is needed");
  assert.equal(speech.Source, "", "nothing downloads by itself");
  click("#getVoice");
  await wait();
  assert.equal(speech.Source, "app");
  await goSession();
  await wait();
  click(".voice .mic");
  await wait();
  await wait();
  click(".voice .mic");
  await wait();
  assert.equal(released, 1, "microphone released");
  assert.equal(heard[0][0].toString("ascii", 0, 4), "RIFF");
  assert.equal(heard[0][0].readUInt32LE(24), 16000);
  assert.equal(heard[0][0].length, 44 + 2 * 1600);
  assert.ok($("#sGoal").value.endsWith("texto dictado"));
  // Leaving the screen releases the microphone.
  click(".voice .mic");
  await wait();
  click("[data-nav=help]");
  await new Promise((resolve) => setTimeout(resolve, 700));
  assert.equal(released, 2);
  assert.equal(heard.length, 1);
  // A project brings its code back with one click.
  await w.eval("cur = undefined");
  await goSession();
  click("#reload");
  await wait();
  await wait();
  assert.ok($(".code").textContent.includes("Cambiar"));
  await goSession();
  assert.equal($("#reviewNav").hidden, false);
  // The tour runs once and can be reopened from Help.
  assert.equal($("#tour"), null, "dismissed earlier");
  click("[data-nav=help]");
  click("#showTour");
  assert.ok($("#tour"));
  click("#tourNext");
  assert.ok($("#tourBack"));
  click("#tourSkip");
  assert.equal($("#tour"), null);
  // Home walks the same path.
  click("[data-nav=start]");
  await wait();
  assert.equal($(".steps").children.length, 3);
  console.log("Sessions UI OK");
})()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(() => dom.window.close());
