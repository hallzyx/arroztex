"use strict";
/* One linear path: project, code, session. Plus a first-run tour of it. */
let toSession = false;

async function showSteps() {
  const host = $("#steps");
  let spaces;
  try {
    spaces = (await api().Workspaces()) || [];
  } catch (e) {
    // Code can still be opened when the local database cannot.
    if (host?.isConnected)
      $("#step1").innerHTML =
        `<div><h3>1. ${t("Tu proyecto", "Your project")}</h3><p class="notice" role="alert">${esc(errorMessage(e))}</p></div>`;
    return;
  }
  if (!host?.isConnected) return;
  if (!spaces.some((w) => w.ID === workspaceID))
    workspaceID = spaces.length === 1 ? spaces[0].ID : 0;
  const space = spaces.find((w) => w.ID === workspaceID);
  if (cur && space && !cur.project) await linkCode(cur, space.ID);
  const sessions = space ? (await api().Sessions(space.ID)) || [] : [];
  if (!host.isConnected) return;
  const fill = (n, done, current, title, body) => {
    const li = $("#step" + n);
    li.className = done ? "done" : current ? "current" : "";
    if (current) li.setAttribute("aria-current", "step");
    else li.removeAttribute("aria-current");
    li.innerHTML = `<span class="num" aria-hidden="true">${done ? "✓" : n}</span><div><h3>${n}. ${title}</h3>${body}</div>`;
  };
  const choose = spaces.length
    ? `<select id="stepProject" aria-label="${t("Proyecto", "Project")}">${opts(
        [
          [0, t("Elige un proyecto…", "Choose a project…")],
          ...spaces.map((w) => [w.ID, w.Name]),
        ],
        workspaceID,
      )}</select>`
    : "";
  const create = `<form class="work-form" id="stepNew"><input required maxlength="80" autocomplete="off" aria-label="${t("Nuevo proyecto", "New project")}" placeholder="${t("Nombre del nuevo proyecto", "New project name")}"><button>${t("Crear proyecto", "Create project")}</button></form>`;
  fill(
    1,
    !!space,
    !space,
    t("Tu proyecto", "Your project"),
    `<p>${t("Es tu espacio de trabajo: guarda las sesiones y revisiones de un mismo encargo.", "Your workspace: it keeps the sessions and reviews of one job.")}</p>
     ${choose}${space ? `<details><summary>${t("Crear otro proyecto", "Create another project")}</summary>${create}</details>` : create}`,
  );
  // Step 2 keeps its own controls, so only its state changes here.
  const two = $("#step2");
  two.className = cur ? "done" : space ? "current" : "";
  if (space && !cur) two.setAttribute("aria-current", "step");
  else two.removeAttribute("aria-current");
  two.querySelector(".num").textContent = cur ? "✓" : "2";
  const source = space ? await api().ProjectSource(space.ID) : {};
  if (!host.isConnected) return;
  const text = $("#step2Text");
  if (cur && space && cur.project !== space.ID)
    text.innerHTML = `${t("Abierto", "Open")}: <b>${esc(display(cur))}</b>. ${t("Es de otro proyecto: carga el de este.", "It belongs to another project: load this one's code.")}`;
  if (source.Kind && !(cur && cur.project === space.ID)) {
    text.insertAdjacentHTML(
      "beforeend",
      ` <button class="primary" id="reloadHome">${t("Volver a cargar", "Load again")} ${esc(source.Name)}</button>`,
    );
    $("#reloadHome").onclick = run(async () => {
      $("#reloadHome").disabled = true;
      const p = await api().ReloadSource(space.ID, lang);
      if (!p?.Key) return showSteps();
      add(p, 0, false);
      await linkCode(p, space.ID);
      render("start");
    });
  }
  fill(
    3,
    false,
    !!space && !!cur,
    t("Crea una sesión de investigación", "Create an investigation session"),
    space
      ? `<p>${cur ? t("Define qué quieres averiguar y sigue el plan.", "State what you want to find out and follow the plan.") : t("Puedes planificar ya. Para que el agente investigue falta el paso 2.", "You can plan now. The agent needs step 2 to investigate.")}</p>
         ${sessions.map((s) => `<button class="workspace" data-resume="${s.ID}"><span>${t("Continuar", "Continue")}: ${esc(s.Title)}</span></button>`).join("")}
         <form class="work-form" id="stepSession"><input required maxlength="80" autocomplete="off" aria-label="${t("Nueva sesión", "New session")}" placeholder="${t("Ejemplo: secretos antes de publicar", "Example: secrets before publishing")}"><button class="primary">${t("Crear sesión", "Create session")}</button></form>`
      : `<p class="muted">${t("Primero elige el proyecto del paso 1.", "Choose the project in step 1 first.")}</p>`,
  );
  const open = (id) => {
    planSpace = workspaceID;
    planSession = id;
    render("plan");
  };
  const q = (s) => host.querySelector(s);
  if (q("#stepProject"))
    q("#stepProject").onchange = run(async (e) => {
      workspaceID = +q("#stepProject").value;
      await showSteps();
    });
  q("#stepNew").onsubmit = (e) => {
    e.preventDefault();
    run(async () => {
      workspaceID = await api().SaveWorkspace(0, q("#stepNew input").value);
      await showSteps();
    })();
  };
  host
    .querySelectorAll("[data-resume]")
    .forEach((b) => (b.onclick = () => open(+b.dataset.resume)));
  if (toSession) {
    toSession = false;
    $("#step3").scrollIntoView?.(true);
    q("#stepSession input")?.focus();
  }
  if (q("#stepSession"))
    q("#stepSession").onsubmit = (e) => {
      e.preventDefault();
      run(async () => {
        const saved = await api().SaveSession({
          Workspace: workspaceID,
          Title: q("#stepSession input").value,
          Tasks: [],
        });
        open(saved.ID);
      })();
    };
}

const tourKey = "arroztex-tour-seen";
const tourSteps = () => [
  [
    t("Te muestro el camino", "Here is the path"),
    t(
      "ArrozTex revisa código y archivos en tu equipo. Siempre se avanza igual: proyecto, código y sesión.",
      "ArrozTex reviews code and files on your device. You always move the same way: project, code, session.",
    ),
    "start",
  ],
  [
    t("1. Crea un proyecto", "1. Create a project"),
    t(
      "Un proyecto es tu espacio de trabajo. Dentro viven sus sesiones y revisiones guardadas.",
      "A project is your workspace. Its sessions and saved reviews live inside it.",
    ),
    "work",
  ],
  [
    t("2. Carga lo que vas a revisar", "2. Load what you will review"),
    t(
      "Desde Inicio abre una carpeta, un repositorio público o un archivo. Entonces aparecen sus pantallas: hallazgos, remediación e informes.",
      "From Home open a folder, a public repository or a file. Its screens then appear: findings, remediation and reports.",
    ),
    "start",
  ],
  [
    t("3. Crea una sesión", "3. Create a session"),
    t(
      "La sesión tiene cuatro pasos: objetivo, plan, investigar y revisar. El agente puede proponer cambios; nada se envía ni se escribe sin que lo apruebes.",
      "A session has four steps: goal, plan, investigate and review. The agent can propose changes; nothing is sent or written without your approval.",
    ),
    "work",
  ],
];

function endTour() {
  $("#tour")?.remove();
  all(".tour-mark").forEach((el) => el.classList.remove("tour-mark"));
  try {
    localStorage.setItem(tourKey, "1");
  } catch {}
}

function startTour(index = 0) {
  $("#tour")?.remove();
  all(".tour-mark").forEach((el) => el.classList.remove("tour-mark"));
  const steps = tourSteps(),
    [title, body, target] = steps[index],
    last = index === steps.length - 1;
  $(`[data-nav="${target}"]`)?.classList.add("tour-mark");
  const box = document.createElement("div");
  box.id = "tour";
  box.setAttribute("role", "dialog");
  box.setAttribute("aria-labelledby", "tourTitle");
  box.innerHTML = `<small>${index + 1} / ${steps.length}</small><h2 id="tourTitle">${title}</h2><p>${body}</p>
  <div class="tools"><button class="link" id="tourSkip">${t("Omitir", "Skip")}</button>${index ? `<button id="tourBack">${t("Atrás", "Back")}</button>` : ""}<button class="primary" id="tourNext">${last ? t("Empezar", "Start") : t("Siguiente", "Next")}</button></div>`;
  document.body.append(box);
  box.querySelector("#tourSkip").onclick = endTour;
  if (index)
    box.querySelector("#tourBack").onclick = () => startTour(index - 1);
  box.querySelector("#tourNext").onclick = () => {
    if (!last) return startTour(index + 1);
    endTour();
    render("start");
  };
  box.querySelector("#tourNext").focus();
}

document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && $("#tour")) endTour();
});

function firstRunTour() {
  let seen = false;
  try {
    seen = !!localStorage.getItem(tourKey);
  } catch {}
  if (!seen) startTour();
}
