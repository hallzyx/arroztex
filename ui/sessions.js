"use strict";
/* Sessions and their plan. A session belongs to a saved project. The agent only
   proposes tasks; the person decides which ones enter the plan. */
let planSpace = 0,
  planSession = 0,
  planEpoch = 0,
  planPreview = null,
  planProposal = null,
  agentState = null,
  agentPreview = null,
  agentBusy = 0,
  autoRun = 0,
  planSending = 0,
  agentTask = "",
  fromSession = false,
  canRemember = false,
  currentSession = null,
  canWrite = true,
  openChanges = 0,
  lastCheck = null,
  returnToPlan = false;

const lanes = () => [
  ["todo", t("Pendiente", "To do")],
  ["doing", t("En curso", "In progress")],
  ["review", t("Por revisar", "To review")],
  ["done", t("Hecha", "Done")],
];

function leavePlan() {
  planEpoch++;
  planPreview = null;
  agentPreview = null;
  autoRun = 0;
}

/* Sessions of one project, shown on the project page. */
async function showSessions(w) {
  const host = $("#sessions");
  const list = (await api().Sessions(w.ID)) || [];
  if (!host.isConnected) return;
  host.innerHTML = `<h3>${t("Sesiones", "Sessions")} · ${list.length}</h3><p class="small">${t("Cada sesión investiga un objetivo dentro de este proyecto.", "Each session investigates one goal inside this project.")}</p>
 ${list.map((s) => `<button class="workspace" data-session="${s.ID}"><span>${esc(s.Title)}</span><small>${s.Tasks.filter((v) => v.Status === "done").length}/${s.Tasks.length}</small></button>`).join("")}
 <form class="work-form" id="newSession"><input required maxlength="80" autocomplete="off" aria-label="${t("Nueva sesión", "New session")}" placeholder="${t("Título de la nueva sesión", "New session title")}"><button class="primary">${t("Crear sesión", "Create session")}</button></form>`;
  const open = (id) => {
    planSpace = w.ID;
    planSession = id;
    render("plan");
  };
  host
    .querySelectorAll("[data-session]")
    .forEach((b) => (b.onclick = () => open(+b.dataset.session)));
  host.querySelector("#newSession").onsubmit = (e) => {
    e.preventDefault();
    run(async () => {
      const saved = await api().SaveSession({
        Workspace: w.ID,
        Title: host.querySelector("#newSession input").value,
        Tasks: [],
      });
      open(saved.ID);
    })();
  };
}

function backToProject() {
  workspaceID = planSpace;
  planSession = 0;
  render("work");
}

async function planView() {
  const epoch = ++planEpoch;
  const spaces = (await api().Workspaces()) || [];
  if (view !== "plan" || epoch !== planEpoch) return;
  const space = spaces.find((w) => w.ID === planSpace);
  const sessions = space ? (await api().Sessions(planSpace)) || [] : [];
  if (view !== "plan" || epoch !== planEpoch) return;
  const session = sessions.find((s) => s.ID === planSession);
  if (!session) return backToProject();
  if (autoRun !== planSession) autoRun = 0;
  // Redraws during agent work must not erase text that is still unsaved.
  const form = $("#sessionForm");
  const typed =
    form?.dataset.dirty && +form.dataset.id === planSession
      ? ["#sTitle", "#sGoal", "#sScope"].map((id) => $(id).value)
      : null;
  const manual = session.Mode === "manual";
  currentSession = session;
  const source = await api().ProjectSource(planSpace);
  const changes = linked() ? (await api().Edits(cur.Key)) || [] : [];
  canRemember = await api().CanRememberKey();
  canWrite = !["github", "demo"].includes(source?.Kind);
  openChanges = changes.filter((c) => c.Status === "proposed").length;
  if (view !== "plan" || epoch !== planEpoch) return;
  const results = session.Results || [];
  const waiting =
    results.filter((r) => r.Status === "pending").length +
    changes.filter((c) => c.Status === "proposed").length;
  const trail = [
    ["s1", t("Objetivo", "Goal"), session.Goal ? "✓" : ""],
    ["s2", t("Plan", "Plan"), session.Tasks.length || ""],
    ["s3", t("Investigar", "Investigate"), results.length ? "✓" : ""],
    ["s4", t("Revisar", "Review"), waiting || ""],
  ];

  page.innerHTML = `<button class="link" id="backProject">← ${esc(space.Name)}</button>
 <div class="heading"><div><h1>${esc(session.Title)}</h1><p>${t("Sesión del proyecto", "Session in project")} ${esc(space.Name)}. ${t("Avanza del paso 1 al 4.", "Go from step 1 to 4.")}</p></div></div>
 ${codeStrip(source)}
 <div class="trail" role="group" aria-label="${t("Pasos de la sesión", "Session steps")}">${trail.map(([id, name, mark], i) => `<button data-jump="${id}">${i + 1}. ${name}${mark ? ` <b>${mark}</b>` : ""}</button>`).join("")}</div>
 <section class="panel" id="s1"><h2>${t("1. Objetivo y alcance", "1. Goal and scope")}</h2>${sessionForm(session)}</section>
 <section id="s2"><h2 class="gap">${t("2. Plan de tareas", "2. Task plan")}</h2>${manual ? "" : `<div class="panel" id="agentPlan">${agentPanel()}</div>`}${board(session)}</section>
 <section class="panel gap" id="s3"><h2>${t("3. Investiga", "3. Investigate")}</h2>${manual ? `<p>${t("Modo manual: el agente está apagado. Revisa los hallazgos y mueve tus tareas.", "Manual mode: the agent is off. Review the findings and move your tasks.")}</p>` : `<div id="agentRead">${readPanel()}</div>`}${helpers()}</section>
 <section class="panel gap" id="s4"><h2>${t("4. Revisa y decide", "4. Review and decide")}</h2>${editsPanel(changes, session)}<h3>${t("Respuestas del agente", "Agent answers")}</h3>${resultsPanel(results)}</section>`;
  $("#crumb").textContent =
    `ArrozTex   /   ${space.Name}   /   ${session.Title}`;
  $("#backProject").onclick = backToProject;
  if (typed) {
    ["#sTitle", "#sGoal", "#sScope"].forEach(
      (id, i) => ($(id).value = typed[i]),
    );
    $("#sessionForm").dataset.dirty = "1";
  }
  bindSession(session);
  bindCode(session, source);
  bindResults(session);
  bindEdits(changes);
  all("#sGoal, #sScope").forEach(attachMic);
}

const linked = () => cur && cur.project === planSpace;

function codeStrip(source) {
  const again =
    source.Kind === "github"
      ? t("Volver a descargar", "Download again")
      : t("Volver a cargar", "Load again");
  let text,
    buttons = "";
  if (linked()) {
    text = `${t("Código", "Code")}: <b>${esc(display(cur))}</b>`;
    buttons = `<button id="otherCode">${t("Cambiar", "Change")}</button>`;
  } else {
    if (cur) {
      text = `${t("Está abierto", "Open now")}: <b>${esc(display(cur))}</b>. ${t("No pertenece a este proyecto.", "It does not belong to this project.")}`;
      buttons = `<button id="useCode">${t("Usar en este proyecto", "Use in this project")}</button>`;
    } else if (source.Kind) {
      text = `${t("Este proyecto revisa", "This project reviews")} <b>${esc(source.Name)}</b>.`;
    } else
      text = t(
        "Falta el código que vas a revisar.",
        "The code to review is missing.",
      );
    if (source.Kind)
      buttons += `<button class="primary" id="reload">${again} ${esc(source.Name)}</button>`;
    buttons += `<button id="otherCode">${t("Cargar código", "Load code")}</button>`;
  }
  const memory = source.Kind
    ? `<small>${t("El proyecto recuerda de dónde se cargó, solo en este equipo.", "The project remembers where it was loaded from, on this device only.")} <button class="link" id="forget">${t("Olvidar", "Forget")}</button></small>`
    : "";
  return `<div class="next code"><span>${text}${memory}</span><span class="tools">${buttons}</span></div>`;
}

function helpers() {
  if (!linked()) return "";
  return `<div class="border"><h3>${t("Otras ayudas con este código", "Other help with this code")}</h3><div class="tools"><button data-helper="workflow">${t("Guía sin IA", "Guide without AI")}</button><button data-helper="list">${t("Ver hallazgos", "See findings")}</button></div></div>`;
}

function resultsPanel(results) {
  if (!results.length)
    return `<p class="muted">${t("Aquí quedan las respuestas del agente, con los archivos consultados. Tú decides qué queda confirmado.", "Agent answers are kept here with the files consulted. You decide what is confirmed.")}</p>`;
  const states = [
    ["pending", t("Sin verificar", "Unverified")],
    ["confirmed", t("Confirmado por mí", "Confirmed by me")],
    ["discarded", t("Descartado", "Discarded")],
  ];
  return `<p class="small">${t("Comprueba cada respuesta en los archivos antes de confirmarla. Se guardan las 5 más recientes, en tu equipo y sin cifrar.", "Check each answer in the files before confirming it. The 5 most recent are kept on your device without encryption.")}</p>
 ${results
   .map(
     (r, i) =>
       `<article class="result ${r.Status}"><h3>${esc(r.Task)}</h3><small>${esc(r.When)}</small><div class="info">${esc(r.Answer)}</div>
 ${r.Refs?.length ? `<p class="small">${t("Archivos y líneas", "Files and lines")}: <span class="mono">${r.Refs.map(esc).join(" · ")}</span></p>` : ""}${findingChips(r.Refs)}
 <div class="line"><select data-verdict="${i}" aria-label="${t("Veredicto", "Verdict")}">${opts(states, r.Status)}</select><button class="link" data-drop-result="${i}">${t("Quitar", "Remove")}</button></div></article>`,
   )
   .join("")}
 <div class="tools"><button class="primary" id="exportSession">${t("Exportar informe de la sesión", "Export session report")}</button><label class="har-option"><input type="checkbox" id="withNames"> ${t("Incluir nombres de archivo", "Include file names")}</label></div>`;
}

/* Signals of the open code that an answer points at. */
function findingChips(refs) {
  if (!linked() || !refs?.length) return "";
  const chips = cur.Review.Findings.map((f, i) => [f, i])
    .filter(([f]) =>
      refs.some((r) => r === f.File || r.startsWith(f.File + ":")),
    )
    .slice(0, 8)
    .map(
      ([f, i]) =>
        `<button data-finding="${i}">${esc(copyFor(f).Title)} · ${esc(f.File)}</button>`,
    );
  return chips.length
    ? `<div class="chips"><span class="small">${t("Hallazgos relacionados", "Related findings")}</span>${chips.join("")}</div>`
    : "";
}

const diff = (text, sign) =>
  text === ""
    ? ""
    : text
        .split("\n")
        .map((line) => esc(sign + " " + line))
        .join("\n");

/* Proposed changes. Nothing is written until the person presses Apply. */
function editsPanel(changes, session) {
  const head = `<h3>${t("Cambios en tus archivos", "Changes to your files")}</h3>`;
  const check = lastCheck?.session === session.ID ? lastCheck : null;
  const summary = check
    ? `<p class="notice">${t("Comprobado. Señales antes", "Checked. Signals before")}: ${check.before}. ${t("Ahora", "Now")}: ${check.after}. <button class="link" id="seeCompare">${t("Ver comparación", "See comparison")}</button></p>`
    : "";
  if (!changes.length)
    return `${head}${summary}<p class="muted">${t("Si permites cambios en el paso 3, aquí verás el antes y el después de cada uno antes de aplicarlo.", "If you allow changes in step 3, each one appears here with before and after lines, before it is applied.")}</p>`;
  const state = {
    proposed: t("Propuesto", "Proposed"),
    applied: t("Aplicado", "Applied"),
    rejected: t("Rechazado", "Rejected"),
    undone: t("Deshecho", "Undone"),
  };
  return `${head}${summary}${changes
    .map(
      (
        c,
      ) => `<article class="edit ${c.Status}"><div class="line"><b class="mono">${esc(c.Path)} · ${t("líneas", "lines")} ${c.Start}–${c.End}</b><span class="pill">${state[c.Status]}</span></div>
 <p>${esc(c.Reason)}</p>${c.Caution ? `<p class="caution">${t("Atención: este archivo puede ejecutar cosas al instalar, compilar o desplegar. Léelo con cuidado.", "Careful: this file can run things on install, build or deploy. Read it closely.")}</p>` : ""}
 <pre class="before">${diff(c.Old, "-")}</pre><pre class="after">${diff(c.New, "+") || t("(se elimina)", "(removed)")}</pre>
 <div class="tools">${c.Status === "proposed" || c.Status === "undone" ? `<button class="primary" data-apply="${c.ID}">${t("Aplicar cambio", "Apply change")}</button><button data-reject="${c.ID}">${t("Rechazar", "Reject")}</button>` : ""}${c.Status === "applied" ? `<button data-undo="${c.ID}">${t("Deshacer", "Undo")}</button>` : ""}</div></article>`,
    )
    .join("")}
 ${changes.some((c) => c.Status === "applied") ? `<button class="primary" id="recheck">${t("Volver a cargar y comprobar", "Load again and check")}</button>` : ""}
 <p class="small">${t("Antes de escribir se guarda una copia del original en los datos de ArrozTex.", "A copy of the original is kept in ArrozTex's data before writing.")}</p>`;
}

function bindEdits() {
  const act = (attr, call) =>
    all(`[data-${attr}]`).forEach(
      (b) =>
        (b.onclick = run(async () => {
          b.disabled = true;
          try {
            await call(+b.dataset[attr]);
          } finally {
            if (view === "plan") await planView();
          }
        })),
    );
  act("apply", (id) => api().ApplyEdit(id));
  act("reject", (id) => api().RejectEdit(id));
  act("undo", (id) => api().UndoEdit(id));
  all("[data-finding]").forEach(
    (b) =>
      (b.onclick = () => {
        fromSession = true;
        goList(+b.dataset.finding);
      }),
  );
  const see = $("#seeCompare");
  if (see) see.onclick = () => render("fix");
  const again = $("#recheck");
  if (again)
    again.onclick = run(async () => {
      again.disabled = true;
      const space = planSpace,
        id = planSession,
        before = cur.Key,
        count = cur.Review.Findings.length;
      const p = await api().ReloadSource(space, lang);
      if (!p?.Key) return;
      add(p, before, false);
      await linkCode(p, space);
      sidebar();
      lastCheck = {
        session: id,
        before: count,
        after: p.Review.Findings.length,
      };
      if (view === "plan") await planView();
    });
}

function bindCode(session, source) {
  const on = (id, fn) => {
    const el = $(id);
    if (el) el.onclick = run(fn);
  };
  all("[data-jump]").forEach(
    (b) => (b.onclick = () => $("#" + b.dataset.jump).scrollIntoView?.(true)),
  );
  on("#otherCode", async () => {
    workspaceID = planSpace;
    render("start");
  });
  on("#useCode", async () => {
    await linkCode(cur, planSpace);
    await planView();
  });
  on("#forget", async () => {
    await api().ForgetSource(planSpace);
    await planView();
  });
  on("#reload", async () => {
    const space = planSpace,
      id = session.ID;
    $("#reload").disabled = true;
    toast(t("Cargando el código…", "Loading the code…"));
    try {
      const p = await api().ReloadSource(space, lang);
      if (!p?.Key) return;
      add(p, 0, false);
      await linkCode(p, space);
    } finally {
      if (view === "plan" && planSession === id) await planView();
    }
  });
  all("[data-helper]").forEach(
    (b) =>
      (b.onclick = () => {
        fromSession = true;
        render(b.dataset.helper);
      }),
  );
}

function bindResults(session) {
  const save = async (results) => {
    await api().SaveSession({ ...session, Results: results });
    if (view === "plan") await planView();
  };
  all("[data-verdict]").forEach(
    (el) =>
      (el.onchange = run(() =>
        save(
          session.Results.map((r, i) =>
            i === +el.dataset.verdict ? { ...r, Status: el.value } : r,
          ),
        ),
      )),
  );
  all("[data-drop-result]").forEach(
    (el) =>
      (el.onclick = run(() =>
        save(session.Results.filter((_, i) => i !== +el.dataset.dropResult)),
      )),
  );
  const button = $("#exportSession");
  if (button)
    button.onclick = run(async () => {
      if (
        await api().ExportSession(
          session.Workspace,
          session.ID,
          $("#withNames").checked,
          lang,
        )
      )
        toast(t("Informe guardado.", "Report saved."));
    });
}

/* Each answer is stored when it arrives, always as unverified. */
async function keepResult(space, id, view, task) {
  const stored = ((await api().Sessions(space)) || []).find((s) => s.ID === id);
  if (!stored) return;
  const result = {
    Task: task || stored.Goal.split("\n")[0].slice(0, 160) || stored.Title,
    Answer: view.Answer,
    Status: "pending",
    When: new Date().toLocaleString("sv-SE").slice(0, 16),
    Refs: view.Refs || [],
  };
  await api().SaveSession({
    ...stored,
    Results: [result, ...(stored.Results || [])].slice(0, 5),
    Tasks: moveTask(stored.Tasks, task, "review"),
  });
}

const moveTask = (tasks, title, status) =>
  tasks.map((v) =>
    title && v.Title === title && v.Status !== "done"
      ? { ...v, Status: status }
      : v,
  );

function sessionForm(s) {
  return `<form id="sessionForm" data-id="${s.ID}"><label class="field" for="sTitle">${t("Título", "Title")}</label><input id="sTitle" required maxlength="80" value="${esc(s.Title)}">
 <label class="field" for="sGoal">${t("Objetivo", "Goal")}</label><textarea id="sGoal" maxlength="600" rows="3" placeholder="${t("Ejemplo: revisar secretos expuestos antes de publicar", "Example: check for exposed secrets before publishing")}">${esc(s.Goal)}</textarea>
 <label class="field" for="sScope">${t("Alcance", "Scope")}</label><textarea id="sScope" maxlength="600" rows="2" placeholder="${t("Qué se revisa y qué queda fuera", "What is reviewed and what is left out")}">${esc(s.Scope)}</textarea>
 ${modeChoice(s.Mode || "assist")}
 <p class="small">${t("Se guarda en tu equipo sin cifrar. No escribas claves.", "Saved on your device without encryption. Do not type keys.")}</p>
 <div class="line"><button class="primary">${t("Guardar", "Save")}</button><button type="button" class="danger" id="deleteSession">${t("Eliminar sesión", "Delete session")}</button></div></form><div id="confirmSession"></div>`;
}

function modeChoice(current) {
  const modes = [
    [
      "manual",
      t("Manual", "Manual"),
      t("No se consulta a ningún modelo.", "No model is contacted."),
    ],
    [
      "assist",
      t("Colaborativo", "Collaborative"),
      t("Apruebas cada envío.", "You approve every request."),
    ],
    [
      "auto",
      t("Autónomo", "Autonomous"),
      t(
        "Lee y consulta solo, hasta 8 veces. Los cambios siempre los apruebas tú.",
        "It reads and asks on its own, up to 8 times. You always approve changes.",
      ),
    ],
  ];
  return `<fieldset class="modes"><legend>${t("Modo de trabajo", "Working mode")}</legend>${modes.map(([id, name, hint]) => `<label><input type="radio" name="mode" value="${id}" ${id === current ? "checked" : ""}><span>${name} <small>${hint}</small></span></label>`).join("")}</fieldset>`;
}

function agentPanel() {
  const head = `<h2>${t("¿Quieres que el agente proponga las tareas?", "Should the agent propose the tasks?")}</h2>`;
  if (planSending && planSending === planSession)
    return `${head}<p role="status"><span class="spin" aria-hidden="true"></span> ${t("El agente está preparando el plan…", "The agent is preparing the plan…")}</p><button id="cancelTasks">${t("Cancelar", "Cancel")}</button>`;
  if (planProposal?.session === planSession)
    return `${head}<p>${t("Es una propuesta sin verificar. Elige lo que entra en tu plan.", "This is an unverified proposal. Choose what enters your plan.")}</p>
 ${planProposal.tasks.map((title, i) => `<label class="har-option"><input type="checkbox" data-pick="${i}" checked> ${esc(title)}</label>`).join("")}
 <div class="tools"><button class="primary" id="acceptTasks">${t("Añadir seleccionadas", "Add selected")}</button><button id="dropTasks">${t("Descartar", "Discard")}</button></div>`;
  if (planPreview?.session === planSession)
    return `${head}<h3>${t("Texto que se enviará", "Text to be sent")}</h3><div class="info">${esc(planPreview.text)}</div>
 <p class="small">${t("Destino", "Destination")}: <span class="mono">${esc(cfg.Base)}</span> · ${esc(cfg.Model)}</p>${providerLimit()}
 <div class="tools"><button class="primary" id="sendPlan">${t("Confirmar y enviar", "Confirm and send")}</button><button id="closePreview">${t("No enviar", "Do not send")}</button></div>`;
  return `${head}<p>${t("Envía tu objetivo, tu alcance y los tipos de señal de la revisión abierta. No envía archivos, nombres ni rutas.", "Sends your goal, scope and the signal types of the open review. No files, names or paths.")}</p><button id="previewPlan">${t("Ver lo que se enviará", "See what will be sent")}</button>`;
}

function board(s) {
  const names = lanes();
  return `<div class="gap"><form class="work-form" id="newTask"><input required maxlength="160" autocomplete="off" aria-label="${t("Nueva tarea", "New task")}" placeholder="${t("Añadir una tarea propia", "Add your own task")}" ${s.Tasks.length >= 20 ? "disabled" : ""}><button ${s.Tasks.length >= 20 ? "disabled" : ""}>${t("Añadir", "Add")}</button></form>
 <div class="board">${names
   .map(
     ([id, name]) =>
       `<section class="lane" data-lane="${id}"><h3>${name} · ${s.Tasks.filter((v) => v.Status === id).length}</h3>${s.Tasks.map(
         (v, i) =>
           v.Status !== id
             ? ""
             : `<article class="task"><p>${esc(v.Title)}</p><small>${v.Source === "agent" ? t("Propuesta del agente", "Agent proposal") : t("Tuya", "Yours")}</small>
 ${s.Mode !== "manual" && v.Status !== "done" ? `<button data-investigate="${i}">${t("Investigar", "Investigate")}</button>` : ""}<div class="line"><select data-move="${i}" aria-label="${t("Estado", "Status")}">${opts(names, v.Status)}</select><button class="link" data-remove="${i}">${t("Quitar", "Remove")}</button></div></article>`,
       ).join("")}</section>`,
   )
   .join("")}</div></div>`;
}

function bindSession(session) {
  const space = session.Workspace;
  const draft = () => ({
    ...session,
    Mode: $('input[name="mode"]:checked').value,
    Title: $("#sTitle").value,
    Goal: $("#sGoal").value,
    Scope: $("#sScope").value,
  });
  // Every change saves the form too, so typed text is never lost on redraw.
  const save = async (tasks) => {
    await api().SaveSession({ ...draft(), Tasks: tasks });
    if (view === "plan") await planView();
  };
  $("#sessionForm").onsubmit = (e) => {
    e.preventDefault();
    run(async () => {
      planPreview = null;
      await save(session.Tasks);
      toast(t("Sesión guardada.", "Session saved."));
    })();
  };
  // A preview no longer matches once the text changes.
  all('input[name="mode"]').forEach(
    (el) =>
      (el.onchange = run(async () => {
        // A new level never applies to work already in progress.
        autoRun = 0;
        planPreview = agentPreview = null;
        if (el.value === "manual") {
          planProposal = agentState = null;
          await api().CancelTasks();
          await api().StopAgent();
        }
        await save(session.Tasks);
      })),
  );
  $("#sessionForm").oninput = (event) => {
    if (event.target.name === "mode") return;
    $("#sessionForm").dataset.dirty = "1";
    if (planPreview) {
      planPreview = null;
      redrawAgent(session, draft);
    }
    if (agentPreview) {
      agentPreview = null;
      $("#agentRead").innerHTML = readPanel();
      bindRead(session, draft);
    }
  };
  $("#deleteSession").onclick = () =>
    confirmDelete(
      $("#confirmSession"),
      t(
        "¿Eliminar esta sesión y su plan?",
        "Delete this session and its plan?",
      ),
      async () => {
        await api().DeleteSession(space, session.ID);
        backToProject();
      },
    );
  $("#newTask").onsubmit = (e) => {
    e.preventDefault();
    const title = $("#newTask input").value;
    run(() =>
      save([
        ...session.Tasks,
        { Title: title, Status: "todo", Source: "user" },
      ]),
    )();
  };
  all("[data-investigate]").forEach(
    (el) =>
      (el.onclick = run(async () => {
        if (!linked()) {
          $(".code").scrollIntoView?.(true);
          return toast(
            t(
              "Primero carga el código del proyecto.",
              "Load the project code first.",
            ),
          );
        }
        if (agentBusy) return;
        agentState = null;
        await prepare(
          session,
          draft,
          session.Tasks[+el.dataset.investigate].Title,
        );
        $("#s3").scrollIntoView?.(true);
      })),
  );
  all("[data-move]").forEach(
    (el) =>
      (el.onchange = run(() =>
        save(
          session.Tasks.map((v, i) =>
            i === +el.dataset.move ? { ...v, Status: el.value } : v,
          ),
        ),
      )),
  );
  all("[data-remove]").forEach(
    (el) =>
      (el.onclick = run(() =>
        save(session.Tasks.filter((_, i) => i !== +el.dataset.remove)),
      )),
  );
  bindAgent(session, draft);
  bindRead(session, draft);
}

function redrawAgent(session, draft) {
  const host = $("#agentPlan");
  if (!host) return;
  host.innerHTML = agentPanel();
  bindAgent(session, draft);
}

function bindAgent(session, draft) {
  const redraw = () => redrawAgent(session, draft);
  const on = (id, fn) => {
    const el = $(id);
    if (el) el.onclick = run(fn);
  };
  on("#previewPlan", async () => {
    const review = linked() ? cur.Key : 0,
      requested = lang;
    // Save first: the screen is redrawn from storage when the answer arrives.
    const input = await api().SaveSession(draft());
    const text = await api().PreviewTasks(input, review, requested);
    planPreview = {
      session: session.ID,
      input,
      review,
      lang: requested,
      text,
    };
    if (view === "plan") await planView();
  });
  on("#closePreview", async () => {
    planPreview = null;
    redraw();
  });
  on("#sendPlan", async () => {
    if (!cfg.Key && ["vercel", "openai"].includes(cfg.Kind)) {
      returnToPlan = true;
      return render("settings");
    }
    if (planSending) return;
    const sent = planPreview;
    planPreview = null;
    planSending = sent.session;
    redraw();
    try {
      const tasks = await api().ProposeTasks(
        sent.input,
        sent.review,
        { ...cfg },
        sent.text,
        sent.lang,
      );
      planProposal = { session: sent.session, tasks };
    } finally {
      planSending = 0;
      if (view === "plan") await planView();
    }
  });
  on("#cancelTasks", () => api().CancelTasks());
  on("#dropTasks", async () => {
    planProposal = null;
    redraw();
  });
  on("#acceptTasks", async () => {
    const picked = all("[data-pick]")
      .filter((b) => b.checked)
      .map((b) => ({
        Title: planProposal.tasks[+b.dataset.pick],
        Status: "todo",
        Source: "agent",
      }));
    if (session.Tasks.length + picked.length > 20)
      return toast(
        t(
          "El plan admite hasta 20 tareas. Desmarca o quita algunas.",
          "A plan holds up to 20 tasks. Deselect or remove some.",
        ),
      );
    await api().SaveSession({
      ...draft(),
      Tasks: [...session.Tasks, ...picked],
    });
    planProposal = null;
    await planView();
  });
}

/* Investigation with read-only tools over the open review. */
const needsKey = () => !cfg.Key && ["vercel", "openai"].includes(cfg.Kind);

const toolNames = () => ({
  propose_edit: t("Proponer cambio", "Propose change"),
  add_task: t("Sugerir tarea", "Suggest task"),
  list_files: t("Listar archivos", "List files"),
  search: t("Buscar texto", "Search text"),
  read_file: t("Leer archivo", "Read file"),
  list_signals: t("Ver señales", "List signals"),
});

function keyForm() {
  return `<form id="keyForm" class="keyform"><label class="field" for="sKey">${t("Falta tu clave de API del proveedor. Se pega una vez.", "Your provider API key is missing. Paste it once.")}</label>
 <div class="work-form"><input id="sKey" type="password" required autocomplete="off"><button>${t("Usar clave", "Use key")}</button></div>
 ${canRemember ? `<label class="har-option"><input type="checkbox" id="rememberKey" checked> ${t("Recordarla en el Administrador de credenciales de Windows", "Remember it in Windows Credential Manager")}</label>` : `<p class="small">${t("En este sistema se guarda solo hasta cerrar la app.", "On this system it is kept only until you close the app.")}</p>`}</form>`;
}

function readPanel() {
  const head = "";
  const state = agentState?.session === planSession ? agentState : null;
  if (agentBusy && agentBusy === planSession)
    return `${head}<p role="status"><span class="spin" aria-hidden="true"></span> ${t("El agente está analizando…", "The agent is analyzing…")}</p><button id="stopAgent">${t("Detener", "Stop")}</button>`;
  if (state) return head + agentSteps(state.view);
  if (agentPreview?.session === planSession)
    return `${head}<h3>${t("Primer mensaje", "First message")}</h3>${agentPreview.task ? `<p class="small">${t("Tarea", "Task")}: <b>${esc(agentPreview.task)}</b></p>` : ""}<div class="info">${esc(agentPreview.text)}</div>
 <p class="small">${t("Destino", "Destination")}: <span class="mono">${esc(cfg.Base)}</span> · ${esc(cfg.Model)}. ${t("Hasta 8 consultas al modelo. La respuesta se guarda en esta sesión.", "Up to 8 model requests. The answer is kept in this session.")}</p>${providerLimit()}
 ${agentPreview.auto ? `<p class="notice">${t("Modo autónomo: los resultados se envían sin que los revises antes. La ocultación de secretos puede fallar. Úsalo con material que puedas compartir con el proveedor.", "Autonomous mode: results are sent without your review. Secret hiding can miss things. Use it with material you may share with the provider.")}</p>` : ""}
 ${needsKey() ? keyForm() : ""}<div class="tools"><button class="primary" id="startAgent" ${needsKey() ? "disabled" : ""}>${agentPreview.auto ? t("Iniciar en autónomo", "Start autonomously") : t("Iniciar investigación", "Start investigation")}</button><button id="closeAgent">${t("No iniciar", "Do not start")}</button></div>`;
  if (!linked())
    return `<p class="notice">${t("Para que el agente investigue, carga el código con los botones de arriba.", "To let the agent investigate, load the code with the buttons above.")}</p>`;
  const session = currentSession;
  return `<p>${t("El agente lee el código y responde. Investiga el objetivo completo aquí, o una tarea desde su tarjeta. No ejecuta nada.", "The agent reads the code and answers. Investigate the whole goal here, or one task from its card. It runs nothing.")}</p>
 <label class="har-option"><input type="checkbox" id="canEdit" ${session?.CanEdit && canWrite ? "checked" : ""} ${canWrite ? "" : "disabled"}> ${t("Permitir que proponga cambios en los archivos. Nada se escribe sin que lo apruebes.", "Let it propose file changes. Nothing is written without your approval.")}</label>
 ${canWrite ? "" : `<p class="small">${t("Para cambiar archivos, carga una carpeta de tu equipo. GitHub y la demo son solo lectura.", "To change files, load a folder from your computer. GitHub and the demo are read-only.")}</p>`}
 <button class="primary" id="previewAgent">${t("Preparar investigación", "Prepare investigation")}</button>`;
}

function suggestions(v) {
  const have = new Set(currentSession?.Tasks.map((x) => x.Title));
  const left = (v.Tasks || []).filter((title) => !have.has(title));
  return left.length
    ? `<h3>${t("Tareas que sugiere", "Suggested tasks")}</h3>${left.map((title) => `<div class="line"><span>${esc(title)}</span><button data-suggest="${esc(title)}">${t("Añadir al plan", "Add to plan")}</button></div>`).join("")}`
    : "";
}

function followForm(v) {
  if (v.Used >= 24) return "";
  return `<form id="followForm"><label class="field" for="followText">${t("Repregunta o pide más", "Ask a follow-up")}</label>
 <textarea id="followText" rows="2" maxlength="600" required></textarea>
 <div class="chips">${[
   t("¿Qué corrijo primero y por qué?", "What should I fix first, and why?"),
   t("Explícamelo más simple", "Explain it more simply"),
   ...(v.CanEdit ? [t("Propón la corrección", "Propose the fix")] : []),
 ]
   .map((q) => `<button type="button" data-ask="${esc(q)}">${esc(q)}</button>`)
   .join(
     "",
   )}</div><button class="primary">${t("Enviar", "Send")}</button></form>`;
}

function agentSteps(v) {
  const pending = v.Calls.filter((c) => !c.Sent).length;
  const steps = v.Calls.map(
    (c) =>
      `<details class="step" ${c.Sent ? "" : "open"}><summary>${esc(toolNames()[c.Tool] || c.Tool)} <span class="mono">${esc(c.Input)}</span> · ${c.Sent ? t("enviado", "sent") : t("sin enviar", "not sent")}</summary><pre>${esc(c.Output)}</pre></details>`,
  ).join("");
  const count = `<p class="small">${t("Consultas al modelo", "Model requests")}: ${v.Used}/${v.Limit} · ${esc(v.Model)}</p>`;
  if (v.Status === "done")
    return `${count}${steps}<p class="notice">${t("Respuesta lista y guardada en el paso 4. Todavía sin verificar.", "Answer ready and saved in step 4. Not verified yet.")}</p>${openChanges ? `<div class="tools"><button class="primary" id="goChanges">${t("Revisar cambios propuestos", "Review proposed changes")} (${openChanges})</button></div>` : ""}${suggestions(v)}${followForm(v)}<div class="tools"><button id="endAgent">${t("Nueva investigación", "New investigation")}</button></div>`;
  return `${count}${steps}${pending ? `<p>${t("Revisa lo que está sin enviar. La ocultación de secretos puede fallar.", "Check what has not been sent. Secret hiding can miss things.")}</p>` : ""}
 <div class="tools"><button class="primary" id="continueAgent">${pending ? t("Enviar resultados y continuar", "Send results and continue") : t("Reintentar", "Retry")}</button><button id="endAgent">${t("Terminar sin enviar", "End without sending")}</button></div>`;
}

async function prepare(session, draft, task) {
  const input = await api().SaveSession(draft());
  const review = cur.Key,
    requested = lang;
  const goal = [task, input.Goal, input.Scope]
    .filter(Boolean)
    .join("\n")
    .slice(0, 600);
  const canEdit = !!input.CanEdit && canWrite;
  const text = await api().PreviewAgent(review, goal, requested, canEdit);
  agentPreview = {
    canEdit,
    session: session.ID,
    review,
    goal,
    task,
    lang: requested,
    text,
    auto: input.Mode === "auto",
  };
  if (view === "plan") await planView();
}

function bindRead(session, draft) {
  const on = (id, fn) => {
    const el = $(id);
    if (el) el.onclick = run(fn);
  };
  const redraw = async () => {
    if (view === "plan") await planView();
  };
  // One request at a time; a failed step keeps the previous one on screen.
  const step = async (call) => {
    agentBusy = session.ID;
    await redraw();
    try {
      const result = await call();
      if (agentBusy) {
        agentState = { session: session.ID, view: result };
        if (result.Status === "done")
          await keepResult(session.Workspace, session.ID, result, agentTask);
      }
    } finally {
      agentBusy = 0;
      await redraw();
      if (agentState?.view.Status === "done") $("#s4")?.scrollIntoView?.(true);
    }
  };
  // Autonomous: keep going until the answer, a stop or leaving the screen.
  const follow = async () => {
    while (
      autoRun === session.ID &&
      agentState?.session === session.ID &&
      agentState.view.Status === "review"
    ) {
      const id = agentState.view.ID;
      agentState.view.Calls.forEach((c) => (c.Sent = true));
      await step(() => api().ContinueAgent(id, { ...cfg }));
    }
  };
  on("#previewAgent", () => prepare(session, draft, ""));
  if ($("#canEdit"))
    $("#canEdit").onchange = run(async () => {
      session.CanEdit = $("#canEdit").checked;
      await api().SaveSession({ ...draft(), CanEdit: session.CanEdit });
    });
  if ($("#keyForm"))
    $("#keyForm").onsubmit = (e) => {
      e.preventDefault();
      run(async () => {
        cfg = { ...cfg, Key: $("#sKey").value.trim() };
        if ($("#rememberKey")?.checked) await api().SaveKey({ ...cfg });
        await planView();
      })();
    };
  if ($("#followForm")) {
    attachMic($("#followText"));
    const send = (question) =>
      run(async () => {
        if (agentBusy || !question.trim()) return;
        const id = agentState.view.ID;
        agentTask = "";
        await step(() => api().FollowUp(id, question, { ...cfg }));
        await follow();
      })();
    $("#followForm").onsubmit = (e) => {
      e.preventDefault();
      send($("#followText").value);
    };
    all("[data-ask]").forEach((b) => (b.onclick = () => send(b.dataset.ask)));
  }
  on("#goChanges", () => $("#s4").scrollIntoView({ block: "start" }));
  all("[data-suggest]").forEach(
    (b) =>
      (b.onclick = run(async () => {
        const input = draft();
        if (input.Tasks.length >= 20) return;
        await api().SaveSession({
          ...input,
          Tasks: [
            ...input.Tasks,
            { Title: b.dataset.suggest, Status: "todo", Source: "agent" },
          ],
        });
        await planView();
      })),
  );
  on("#closeAgent", async () => {
    agentPreview = null;
    await redraw();
  });
  on("#startAgent", async () => {
    if (needsKey()) {
      returnToPlan = true;
      return render("settings");
    }
    if (agentBusy) return;
    const p = agentPreview;
    agentPreview = null;
    autoRun = p.auto ? session.ID : 0;
    agentTask = p.task;
    if (p.task) {
      const input = draft();
      await api().SaveSession({
        ...input,
        Tasks: moveTask(input.Tasks, p.task, "doing"),
      });
    }
    await step(() =>
      api().StartAgent(p.review, p.goal, { ...cfg }, p.text, p.lang, p.canEdit),
    );
    await follow();
  });
  on("#continueAgent", async () => {
    if (needsKey()) {
      returnToPlan = true;
      return render("settings");
    }
    if (agentBusy) return;
    const id = agentState.view.ID;
    agentState.view.Calls.forEach((c) => (c.Sent = true));
    await step(() => api().ContinueAgent(id, { ...cfg }));
  });
  on("#stopAgent", async () => {
    autoRun = 0;
    agentBusy = 0;
    agentState = null;
    await api().StopAgent();
    await redraw();
  });
  on("#endAgent", async () => {
    await api().StopAgent();
    agentState = null;
    await redraw();
  });
}
