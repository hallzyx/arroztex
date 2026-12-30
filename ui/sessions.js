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

async function planView() {
  const epoch = ++planEpoch;
  const spaces = (await api().Workspaces()) || [];
  if (view !== "plan" || epoch !== planEpoch) return;
  if (!spaces.some((w) => w.ID === planSpace)) planSpace = spaces[0]?.ID || 0;
  const sessions = planSpace ? (await api().Sessions(planSpace)) || [] : [];
  if (view !== "plan" || epoch !== planEpoch) return;
  const session = sessions.find((s) => s.ID === planSession) || sessions[0];
  if (session?.ID !== planSession) planPreview = null;
  planSession = session?.ID || 0;
  if (autoRun !== planSession) autoRun = 0;
  // Redraws during agent work must not erase text that is still unsaved.
  const form = $("#sessionForm");
  const typed =
    form?.dataset.dirty && +form.dataset.id === planSession
      ? ["#sTitle", "#sGoal", "#sScope"].map((id) => $(id).value)
      : null;
  const manual = session?.Mode === "manual";

  const heading = `<div class="heading"><div><h1>${t("Plan de ejecución", "Execution plan")}</h1><p>${t("Define qué investigar, con qué alcance y en qué orden.", "Define what to investigate, its scope and the order.")}</p></div></div>`;
  if (!planSpace) {
    page.innerHTML = `${heading}<div class="panel"><h2>${t("Primero, un proyecto", "First, a project")}</h2><p>${t("Las sesiones se guardan dentro de un proyecto. Usa un nombre sin información privada.", "Sessions are saved inside a project. Use a name without private data.")}</p>
 <form class="work-form" id="planProject"><input required maxlength="80" autocomplete="off" aria-label="${t("Nombre del proyecto", "Project name")}" placeholder="${t("Nombre del proyecto", "Project name")}"><button class="primary">${t("Crear proyecto", "Create project")}</button></form></div>`;
    $("#planProject").onsubmit = (e) => {
      e.preventDefault();
      run(async () => {
        planSpace = await api().SaveWorkspace(0, $("#planProject input").value);
        await planView();
      })();
    };
    return;
  }

  page.innerHTML = `${heading}<div class="work-grid"><section class="panel">
 <label class="field" for="planSpace">${t("Proyecto", "Project")}</label><select id="planSpace">${opts(
   spaces.map((w) => [w.ID, w.Name]),
   planSpace,
 )}</select>
 <h2 class="gap">${t("Sesiones", "Sessions")} · ${sessions.length}</h2>
 ${sessions.map((s) => `<button class="workspace ${s === session ? "chosen" : ""}" data-session="${s.ID}"><span>${esc(s.Title)}</span><small>${s.Tasks.filter((v) => v.Status === "done").length}/${s.Tasks.length}</small></button>`).join("")}
 <form id="newSession"><label class="field" for="newTitle">${t("Nueva sesión", "New session")}</label><div class="work-form"><input id="newTitle" required maxlength="80" autocomplete="off" placeholder="${t("Título", "Title")}"><button class="primary">${t("Crear", "Create")}</button></div></form></section>
 <section class="panel">${session ? sessionForm(session) : `<h2>${t("Crea tu primera sesión", "Create your first session")}</h2><p>${t("Una sesión responde a una pregunta: ¿qué queremos investigar?", "A session answers one question: what do we want to investigate?")}</p>`}</section></div>
 ${session ? `${manual ? "" : `<div class="panel gap" id="agentPlan">${agentPanel()}</div>`}${board(session)}${manual ? "" : `<div class="panel gap" id="agentRead">${readPanel()}</div>`}` : ""}`;

  $("#planSpace").onchange = (e) => {
    planSpace = +e.target.value;
    planSession = 0;
    run(planView)();
  };
  all("[data-session]").forEach(
    (b) =>
      (b.onclick = run(async () => {
        planSession = +b.dataset.session;
        await planView();
      })),
  );
  $("#newSession").onsubmit = (e) => {
    e.preventDefault();
    run(async () => {
      const saved = await api().SaveSession({
        Workspace: planSpace,
        Title: $("#newTitle").value,
        Tasks: [],
      });
      planSession = saved.ID;
      await planView();
    })();
  };
  if (session) {
    if (typed) {
      ["#sTitle", "#sGoal", "#sScope"].forEach(
        (id, i) => ($(id).value = typed[i]),
      );
      $("#sessionForm").dataset.dirty = "1";
    }
    bindSession(session);
    all("#sGoal, #sScope").forEach(attachMic);
  }
}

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
        "Apruebas el inicio y el agente sigue solo, con lectura y hasta 8 consultas.",
        "You approve the start and the agent goes on alone, read-only, up to 8 requests.",
      ),
    ],
  ];
  return `<fieldset class="modes"><legend>${t("Modo de trabajo", "Working mode")}</legend>${modes.map(([id, name, hint]) => `<label><input type="radio" name="mode" value="${id}" ${id === current ? "checked" : ""}><span>${name} <small>${hint}</small></span></label>`).join("")}</fieldset>`;
}

function agentPanel() {
  const head = `<h2>${t("Proponer tareas con el agente", "Propose tasks with the agent")}</h2>`;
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
 <div class="line"><select data-move="${i}" aria-label="${t("Estado", "Status")}">${opts(names, v.Status)}</select><button class="link" data-remove="${i}">${t("Quitar", "Remove")}</button></div></article>`,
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
        planSession = 0;
        await planView();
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
    const review = cur?.Key || 0,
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
  list_files: t("Listar archivos", "List files"),
  search: t("Buscar texto", "Search text"),
  read_file: t("Leer archivo", "Read file"),
  list_signals: t("Ver señales", "List signals"),
});

function readPanel() {
  const head = `<h2>${t("Investigar con el agente", "Investigate with the agent")}</h2>`;
  const state = agentState?.session === planSession ? agentState : null;
  if (agentBusy && agentBusy === planSession)
    return `${head}<p role="status"><span class="spin" aria-hidden="true"></span> ${t("El agente está analizando…", "The agent is analyzing…")}</p><button id="stopAgent">${t("Detener", "Stop")}</button>`;
  if (state) return head + agentSteps(state.view);
  if (agentPreview?.session === planSession)
    return `${head}<h3>${t("Primer mensaje", "First message")}</h3><div class="info">${esc(agentPreview.text)}</div>
 <p class="small">${t("Destino", "Destination")}: <span class="mono">${esc(cfg.Base)}</span> · ${esc(cfg.Model)}. ${t("Hasta 8 consultas al modelo.", "Up to 8 model requests.")}</p>${providerLimit()}
 ${agentPreview.auto ? `<p class="notice">${t("Modo autónomo: los resultados se envían sin que los revises antes. La ocultación de secretos puede fallar. Úsalo con material que puedas compartir con el proveedor.", "Autonomous mode: results are sent without your review. Secret hiding can miss things. Use it with material you may share with the provider.")}</p>` : ""}
 <div class="tools"><button class="primary" id="startAgent">${agentPreview.auto ? t("Iniciar en autónomo", "Start autonomously") : t("Iniciar investigación", "Start investigation")}</button><button id="closeAgent">${t("No iniciar", "Do not start")}</button></div>`;
  return `${head}<p>${t("El agente puede listar, buscar y leer el texto de la revisión abierta. No puede escribir ni ejecutar nada, y ves cada resultado antes de enviarlo.", "The agent can list, search and read the text of the open review. It cannot write or run anything, and you see each result before it is sent.")}</p>
 ${cur ? `<button id="previewAgent">${t("Preparar investigación", "Prepare investigation")}</button>` : `<p class="notice">${t("Abre una revisión para que el agente tenga algo que leer.", "Open a review so the agent has something to read.")}</p>`}`;
}

function agentSteps(v) {
  const pending = v.Calls.filter((c) => !c.Sent).length;
  const steps = v.Calls.map(
    (c) =>
      `<details class="step" ${c.Sent ? "" : "open"}><summary>${esc(toolNames()[c.Tool] || c.Tool)} <span class="mono">${esc(c.Input)}</span> · ${c.Sent ? t("enviado", "sent") : t("sin enviar", "not sent")}</summary><pre>${esc(c.Output)}</pre></details>`,
  ).join("");
  const count = `<p class="small">${t("Consultas al modelo", "Model requests")}: ${v.Used}/${v.Limit} · ${esc(v.Model)}</p>`;
  if (v.Status === "done")
    return `${count}${steps}<h3>${t("Respuesta sin verificar", "Unverified answer")}</h3><div class="info">${esc(v.Answer)}</div><div class="tools"><button id="endAgent">${t("Nueva investigación", "New investigation")}</button></div>`;
  return `${count}${steps}${pending ? `<p>${t("Revisa lo que está sin enviar. La ocultación de secretos puede fallar.", "Check what has not been sent. Secret hiding can miss things.")}</p>` : ""}
 <div class="tools"><button class="primary" id="continueAgent">${pending ? t("Enviar resultados y continuar", "Send results and continue") : t("Reintentar", "Retry")}</button><button id="endAgent">${t("Terminar sin enviar", "End without sending")}</button></div>`;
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
      if (agentBusy) agentState = { session: session.ID, view: result };
    } finally {
      agentBusy = 0;
      await redraw();
    }
  };
  on("#previewAgent", async () => {
    const input = await api().SaveSession(draft());
    const review = cur.Key,
      requested = lang;
    const goal = [input.Goal, input.Scope].filter(Boolean).join("\n");
    const text = await api().PreviewAgent(review, goal, requested);
    agentPreview = {
      session: session.ID,
      review,
      goal,
      lang: requested,
      text,
      auto: input.Mode === "auto",
    };
    await redraw();
  });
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
    await step(() =>
      api().StartAgent(p.review, p.goal, { ...cfg }, p.text, p.lang),
    );
    // Autonomous: keep going until the answer, a stop or leaving the screen.
    while (
      autoRun === session.ID &&
      agentState?.session === session.ID &&
      agentState.view.Status === "review"
    ) {
      const id = agentState.view.ID;
      agentState.view.Calls.forEach((c) => (c.Sent = true));
      await step(() => api().ContinueAgent(id, { ...cfg }));
    }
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
