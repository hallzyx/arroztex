"use strict";
const $ = (s) => document.querySelector(s),
  all = (s) => [...document.querySelectorAll(s)];
const page = $("#page"),
  api = () => window.go.main.App;
const esc = (s) =>
  String(s).replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const icons = {
  start: "M3 11l9-8 9 8M5 10v11h14V10M10 21v-6h4v6",
  activity: "M4 12a8 8 0 1 0 2.5-5.8M4 4v5h5M12 8v5l3 2",
  reports: "M6 2h8l5 5v15H6zM14 2v6h5M9 13h7M9 17h5",
  packs: "M3 7l9-5 9 5v10l-9 5-9-5zM3 7l9 5 9-5M12 12v10",
  inventory: "M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6zM12 8v4M6 16v-4h12v4",
  redact: "M4 4h16M4 9h9M4 14h16v5H4zM7 16.5h10",
  work: "M3 6V4h7l2 3h9v13H3zM3 10h18",
  har: "M12 2 3 6v6q0 6 9 10 9-4 9-10V6zM8 12l3 3 5-6",
  fix: "M5 4h14v16H5z M8 11l3 3 5-6",
  home: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
  list: "M3 6h2m4 0h12M3 12h2m4 0h12M3 18h2m4 0h12",
  settings: "M3 7h6m4 0h8M3 17h10m4 0h4M9 4h4v6H9zM13 14h4v6h-4z",
  help: "M12 2a10 10 0 1 1-.01 0M9 9c0-5 8-4 6 0-1 2-3 2-3 5m0 3v1",
};
all("[data-nav]").forEach((b) => {
  b.insertAdjacentHTML(
    "afterbegin",
    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="${icons[b.dataset.nav]}"/></svg>`,
  );
  b.onclick = () => render(b.dataset.nav);
  b.onkeydown = (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const links = all("[data-nav]").filter((v) => !v.closest("[hidden]")),
      i = links.indexOf(b);
    const index = {
      ArrowDown: (i + 1) % links.length,
      ArrowUp: (i + links.length - 1) % links.length,
      Home: 0,
      End: links.length - 1,
    }[event.key];
    if (typeof index === "number") {
      event.preventDefault();
      links[index].focus();
    }
  };
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "F6" || event.altKey || event.ctrlKey || event.metaKey)
    return;
  event.preventDefault();
  if ($("aside").contains(document.activeElement) || !$("[data-nav].active"))
    page.focus();
  else $("[data-nav].active")?.focus();
});
let projects = [],
  cur,
  view = "home",
  level = "",
  area = "",
  pending = "",
  q = "",
  selected = -1,
  timer,
  busy = false;
let cfg = {
  Kind: "vercel",
  Base: "https://ai-gateway.vercel.sh/v1",
  Model: "deepseek/deepseek-v4.1-flash",
  Key: "",
};
const presets = {
  vercel: [
    "Vercel Token Pass",
    "https://ai-gateway.vercel.sh/v1",
    "deepseek/deepseek-v4.1-flash",
  ],
  openai: ["OpenAI", "https://api.openai.com/v1", ""],
  local: ["Local · Ollama / LM Studio", "http://127.0.0.1:11434/v1", ""],
  custom: ["Compatible con OpenAI", "https://", ""],
};
function toast(msg) {
  $("#toast").textContent = String(msg);
  $("#toast").hidden = false;
  clearTimeout(timer);
  timer = setTimeout(() => ($("#toast").hidden = true), 5300);
}
function run(fn) {
  return async () => {
    try {
      await fn();
    } catch (e) {
      toast(errorMessage(e));
    }
  };
}
function reset() {
  q = level = area = pending = "";
  selected = -1;
}
async function linkCode(p, workspace) {
  p.project = workspace;
  await api().RememberSource(p.Key, workspace);
}
function add(p, base = 0, show = true) {
  if (!p?.Key) return;
  p.done = new Set(p.meta?.Done || []);
  setupAnnotations(p);
  p.base = base;
  p.answer = "";
  p.mode = 0;
  projects.unshift(p);
  if (projects.length > 12) projects.pop();
  cur = p;
  if (workspaceID) run(() => linkCode(p, workspaceID))();
  checkBases();
  reset();
  if (show) render(base ? "fix" : "home");
}
async function loadFile(base = 0) {
  if (busy) return;
  busy = true;
  const source = $("#file");
  source?.setAttribute("aria-busy", "true");
  const panel = loadingPanel($("#importStatus"), "file");
  try {
    const p = await api().Import(lang);
    add(p, base);
    if (p?.Key && base && !p.base)
      toast(
        t(
          "Elige dos revisiones del mismo tipo.",
          "Choose two reviews of the same type.",
        ),
      );
  } finally {
    panel.close();
    source?.removeAttribute("aria-busy");
    busy = false;
  }
}
function reportsView() {
  page.innerHTML = `<div class="heading"><h1>${t("Informes", "Reports")}</h1></div><div class="panel"><h2>${esc(display(cur))}</h2>
 <p>${t("El informe en Markdown incluye las señales, su prioridad y su estado. Sustituye los nombres de archivo por identificadores y omite el contenido original y las respuestas de la IA.", "The Markdown report lists signals with priority and status. It replaces file names with identifiers and leaves out source content and AI responses.")}</p>
 <button class="primary" id="exportHere">${t("Exportar informe", "Export report")}</button></div>`;
  $("#exportHere").onclick = () => $("#save").click();
}
function startView() {
  const mark = (path) =>
    `<svg aria-hidden="true" width="25" height="25" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round"><path d="${path}"/></svg>`;
  const card = (id, icon, title, body) =>
    `<button id="${id}" class="source">${mark(icon)}<span><strong>${title}</strong><small>${body}</small></span><span class="arrow">↗</span></button>`;
  $("#crumb").textContent = "ArrozTex  /  " + t("Inicio", "Start");
  $("#save").disabled = true;
  page.innerHTML = `<div class="launch">
   <div class="intro">
    <div class="caps">${t("ESPACIO DE TRABAJO", "WORKSPACE")}</div>
    <h1>${t("¿Qué quieres revisar?", "What would you like to review?")}</h1>
    <p>${t("Empieza sin configurar la IA. El análisis se hace en tu equipo y deja los archivos intactos.", "Start without AI setup. Reviews run locally and leave your files untouched.")}</p>
    <svg class="branches" aria-hidden="true" viewBox="0 0 240 110" fill="none"><g stroke="currentColor" stroke-width="2"><path d="M0 55h240M42 55C74 55 58 19 92 19h86Q198 19 213 55M111 55C143 55 127 91 161 91h79"/><g fill="var(--bg)"><circle cx="42" cy="55" r="6"/><circle cx="111" cy="55" r="6"/><circle cx="213" cy="55" r="6"/><circle cx="93" cy="19" r="6"/><circle cx="164" cy="91" r="6"/></g></g><circle cx="160" cy="19" r="7" fill="var(--green)"/></svg>
   </div>
   <ol class="steps" id="steps">
   <li id="step1"></li>
   <li id="step2"><span class="num" aria-hidden="true">2</span><div><h3>2. ${t("Carga el código que vas a revisar", "Load the code to review")}</h3><p id="step2Text">${cur ? `${t("Abierto", "Open")}: <b>${esc(display(cur))}</b>. ${t("Puedes cargar otro.", "You can load another.")}` : t("Elige una de estas tres formas. Tus archivos quedan intactos.", "Pick one of these three. Your files stay untouched.")}</p>
   ${cur?.source ? `<label class="har-option"><input type="checkbox" id="useBase"> ${t("Comparar con", "Compare with")} ${esc(display(cur))} · ${t("Usa el mismo nombre y origen", "Use the same name and source type")}</label>` : ""}
   <div class="sources">
    ${card("folder", icons.work, t("Abrir carpeta", "Open folder"), t("Proyecto local o repositorio clonado", "Local project or cloned repository"))}
    ${card("github", "M6 3v12a3 3 0 1 0 1 0M6 3a2 2 0 1 0 .01 0M6 13C18 13 18 9 18 7M18 3a2 2 0 1 0 .01 0", t("Importar de GitHub", "Import from GitHub"), t("URL pública · Rama predeterminada", "Public URL · Default branch"))}
    ${card("file", "M6 2h8l5 5v15H6zM14 2v6h5M9 12h7M9 16h5", t("Abrir archivo", "Open file"), t("ZIP, texto o captura HAR", "ZIP, text or HAR capture"))}
   </div>
   <form id="gitForm" hidden class="panel"><label for="repoURL">${t("URL del repositorio público", "Public repository URL")}</label>
    <div class="tools"><input type="url" id="repoURL" autocomplete="off" required spellcheck="false" maxlength="180" placeholder="https://github.com/owner/repo"><button class="primary">${t("Descargar y revisar", "Download and review")}</button></div>
    <small>${t("Al confirmar, se solicita una copia a GitHub sin credenciales (64 MiB máx.). Para repositorios privados, abre la carpeta local. No pegues claves.", "Confirming requests a copy from GitHub without credentials (64 MiB max). For private repositories open the local folder. Never paste keys.")}</small></form>
   <div id="importStatus" role="status"></div>
   </div></li>
   <li id="step3"></li>
   </ol>
   <div class="resume"><button class="link" id="resume">${t("Ver proyectos guardados", "Open saved projects")} →</button>${cur ? `<button id="backReview">${t("Volver a", "Back to")} ${esc(display(cur))}</button>` : ""}</div>
   <section class="practice"><div class="caps">${t("PRÁCTICA GUIADA", "GUIDED PRACTICE")}</div><h2>${t("Laboratorio Atlas", "Atlas Lab")}</h2>
   <p>${t("Practica con 12 archivos ficticios. Abre una señal para entender qué se detectó y sigue el plan para comprobar la corrección.", "Practice with 12 synthetic files. Open a signal to understand the match and follow the plan to check the fix.")}</p>
   <div class="route"><span>01 · ${t("Hallazgos", "Findings")}</span> → <span>02 · ${t("Guía de corrección", "Fix guide")}</span> → <span>03 · ${t("Remediación", "Remediation")}</span></div>
   <button id="demo">${t("Probar Atlas", "Try Atlas")} →</button></section>
  </div>`;
  $("#resume").onclick = () => render("work");
  run(showSteps)();
  if (cur) $("#backReview").onclick = () => render("home");
  $("#file").onclick = run(loadFile);
  $("#demo").onclick = run(async () => add(await api().Demo()));
  $("#github").onclick = () => {
    $("#gitForm").hidden = false;
    $("#repoURL").focus();
  };
  async function readSource(remote) {
    if (busy) return;
    const previous = cur;
    const status = $("#importStatus");
    const url = $("#repoURL").value.trim();
    busy = true;
    const buttons = all(".launch button, #repoURL");
    buttons.forEach((b) => (b.disabled = true));
    const panel = loadingPanel(status, remote ? "github" : "folder", url);
    try {
      const project = await (remote
        ? api().ImportGitHub(url, lang)
        : api().ImportFolder(lang));
      panel.close();
      if (project?.Key) {
        project.source = remote ? "github" : "folder";
        const base =
          previous?.source === project.source &&
          previous.Review.Name === project.Review.Name &&
          $("#useBase")?.checked
            ? previous.Key
            : 0;
        add(project, base);
      }
    } catch (e) {
      panel.close();
      status.textContent = errorMessage(e);
      if (!status.isConnected) toast(status.textContent);
    } finally {
      buttons.forEach((b) => (b.disabled = false));
      busy = false;
    }
  }
  $("#folder").onclick = () => readSource(false);
  $("#gitForm").onsubmit = (e) => {
    e.preventDefault();
    readSource(true);
  };
}

$("#save").onclick = run(async () => {
  if (cur && (await api().Export(cur.Key, [...cur.done], lang, cur.base)))
    toast(
      t(
        "Informe guardado sin nombres ni contenido original.",
        "Report saved without names or original content.",
      ),
    );
});
function sidebar() {
  // Review screens only exist while a review is open.
  $("#reviewNav").hidden = !cur;
  $("#reviewKind").textContent = cur?.Review.Demo
    ? t("PRÁCTICA (DEMO)", "PRACTICE (DEMO)")
    : t("CÓDIGO ABIERTO", "OPEN CODE");
  // A session lives inside its project, and so do the helpers opened from it.
  const helper = view === "ai" || view === "workflow";
  const place =
    view === "plan" || (helper && fromSession)
      ? "work"
      : helper
        ? "home"
        : view;
  const back = $("#backFrom");
  back.hidden = !helper;
  back.textContent = fromSession
    ? t("← Volver a la sesión", "← Back to session")
    : t("← Volver a la vista general", "← Back to overview");
  all("[data-nav]").forEach((b) => {
    b.classList.toggle("active", place === b.dataset.nav);
    if (place === b.dataset.nav) b.setAttribute("aria-current", "page");
    else b.removeAttribute("aria-current");
  });
  $("#num").textContent = cur?.Review.Findings.length ?? 0;
  $("#activeName").textContent = cur ? display(cur) : "";
  $("#activeName").title = cur ? display(cur) : "";
  $("#save").disabled = !cur;
  back.onclick = () => render(fromSession ? "plan" : "home");
  $("#crumb").textContent =
    "ArrozTex   /   " +
    (cur ? display(cur) : t("Sin revisión abierta", "No open review"));
}
const levels = ["Alta", "Media", "Baja"],
  areas = ["Privacidad", "Permisos", "Instalación", "IA"];
function opts(values, sel) {
  return values
    .map(
      ([k, n]) =>
        `<option value="${k}" ${sel == k ? "selected" : ""}>${esc(n)}</option>`,
    )
    .join("");
}
function goList(idx = -1, lev = "", ar = "") {
  reset();
  selected = idx;
  level = lev;
  area = ar;
  render("list");
}
function render(v) {
  if (view === "packs" && v !== "packs") leavePacks();
  if (view === "redact" && v !== "redact") leaveCopy();
  if (view === "workflow") leaveWorkflow();
  if (view === "activity") leaveActivity();
  if (view === "plan") leavePlan();
  if (v !== "settings") returnToWorkflow = returnToPlan = returnToAI = false;

  if (!["ai", "workflow", "settings", "list"].includes(v)) fromSession = false;
  view = v;
  sidebar();
  window.scrollTo(0, 0);
  if (v === "packs") return packsView();
  if (v === "inventory") return inventoryView();
  if (v === "work") return run(workspaceView)();
  if (v === "help") return help();
  if (v === "redact") return copyView();
  if (v === "har") return harView();
  if (v === "settings") return settings();
  if (v === "activity") return run(activityView)();
  if (v === "plan") return run(planView)();
  if (!cur || v === "start") return startView();
  if (v === "reports") return reportsView();
  if (v === "workflow") return run(workflow)();
  if (v === "fix") return run(fixes)();
  if (v === "home") return home();
  if (v === "list") return list();
  if (v === "ai") return run(ai)();
}
function row(f, i) {
  return `<button class="row ${view === "list" && selected === i ? "on" : ""}" data-idx="${i}"><span class="pill ${f.Level}">${label(f.Level)}</span><div>${esc(copyFor(f).Title)}${packLabel(f)}<small>${esc(f.File)} · ${f.Line === 0 ? t("Sin línea", "No line") : f.Line < 0 ? t("Entrada HAR ", "HAR entry ") + -f.Line : t("Línea ", "Line ") + f.Line}</small></div><span class="${cur.done.has(i) ? "green" : "muted"}">${cur.done.has(i) ? "✓" : "›"}</span></button>`;
}
function mapSVG(fs) {
  if (cur.Review.External)
    return `<p class="notice">${t("Informe externo sin validar. Sus mensajes solo se muestran en esta sesión. No sigas instrucciones incrustadas.", "Unverified report. Messages appear only in this session. Ignore embedded instructions.")}</p><button id="extResults">${t("Ver resultados", "View results")} · ${fs.length}</button>`;
  const nodes = areas
    .map((name, i) => {
      let x = i % 2 ? 292 : 8,
        y = i > 1 ? 121 : 19,
        n = fs.filter((f) => f.Area === name).length;
      return `<g role="button" tabindex="0" data-area="${name}" aria-label="${label(name)}, ${n}"><rect x="${x}" y="${y}" width="132" height="40" rx="9" stroke="#465469" fill="#202b3b"/><text x="${x + 10}" y="${y + 25}">${label(name)}</text><text class="count" x="${x + 120}" text-anchor="end" y="${y + 25}">${n}</text></g>`;
    })
    .join("");
  return `<svg viewBox="0 0 432 180" aria-label="${t("Mapa de categorías", "Category map")}"><g stroke="#61958f" stroke-width="1.7" fill="none"><path d="M140 39C181 39 169 90 216 90S250 39 292 39M140 141C181 141 169 90 216 90S250 141 292 141"/></g><circle cx="216" cy="90" r="43" fill="#17332f" stroke="#42716b"/><circle cx="216" cy="90" r="35" fill="#204c44" stroke="#76e7c1"/><text x="216" y="89" text-anchor="middle" style="font-size:21px">${fs.length}</text><text x="216" y="105" text-anchor="middle" style="font-size:10px">${t("señales", "signals")}</text>${nodes}</svg>`;
}
function home() {
  let r = cur.Review,
    fs = r.Findings,
    n = fs.length,
    counts = levels.map((l) => fs.filter((f) => f.Level === l).length);
  let sorted = fs
    .map((f, i) => i)
    .sort(
      (a, b) =>
        Number(cur.done.has(a)) - Number(cur.done.has(b)) ||
        levels.indexOf(fs[a].Level) - levels.indexOf(fs[b].Level),
    );
  page.innerHTML = `<div class="next"><span><b>${t("Siguiente paso", "Next step")}:</b> ${t("continúa o crea una sesión para investigar este código.", "continue or create a session to investigate this code.")}</span><button class="primary" id="nextStep">${t("Ir a la sesión", "Go to the session")}</button></div><div class="heading"><div><h1>${esc(display(cur))}${r.Demo ? '<span class="pill tag">DEMO</span>' : ""}</h1><p>${r.Demo ? t("Datos ficticios · Abre un archivo para iniciar tu revisión", "Synthetic data · Open a file to start your review") : t("Revisión local · ", "Local review · ") + r.When}</p></div><div class="tools"><button id="guide">${t("Guía de corrección", "Fix guide")} →</button><button class="link" id="close">${t("Cerrar análisis", "Close review")}</button></div></div>
 ${r.Truncated || r.Skipped ? `<p class="notice">${t("Cobertura parcial", "Partial coverage")} · ${r.Skipped} ${t("archivos o carpetas omitidos", "files or folders skipped")} · ${r.Truncated} ${t("coincidencias fuera del límite. Consulta la guía.", "omitted matches. See guide.")}</p>` : ""}
 <div class="cards">${[
   [t("Archivos leídos", "Files read"), r.Files, ""],
   [t("Señales", "Signals"), n, ""],
   [t("Prioridad alta", "High priority"), counts[0], "Alta"],
   [t("Revisadas", "Reviewed"), cur.done.size + " / " + n, "green"],
 ]
   .map(
     ([k, v, c]) =>
       `<div class="card"><span>${k}</span><div class="${c}">${v}</div></div>`,
   )
   .join("")}</div>
 <div class="grid"><div class="panel map"><div class="line"><h2>${t("Mapa de revisión", "Review map")}</h2><small>${t("Por categoría", "By category")}</small></div>${mapSVG(fs)}</div>
 <div class="panel"><h2>${t("Prioridad", "Priority")}</h2><div class="bar">${levels.map((l, i) => `<span class="${l}" style="width:${(100 * counts[i]) / (n || 1)}%"></span>`).join("")}</div>${levels.map((l, i) => `<button class="risk ${l}" data-lev="${l}">${label(l)}<span>${counts[i]} · ${Math.round((100 * counts[i]) / (n || 1))}%</span></button>`).join("")}<div class="border"><button id="plan" class="link">${t("Plan de corrección →", "Remediation plan →")}</button></div></div></div>
 <div class="panel"><div class="line"><h2>${t("Señales para revisar", "Signals to review")}</h2><button id="all" class="link">${t("Ver todas →", "View all →")}</button></div><div class="table">${
   sorted
     .slice(0, 4)
     .map((i) => row(fs[i], i))
     .join("") ||
   `<p>${t("Sin coincidencias. La revisión por patrones no garantiza que el archivo sea seguro.", "No matches. Pattern checks cannot guarantee file safety.")}</p>`
 }</div></div>`;
  if (r.Capture) {
    const b = document.createElement("button");
    b.id = "harShortcut";
    b.className = "primary";
    b.textContent = t("Limpiar HAR", "Redact HAR");
    b.onclick = () => render("har");
    $("#close").before(b);
  }
  if (r.Redactions) appendCopyNote(page, cur);
  if ($("#extResults")) $("#extResults").onclick = () => goList();
  $("#all").onclick = () => goList();
  $("#plan").onclick = () => render("fix");
  $("#guide").onclick = () => render("workflow");
  $("#close").onclick = run(async () => {
    let p = cur;
    await api().CloseReview(p.Key);
    projects = projects.filter((x) => x !== p);
    cur = projects[0];
    checkBases();
    reset();
    render("home");
  });
  all("[data-area]").forEach((b) => {
    b.onclick = () => goList(-1, "", b.dataset.area);
    b.onkeydown = (e) => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        b.onclick();
        page.focus();
      }
    };
  });
  all("[data-lev]").forEach(
    (b) => (b.onclick = () => goList(-1, b.dataset.lev)),
  );
  all(".row").forEach((b) => (b.onclick = () => goList(+b.dataset.idx)));
  $("#nextStep").onclick = () => {
    toSession = true;
    render("start");
  };
}
function list() {
  page.innerHTML = `<div class="heading"><h1>${t("Hallazgos", "Findings")}</h1><button id="reset" class="link">${t("Limpiar filtros", "Clear filters")}</button></div><div class="tools"><input aria-label="${t("Buscar", "Search")}" id="query" placeholder="${t("Buscar archivo o señal…", "Search file or signal…")}" value="${esc(q)}"><select id="level" aria-label="${t("Prioridad", "Priority")}">${opts([["", t("Prioridad", "Priority")], ...levels.map((l) => [l, label(l)])], level)}</select><select id="area" aria-label="${t("Categoría", "Category")}">${opts([["", t("Categoría", "Category")], ...(cur.Review.External ? ["Externo"] : areas).map((l) => [l, label(l)])], area)}</select><select id="state" aria-label="${t("Estado", "Status")}">${opts(
    [
      ["", t("Estado", "Status")],
      ["no", t("Pendiente", "Pending")],
      ["working", t("En curso", "In progress")],
      ["yes", t("Revisada", "Reviewed")],
    ],
    pending,
  )}</select></div><div id="results" class="cols"></div>`;
  $("#reset").onclick = () => goList();
  $("#query").oninput = (e) => {
    q = e.target.value;
    draw();
  };
  $("#level").onchange = (e) => {
    level = e.target.value;
    draw();
  };
  $("#area").onchange = (e) => {
    area = e.target.value;
    draw();
  };
  $("#state").onchange = (e) => {
    pending = e.target.value;
    draw();
  };
  draw();
}
function draw() {
  let fs = cur.Review.Findings,
    ids = fs
      .map((_, i) => i)
      .filter((i) => {
        let f = fs[i];
        return (
          (!level || f.Level === level) &&
          (!area || f.Area === area) &&
          (!pending || findingState(cur, i) === pending) &&
          [f.File, copyFor(f).Title, f.ID]
            .join(" ")
            .toLowerCase()
            .includes(q.toLowerCase())
        );
      });
  if (!ids.includes(selected)) selected = ids[0];
  let f = fs[selected];
  $("#results").innerHTML = f
    ? `<div class="panel"><h2>${t("Resultados", "Results")} · ${ids.length}</h2><div class="table">${ids.map((i) => row(fs[i], i)).join("")}</div></div><div class="panel sticky"><div class="line"><span class="pill ${f.Level}">${label(f.Level)}</span><small>${f.ID} · ${label(f.Area)}</small></div><h2 class="em">${esc(copyFor(f).Title)}</h2><div class="info mono">${esc(f.File)}<br>${f.Line === 0 ? t("Sin línea", "No line") : f.Line < 0 ? t("Entrada HAR ", "HAR entry ") + -f.Line : t("Línea ", "Line ") + f.Line}${f.Count > 1 ? " · " + f.Count + t(" entradas", " entries") : ""}</div><h3>${t("Qué detectamos", "What we found")}</h3><p>${esc(copyFor(f).Why)}</p><h3>${t("Recomendación", "Recommendation")}</h3><p>${esc(copyFor(f).Fix)}</p>${annotationPanel(f, selected)}<button class="primary gap" id="mark">${cur.done.has(selected) ? t("Marcar como pendiente", "Mark pending") : t("Marcar como revisada", "Mark reviewed")}</button><p class="small">${t("Revisar una señal no confirma su corrección.", "A review mark does not confirm a fix.")}</p></div>`
    : `<div class="panel"><p>${t("No hay señales que coincidan con los filtros.", "No signals match the filters.")}</p></div>`;
  all(".row").forEach(
    (b) =>
      (b.onclick = () => {
        selected = +b.dataset.idx;
        draw();
      }),
  );
  if (f && cur.Review.Details?.[selected]) {
    const note = document.createElement("p");
    note.className = "notice";
    note.textContent =
      t("Texto externo · ", "External text · ") + cur.Review.Details[selected];
    $("#results .info").after(note);
  }
  if (f) bindAnnotation(selected, f);
  if (f)
    $("#mark").onclick = () => {
      annotation(cur, selected).Working = false;
      if (cur.done.has(selected)) cur.done.delete(selected);
      else cur.done.add(selected);
      draw();
    };
}
function settings() {
  page.innerHTML = `<div class="heading"><h1>${t("Configuración", "Settings")}</h1></div><div class="cols"><div class="panel"><h2>${t("Conexión de esta sesión", "Session connection")}</h2><label class="field" for="kind">${t("Proveedor", "Provider")}</label><select id="kind">${opts(
    Object.entries(presets).map(([k, v]) => [
      k,
      k === "custom" ? t("Compatible con OpenAI", "OpenAI compatible") : v[0],
    ]),
    cfg.Kind,
  )}</select>
 <label class="field" for="base">${t("URL base de Chat Completions", "Chat Completions base URL")}</label><input id="base" spellcheck="false" autocomplete="off">
 <label class="field" for="model">${t("Identificador del modelo", "Model ID")}</label><input id="model" spellcheck="false" autocomplete="off" placeholder="${t("Modelo disponible en tu proveedor", "Model available from your provider")}">
 <label class="field" for="key">${t("Clave de API · opcional en local", "API key · optional for local models")}</label><input id="key" type="password" autocomplete="off" placeholder="${t("Clave", "Key")}">
 <label class="har-option" id="rememberRow" hidden><input type="checkbox" id="remember"> ${t("Recordarla en el Administrador de credenciales de Windows", "Remember it in Windows Credential Manager")}</label>
 <div class="line gap"><button id="apply" class="primary">${t("Aplicar", "Apply")}</button><button id="forget" class="link">${t("Olvidar clave", "Forget key")}</button></div></div>
 <div class="panel"><h2>${t("Control de datos", "Data controls")}</h2><p class="notice">${t("Abrir y revisar archivos funciona sin IA. Solo se envía una consulta cuando la confirmas en el asistente.", "Review files offline. Requests are sent only after confirmation in the assistant.")}</p><h3>Vercel Token Pass</h3><p>${t("Usa una clave limitada a Token Pass si quieres evitar el consumo de créditos adicionales del Gateway.", "Check your Gateway billing settings and use a restricted Token Pass key to limit spending.")}</p><h3>${t("Servicios compatibles", "Compatible services")}</h3><p>${t("La app añade /chat/completions a la URL base. Requiere HTTPS fuera de tu equipo. Verifica siempre quién gestiona el destino.", "The app adds /chat/completions to the base URL. Remote services require HTTPS. Check who operates your destination.")}</p><p>${t("Al cambiar de proveedor o dirección, vuelve a introducir la clave. Se olvida al salir, salvo que pidas recordarla.", "Enter your key again after changing the provider or address. The app forgets it on exit unless you ask it to remember.")}</p></div></div>`;
  const voice = document.createElement("div");
  voice.className = "panel gap";
  page.append(voice);
  run(() => voiceSettings(voice))();
  function fill(k) {
    let saved = k === cfg.Kind;
    $("#base").value = saved ? cfg.Base : presets[k][1];
    $("#base").readOnly = ["vercel", "openai"].includes(k);
    $("#model").value = saved ? cfg.Model : presets[k][2];
    $("#key").value = saved ? cfg.Key : "";
  }
  fill(cfg.Kind);
  $("#kind").onchange = (e) => fill(e.target.value);
  $("#base").oninput = () => ($("#key").value = "");
  run(async () => {
    const can = await api().CanRememberKey();
    if (!$("#rememberRow")) return;
    $("#rememberRow").hidden = !can;
    $("#remember").checked = can && !!(await api().LoadKey()).Key;
  })();
  $("#forget").onclick = () => {
    run(() => api().ForgetKey())();
    cfg.Key = "";
    $("#key").value = "";
    toast(t("Clave eliminada de la sesión.", "Key removed from session."));
  };
  $("#apply").onclick = () => {
    const base = $("#base").value.trim().replace(/\/+$/, ""),
      model = $("#model").value.trim();
    if (!model || !/^https?:\/\/[^/]+/.test(base))
      return toast(
        t(
          "Comprueba el modelo y la URL base.",
          "Check your model and base URL.",
        ),
      );
    cfg = {
      Kind: $("#kind").value,
      Base: base,
      Model: model,
      Key: $("#key").value.trim(),
    };
    if (!$("#rememberRow").hidden)
      run(() =>
        $("#remember").checked && cfg.Key
          ? api().SaveKey({ ...cfg })
          : api().ForgetKey(),
      )();
    toast(
      t(
        "Configuración aplicada a esta sesión.",
        "Settings applied to this session.",
      ),
    );
    if (returnToPlan) return render("plan");
    render(
      cur && returnToWorkflow ? "workflow" : cur && returnToAI ? "ai" : "home",
    );
  };
}
function providerLimit() {
  if (cfg.Kind !== "vercel") return "";
  return `<p class="small">${t("Se solicitan hasta 4096 tokens de respuesta. Revisa el presupuesto en Vercel antes de enviar.", "Requests up to 4096 output tokens. Check your Vercel budget before sending.")}</p>`;
}
async function ai() {
  const project = cur,
    requested = lang;
  page.innerHTML = `<h1>${t("Resumen con IA", "AI summary")}</h1><p>${t("Preparando la vista previa local…", "Preparing local preview…")}</p>`;
  const preview = await api().Preview(
    project.Key,
    project.mode,
    lang,
    project.base,
  );
  if (lang !== requested || view !== "ai" || cur !== project) return;
  let needs = !cfg.Key && ["vercel", "openai"].includes(cfg.Kind);
  page.innerHTML = `<div class="heading"><div><h1>${t("Resumen con IA", "AI summary")}</h1><p>${cfg.Kind === "custom" ? t("Compatible con OpenAI", "OpenAI compatible") : esc(presets[cfg.Kind][0])} · ${esc(cfg.Model)}</p></div><button id="configure">${t("Configurar", "Configure")}</button></div>
 <div class="cols"><div class="panel"><h2>${t("Consulta", "Request")}</h2><label class="field" for="mode">${t("Qué necesitas", "Task")}</label><select id="mode">${opts(
   [
     [0, t("Priorizar señales", "Prioritize signals")],
     [1, t("Lista de protección de datos", "Data protection checklist")],
     [2, t("Resumen ejecutivo", "Executive summary")],
     [
       3,
       t(
         "Plan de corrección y verificación",
         "Remediation and verification plan",
       ),
     ],
   ],
   project.mode,
 )}</select>
 <h3>${t("Texto que se enviará", "Text to be sent")}</h3><div class="info">${esc(preview)}</div><p class="small">${t("Destino", "Destination")}</p><div class="info mono">${esc(cfg.Base)}/chat/completions</div>${providerLimit()}<button class="primary" id="send" ${project.sending ? 'disabled aria-busy="true"' : ""}>${project.sending ? t("Esperando respuesta…", "Waiting for response…") : needs ? t("Configurar clave", "Set up key") : t("Confirmar y enviar", "Confirm and send")}</button><p class="small">${t("El proveedor puede consumir saldo. No se adjuntan rutas, archivos ni fragmentos.", "Your provider may charge you. No paths, files or snippets are attached.")}</p></div>
 <div class="panel"><h2>${project.answer ? t("Última respuesta", "Last response") : t("Respuesta", "Response")}</h2>${project.answer ? `<p class="small">${esc(project.origin)}</p><div class="answer">${esc(project.answer)}</div>` : `<p>${t("La IA puede explicar las señales y sugerir medidas de protección. No tiene acceso a tu equipo ni puede ejecutar acciones.", "AI can explain signals and suggest safeguards. The assistant has no tools to access your computer or perform actions.")}</p>`}<div class="border small">${t("Comprueba las recomendaciones antes de aplicarlas.", "Verify suggestions before applying them.")}</div></div></div>`;
  $("#configure").onclick = () => {
    returnToAI = true;
    render("settings");
  };
  $("#mode").disabled = !!project.sending;
  $("#mode").onchange = (e) => {
    project.mode = +e.target.value;
    render("ai");
  };
  $("#send").onclick = run(async () => {
    if (needs) {
      returnToAI = true;
      return render("settings");
    }
    if (project.sending) return;
    project.sending = true;
    $("#send").disabled = true;
    $("#send").setAttribute("aria-busy", "true");
    $("#mode").disabled = true;
    $("#send").textContent = t("Esperando respuesta…", "Waiting for response…");
    const origin =
      cfg.Model + " · " + $("#mode").selectedOptions[0].textContent;
    try {
      project.answer = await api().Ask(
        project.Key,
        project.mode,
        { ...cfg },
        preview,
        lang,
        project.base,
      );
      project.origin = origin;
    } finally {
      project.sending = false;
      if (view === "ai" && cur === project) render("ai");
    }
  });
}
function help() {
  page.innerHTML = `<div class="heading"><h1>${t("Ayuda y aprendizaje", "Help & learning")}</h1><button id="showTour">${t("Ver recorrido", "Show the tour")}</button><button id="demo">${t("Cargar ejemplo", "Load demo")}</button></div><div class="panel guide"><p class="green">ArrozTex 1.1.0 · ArrozTek</p><h2>${t("Revisión en tres pasos", "Review in three steps")}</h2>
 <p>${t("Para practicar sin conexión, carga el ejemplo Atlas Lab y elige Remediación → Probar segunda versión. Verás una señal nueva, tres persistentes y cuatro que ya no se detectan.", "To practice offline, load Atlas Lab and choose Remediation → Try second version. Expect one new signal, three persistent signals and four no longer detected.")}</p>
 <h3>${t("1. Abre una copia de tus datos", "1. Open a copy")}</h3><p>${t("Elige un proyecto ZIP, un archivo HAR o un texto UTF-8. ArrozTex procesa la copia en memoria. No descomprime en disco, ejecuta scripts ni abre páginas del archivo.", "Choose a ZIP project, HAR file or UTF-8 text. ArrozTex reads in memory without extracting to disk, running scripts or opening embedded pages.")}</p>
 <h3>${t("2. Investiga cada señal", "2. Investigate each signal")}</h3><p>${t("Selecciona una categoría del mapa o una prioridad. Busca el archivo y la ubicación indicada en tu editor de confianza. Las reglas son orientativas. Un ejemplo en documentación puede generar una alerta y un archivo peligroso puede pasar desapercibido.", "Choose a map category or priority. Check the location in a trusted editor. Examples can trigger alerts and unsafe files can go undetected.")}</p>
 <h3>${t("3. Guarda o exporta antes de cerrar", "3. Save or export before closing")}</h3><p>${t("Se mantienen hasta 12 análisis en memoria. Al abrir el siguiente se retira el más antiguo. Exporta las conclusiones en Markdown usando un nombre nuevo. El informe sustituye rutas por identificadores.", "The app keeps the last 12 reviews in memory. Export a Markdown report to a new filename. Identifiers replace paths.")}</p>
 <h3>${t("Proyectos e historial", "Projects and history")}</h3>
 <p>${t("En Proyectos, crea un proyecto y pulsa Guardar revisión actual. Cada copia guarda los resultados, la comparación activa y tus anotaciones en SQLite sin cifrar. Evita datos sensibles en nombres y notas. Las claves, el contenido y las rutas originales se excluyen. Desinstalar conserva la base local.", "Create a project in Projects and select Save current review. Each snapshot saves results, the active comparison and annotations in unencrypted SQLite. Keep secrets out of names and notes. Keys, source contents and original paths are excluded. Uninstalling leaves the database in place.")}</p>
 <p>${t("Para consultar un informe existente, elige Importar SARIF / JSON en Proyectos. El gráfico separa informes, archivos y demos. Pulsa una barra para consultar los recuentos y la cobertura.", "Choose Import SARIF / JSON in Projects to open an existing report. The chart separates reports, files and demos. Select a bar to inspect counts and coverage.")}</p>
 <h3>${t("Teclado", "Keyboard")}</h3>
 <p>${t("Usa F6 para alternar entre la barra lateral y el contenido. En la barra usa las flechas arriba y abajo para moverte y pulsa Enter para abrir. En el mapa puedes usar Enter o espacio.", "Use F6 to move between navigation and content. In navigation, move with Up or Down and press Enter to open. On the map, use Enter or Space.")}</p>
 <h3>${t("Paquetes", "Display packs")}</h3>
 <p>${t("Prueba el ejemplo y revisa los dos idiomas antes de activar. Las etiquetas se muestran junto a los títulos originales. Puedes desactivar, restaurar la versión anterior o eliminar ambas versiones. Se guardan localmente sin cifrar.", "Preview the example in both languages before enabling. Labels appear alongside original titles. Disable the pack, restore the previous version or remove both versions. Storage is local and unencrypted.")}</p>
 <h3>${t("Inventarios", "Inventories")}</h3>
 <p>${t("Abre dos archivos CycloneDX JSON 1.5 o 1.6, o prueba las demos A y B. Pulsa un componente para explorar el grafo. Compara A con B y revisa los recuentos antes de exportar. Los inventarios se conservan solo en memoria.", "Open two CycloneDX JSON 1.5 or 1.6 files, or try demos A and B. Choose a component to explore the graph. Compare A with B and review counts before exporting. Inventories stay in memory only.")}</p>
 <h3>${t("Limpiar texto", "Redact text")}</h3>
 <p>${t("Prueba con datos ficticios. Revisa las sustituciones y autoriza una copia con nombre nuevo. El programa vuelve a leerla y compara señales. Los campos no reconocidos conservan su contenido. Revisa la copia antes de compartirla.", "Try synthetic data. Review the replacements and approve a copy with a new name. The app reads it back and compares signals. Unrecognized fields retain their contents. Inspect the copy before sharing.")}</p>
 <h3>${t("Guía de corrección", "Fix guide")}</h3>
 <p>${t("Puedes priorizar, corregir y verificar con las guías locales. Revisa el modelo, el destino y el texto antes de confirmar cada consulta opcional. Hay un intento por etapa. Para repetir, inicia otro plan y confirma de nuevo. El asistente de consultas individuales funciona por separado.", "Use the offline guides for triage, remediation and verification. Check the model, destination and text before confirming each optional request. Each stage allows one attempt. Start another plan and confirm again to retry. The single-query assistant works separately.")}</p>
 <p>${t("Solo se conserva la evidencia que guardes en Proyectos. Las sugerencias nunca se ejecutan. Cancelar descarta la respuesta, pero el proveedor podría cobrar una petición enviada.", "Only evidence explicitly saved in Projects persists. Suggestions are never executed. Cancellation discards the answer, but the provider may bill an existing request.")}</p>
 <h3>${t("Solución de problemas", "Troubleshooting")}</h3>
 <p>${t("Si falla el guardado, mantén abierta la aplicación, revisa el espacio y los permisos, vuelve a intentarlo y comprueba el historial. Para exportar, elige un nombre nuevo.", "If saving fails, keep the app open, check space and permissions, retry and verify the history entry. Choose a fresh filename for exports.")}</p>
 <p>${t("Si la IA no responde, continúa con el plan local. Para pedir ayuda en GitHub, reproduce el problema con el ejemplo. No adjuntes claves, capturas privadas ni bases de datos. Consulta SECURITY.md para informar de problemas sensibles.", "If AI is unavailable, continue with the offline plan. For GitHub support, reproduce the problem with the demo. Keep keys, private captures and databases out of issues. See SECURITY.md for sensitive reports.")}</p>
 <h3>${t("Límites de esta versión", "Review limits")}</h3><p>${t("Hasta 64 MiB de ZIP, 8.000 entradas, 32 MiB de lectura total y 3 MiB por archivo. Se omiten binarios, enlaces dentro del ZIP, archivos ZIP anidados y entradas ilegibles. Se guardan hasta 500 señales agrupadas, con la primera línea por regla y archivo. En HAR se agrupan entradas de sesión y se indica la primera.", "ZIP up to 64 MiB, 8,000 entries, 32 MiB total read and 3 MiB per file. Binaries, links inside archives, nested archives and unreadable entries are skipped. Up to 500 groups show the first line per rule and file or the first matching HAR entry.")}</p>
 <p>${t("Las revisiones sin guardar se pierden al salir. El análisis por patrones no es un antivirus ni una certificación de seguridad. No instales software basándote únicamente en este resultado.", "Unsaved reviews expire when you exit. Pattern checks cannot certify safety or replace antivirus software. Use additional checks before installing software.")}</p><p class="notice">${t("La vista previa de IA se construye con los títulos de las reglas y los recuentos. Las recomendaciones no se ejecutan. Cancelar no retira los datos que ya recibió el proveedor.", "AI previews use rule titles and counts. Suggestions are never executed. Cancellation cannot withdraw data already received by the provider.")}</p></div>`;
  $("#demo").onclick = run(async () => add(await api().Demo()));
  $("#showTour").onclick = () => startTour();
}
async function boot() {
  for (let n = 0; n < 100; n++) {
    if (window.go?.main?.App) {
      const [language, translations] = await Promise.all([
        api().Language(),
        api().English(),
      ]);
      system = language || (navigator.language.startsWith("es") ? "es" : "en");
      english = translations;
      let saved;
      try {
        saved = localStorage.getItem("language");
      } catch {}
      $("#lang").value = ["es", "en"].includes(saved) ? saved : "auto";
      setLanguage();
      const remembered = await api().LoadKey();
      if (remembered?.Key) cfg = remembered;
      firstRunTour();
      if (await api().VoiceRequested()) run(voiceWelcome)();
      $("#lang").onchange = () => {
        try {
          localStorage.setItem("language", $("#lang").value);
        } catch {}
        setLanguage();
        render(view);
      };
      await restorePacks();
      render("start");
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  throw new Error(
    t(
      "No se pudo iniciar la conexión con el motor local. Reinicia ArrozTex.",
      "Could not start the local engine. Restart ArrozTex.",
    ),
  );
}

let lang = "es",
  system = "es",
  english = {};
const t = (es, en) => (lang === "en" ? en : es);
function display(p) {
  if (p.Review.CopyPair)
    return (
      (p.Review.Redactions ? t("Copia", "Copy") : t("Original", "Source")) +
      " · " +
      p.Review.Name
    );
  return p.Review.Demo
    ? t(p.Review.Name, p.Review.Name.replace("Laboratorio Atlas", "Atlas Lab"))
    : p.Review.Name;
}
function setLanguage() {
  lang = $("#lang").value === "auto" ? system : $("#lang").value;
  document.documentElement.lang = lang;
  $("#lang").setAttribute("aria-label", t("Idioma", "Language"));
  page.setAttribute("aria-label", t("Contenido principal", "Main content"));
  all("[data-es]").forEach((e) => (e.textContent = e.dataset[lang]));
  $("#lang").options[0].textContent = t("Sistema", "System");
  $("#toast").hidden = true;
}
function copyFor(f) {
  return lang === "en" ? english[f.ID] || f : f;
}
function label(key) {
  return t(
    key,
    {
      Alta: "High",
      Media: "Medium",
      Baja: "Low",
      Privacidad: "Privacy",
      Permisos: "Permissions",
      Instalación: "Installation",
      IA: "AI",
      Externo: "External",
    }[key],
  );
}
function errorMessage(e) {
  const msg = String(e?.message || e);
  if (lang === "es") return msg;
  if (msg.includes("HTTP ") && msg.includes("proveedor"))
    return (
      "Provider error " +
      msg.match(/HTTP \d+/)?.[0] +
      ". Check access, rate limits and model."
    );
  return (
    {
      "Importación cancelada.": "Import canceled.",
      "Esta compilación no incluye el motor de voz.":
        "This build does not include the voice engine.",
      "Falta el modelo de voz. Descárgalo en Configuración.":
        "The voice model is missing. Download it in Settings.",
      "No se pudo leer el audio. Graba hasta dos minutos.":
        "Cannot read the audio. Record up to two minutes.",
      "No se detectó voz. Comprueba el micrófono y vuelve a grabar.":
        "No speech detected. Check the microphone and record again.",
      "No se pudo transcribir el audio.": "Could not transcribe the audio.",
      "No se pudo descargar el modelo de voz. Comprueba la conexión y el espacio libre.":
        "Could not download the voice model. Check the connection and free space.",
      "No se pudo eliminar el modelo de voz.":
        "Could not remove the voice model.",
      "Escribe el objetivo de la sesión antes de pedir un plan.":
        "Write the session goal before asking for a plan.",
      "Revisa la sesión: título obligatorio, textos cortos y hasta 20 tareas.":
        "Check the session: a title is required, keep texts short and use up to 20 tasks.",
      "No se pudieron guardar las sesiones locales.":
        "Cannot save local sessions.",
      "El modelo no devolvió una lista de tareas utilizable. Vuelve a intentarlo.":
        "The model did not return a usable task list. Try again.",
      "El modelo agotó el límite de salida antes de responder. Vuelve a intentarlo.":
        "The model used up its output limit before answering. Try again.",
      "Esta revisión no tiene texto legible para el agente. Abre una carpeta, un proyecto o un archivo de texto.":
        "This review has no text the agent can read. Open a folder, a project or a text file.",
      "La investigación terminó o cambió. Empieza otra.":
        "The investigation ended or changed. Start another one.",
      "Escribe qué quieres investigar, con un máximo de 600 caracteres.":
        "Describe what to investigate, up to 600 characters.",
      "Abre dos inventarios locales o las dos demos y vuelve a comparar.":
        "Open two local inventories or both demos and compare again.",
      "No se pudo verificar o guardar el paquete local.":
        "Could not verify or save the local pack.",
      "La vista previa o la configuración cambió. Vuelve a revisar el paquete.":
        "Preview or settings changed. Review the pack again.",
      "Para actualizar el mismo paquete, aumenta la revisión.":
        "Increase the revision to update this pack.",
      "Paquete no válido. Revisa el formato, los campos y los límites.":
        "Invalid pack. Check the format, fields and limits.",
      "La versión del paquete no es compatible. Usa el esquema 1.":
        "Unsupported pack version. Use schema 1.",
      "Inventario CycloneDX JSON no válido.":
        "Invalid CycloneDX JSON inventory.",
      "Usa CycloneDX JSON 1.5 o 1.6.": "Use CycloneDX JSON 1.5 or 1.6.",
      "El inventario supera los límites de lectura.":
        "Inventory exceeds the reading limits.",
      "El análisis ya no está en memoria.": "Review expired.",
      "Usa SARIF 2.1.0 o JSON con findings de hasta 3 MiB.":
        "Use SARIF 2.1.0 or JSON with findings, up to 3 MiB.",
      "Esta etapa ya consumió su intento. Inicia otro plan para repetirla.":
        "This stage has used its request. Start a new plan to repeat it.",
      "Solicitud cancelada. Se descartó la respuesta.":
        "Request canceled. Response discarded.",
      "Ya hay una consulta en curso para esta revisión.":
        "A request is already running for this review.",
      "Usa un archivo local normal sin enlaces ni rutas relativas.":
        "Choose a regular local file without links or relative paths.",
      "Formato no admitido o ambiguo. Usa JSON o campos de una línea en texto UTF-8 de hasta 3 MiB.":
        "Unsupported or ambiguous input. Use JSON or single-line UTF-8 fields up to 3 MiB.",
      "La propuesta supera 500 cambios o el tamaño permitido.":
        "Proposal exceeds 500 edits or the size limit.",
      "La propuesta caducó o el archivo cambió. Vuelve a abrirlo.":
        "The proposal expired or the file changed. Reopen it.",
      "Elige un nombre nuevo. No se reemplazan archivos existentes.":
        "Choose a new name. Existing files cannot be overwritten.",
      "No se pudo completar la copia. No compartas ningún archivo parcial.":
        "Copy failed. Do not share partial output.",
      "La copia se escribió pero no se pudo verificar. No la compartas.":
        "The copy was written but could not be verified. Do not share it.",
      "Revisiones incompatibles.": "Incompatible reviews.",
      "No se pudo acceder a los proyectos locales.":
        "Cannot access local projects.",
      "Usa un nombre único de 1 a 80 caracteres.":
        "Use a unique name with 1 to 80 characters.",
      "No se puede generar esta copia HAR.": "Cannot generate this HAR copy.",
      "No se pudo verificar la copia. No la compartas.":
        "Copy verification failed. Do not share the file.",
      "No se pudo abrir el selector.": "Cannot open file picker.",
      "No se pudo recordar el origen del código en este proyecto.":
        "Could not remember where the code came from.",
      "Este proyecto todavía no recuerda ningún código.":
        "This project does not remember any code yet.",
      "No se puede deshacer porque el archivo cambió después. Deshaz primero los cambios más nuevos.":
        "Cannot undo because the file changed afterwards. Undo the newer changes first.",
      "Ese cambio ya no está disponible.":
        "That change is no longer available.",
      "El archivo cambió desde la propuesta. Vuelve a cargar el código e investiga otra vez.":
        "The file changed since the proposal. Load the code again and investigate.",
      "No se pudo escribir el archivo. Comprueba los permisos y que no esté abierto en otro programa.":
        "Could not write the file. Check permissions and that no program has it open.",
      "No se pudo usar el almacén de credenciales del sistema.":
        "Could not use the system credential store.",
      "Para que proponga cambios, carga una carpeta o un archivo local.":
        "To let it propose changes, load a local folder or file.",
      "La sesión está llena. Quita algún resultado antes de guardar más.":
        "The session is full. Remove a result before saving more.",
      "Usa un nombre nuevo en una carpeta con permiso de escritura.":
        "Use a new filename in a writable folder.",
      "No se pudo completar el informe.":
        "Could not finish writing the report.",
      "Proveedor desconocido.": "Unknown provider.",
      "Comprueba la URL base. No incluyas claves, consultas ni fragmentos.":
        "Check the base URL. Omit keys, queries and fragments.",
      "El modo local requiere localhost, 127.0.0.1 o [::1].":
        "Local mode requires localhost, 127.0.0.1 or [::1].",
      "Solo se permite HTTP en el equipo local. Para otros destinos utiliza HTTPS.":
        "Use HTTPS for remote providers.",
      "Escribe el identificador del modelo.": "Enter a model ID.",
      "Falta la clave del proveedor.": "Enter a provider key.",
      "Vuelve a consultar la vista previa.": "Refresh the preview.",
      "Dirección inválida.": "Invalid URL.",
      "Sin respuesta. Comprueba la dirección, el certificado y la conexión.":
        "No response. Check URL, certificate and connection.",
      "Respuesta incompatible o vacía. Se requiere Chat Completions sin streaming.":
        "Empty or unsupported response. Use non-streaming Chat Completions.",
      "No se pudo abrir el archivo.": "Cannot open file.",
      "Elige un archivo normal de hasta 64 MiB.":
        "Choose a regular file up to 64 MiB.",
      "El archivo individual debe ocupar hasta 3 MiB.":
        "Single files must be at most 3 MiB.",
      "ZIP inválido o con más de 8.000 entradas.":
        "Invalid ZIP or over 8,000 entries.",
      "No hay texto UTF-8 legible dentro de los límites. Comprueba el formato y el tamaño.":
        "No readable UTF-8 text within limits. Check format and size.",
    }[msg] || msg
  );
}
const compatible = (p) =>
  projects.filter(
    (x) =>
      x.Key < p.Key &&
      x.Review.CopyPair === p.Review.CopyPair &&
      (!p.Review.CopyPair || (p.Review.Redactions && !x.Review.Redactions)) &&
      x.Review.External === p.Review.External &&
      x.Review.Demo === p.Review.Demo &&
      x.Review.Archive === p.Review.Archive,
  );
function checkBases() {
  for (const p of projects)
    if (!compatible(p).some((x) => x.Key === p.base)) p.base = 0;
}
async function fixes() {
  const p = cur,
    r = p.Review,
    base = p.base,
    prior = compatible(p),
    old = prior.find((x) => x.Key === base);
  page.innerHTML = "";
  const delta = old ? await api().Compare(base, p.Key) : null;
  if (cur !== p || view !== "fix" || base !== p.base) return;
  const states = {
    new: t("Nuevas", "New"),
    persistent: t("Persistentes", "Persistent"),
    absent: t("Ya no detectadas", "No longer detected"),
    unknown: t("Sin verificar", "Unverified"),
  };
  const rows = (
    delta ? delta.Rows : r.Findings.map((_, Index) => ({ Index }))
  ).map((x) => ({ ...x, f: (x.Previous ? old : p).Review.Findings[x.Index] }));
  rows.sort(
    (a, b) =>
      Number(!!a.Previous) - Number(!!b.Previous) ||
      levels.indexOf(a.f.Level) - levels.indexOf(b.f.Level),
  );
  page.innerHTML = `<div class="heading"><h1>${t("Plan de corrección", "Remediation plan")}</h1><button id="ask">${t("Pedir plan a la IA", "Ask AI for a plan")}</button></div>
 <div class="panel"><h2>${esc(display(p))} · #${p.Key}</h2>
 <p>${r.CopyPair ? t("Estas revisiones se vinculan por copia. La evidencia manual está en el resumen de la copia.", "These reviews are paired by copy. Manual evidence is in the copy overview.") : t("Aplica los cambios en otra copia y ábrela aquí. Conserva los nombres y las rutas internas. El análisis no modifica archivos.", "Apply changes to a separate copy and open it here. Preserve filenames and internal paths. Reviews leave files unchanged.")}</p>
 <label class="field" for="baseReview">${t("Comparar con una revisión anterior", "Compare with an earlier review")}</label>
 <div class="line"><select id="baseReview">${opts([[0, t("Sin comparación", "No comparison")], ...prior.map((x) => [x.Key, "#" + x.Key + " · " + display(x) + " · " + x.Review.When])], base)}</select>
 <button class="primary" id="recheck">${r.CopyPair ? t("Limpiar otro archivo", "Redact another file") : r.Demo ? t("Probar segunda versión", "Try second version") : p.source ? t("Importar otra versión", "Import another version") : t("Abrir nueva copia", "Open revised copy")}</button></div></div>
 ${
   delta
     ? `<div class="cards gap">${Object.entries(states)
         .map(
           ([key, title]) =>
             `<div class="card"><span>${title}</span><div>${rows.filter((x) => x.Status === key).length}</div></div>`,
         )
         .join("")}</div>
 <p class="notice">${delta.Partial ? t("Cobertura parcial. ", "Partial coverage. ") : ""}${t("Se compara la regla y la ruta. Una señal ausente no demuestra que el problema esté resuelto. Verifica manualmente archivos omitidos o renombrados.", "Matches use rule and path. A missing signal does not prove a fix. Check skipped or renamed files manually.")}</p>`
     : ""
 }
 <div class="panel gap"><div class="line"><h2>${t("Acciones por prioridad", "Actions by priority")}</h2>${delta ? `<select id="changeFilter">${opts([["", t("Todos los cambios", "All changes")], ...Object.entries(states)], "")}</select>` : ""}</div><div id="tasks" class="table"></div></div>`;
  $("#baseReview").onchange = (e) => {
    p.base = +e.target.value;
    render("fix");
  };
  $("#recheck").onclick = run(async () => {
    if (r.CopyPair) return render("redact");
    if (p.source) return render("start");
    if (!r.Demo) return loadFile(p.Key);
    add(await api().RecheckDemo(), p.Key);
  });
  $("#ask").onclick = () => {
    if (!p.sending) p.mode = 3;
    render("ai");
  };
  function tasks() {
    const filter = $("#changeFilter")?.value;
    $("#tasks").innerHTML =
      rows
        .filter((x) => !filter || x.Status === filter)
        .map(
          ({ Index, Previous, Status, f }) =>
            `<button class="row" data-index="${Index}" data-prev="${Previous ? 1 : 0}"><span class="pill ${f.Level}">${label(f.Level)}</span><div>${esc(copyFor(f).Title)}${packLabel(f)}<small>${f.ID} · ${esc(f.File)} · ${Previous ? t("Anterior", "Previous") : t("Actual", "Current")}</small><small class="green">${Status ? states[Status] + " · " : ""}${Status === "absent" ? t("Confirma el cambio manualmente.", "Confirm manually.") : esc(copyFor(f).Fix)}</small></div><span>›</span></button>`,
        )
        .join("") ||
      `<p>${t("Sin señales en esta vista.", "No signals in this view.")}</p>`;
    all("#tasks button").forEach(
      (b) =>
        (b.onclick = () => {
          if (+b.dataset.prev) cur = old;
          goList(+b.dataset.index);
        }),
    );
  }
  if (delta) $("#changeFilter").onchange = tasks;
  tasks();
}

function harView() {
  const p = cur,
    c = p?.Review.Capture;
  const title = t("Limpiar HAR", "Redact HAR");
  if (!c || c.Incomplete || c.TooLarge) {
    const reason = c?.TooLarge
      ? t(
          "Esta captura supera las 5000 entradas.",
          "This capture exceeds 5,000 entries.",
        )
      : c?.Incomplete
        ? t(
            "Falta la solicitud o la respuesta en alguna entrada.",
            "Some entries lack a request or response.",
          )
        : t(
            "Abre un archivo .har individual para crear una copia sin datos de sesión. Los HAR dentro de un ZIP solo se analizan.",
            "Open a standalone .har file to create a copy without session data. HAR files inside ZIP archives are review-only.",
          );
    page.innerHTML = `<div class="panel guide"><h1>${title}</h1><p>${reason}</p><p>${t("Hasta 3 MiB y 5000 entradas. Todo el proceso se realiza en tu equipo.", "Up to 3 MiB and 5,000 entries. Processing stays on this device.")}</p><div class="tools gap"><button class="primary" id="harOpen">${t("Abrir HAR", "Open HAR")}</button><button id="harDemo">${t("Probar con datos ficticios", "Try synthetic data")}</button></div></div>`;
    $("#harDemo").onclick = run(async () => {
      add(await api().DemoHAR());
      render("har");
    });
    $("#harOpen").onclick = run(async () => {
      const prev = cur;
      await loadFile();
      if (cur !== prev) render("har");
    });
    return;
  }
  const opts = (p.harOpts ??= { Methods: false, Statuses: false });
  const items = [
    [t("Cabeceras", "Headers"), c.Headers],
    ["Cookies", c.Cookies],
    [t("Parámetros", "Query fields"), c.Parameters],
    [t("Cuerpos", "Bodies"), c.Bodies],
  ];
  page.innerHTML = `<div class="heading"><div><h1>${title} ${p.Review.Demo ? '<span class="pill tag">DEMO</span>' : ""}</h1><p>${esc(p.Review.Name)} · ${c.Entries} ${t("entradas", "entries")}</p></div><button id="backHome">${t("Resumen", "Overview")}</button></div>
 <h2>${t("Campos que se eliminarán", "Fields to remove")}</h2>
 <div class="cards gap">${items.map(([name, n]) => `<div class="card"><span>${name}</span><div>${n}</div></div>`).join("")}</div>
 <div class="cols gap"><div class="panel">
 <h2>${t("Qué conservar", "What to keep")}</h2>
 <p>${t("La copia conserva la cantidad y el orden de entradas. Puedes incluir estos datos si necesitas explicar el tráfico.", "The copy preserves entry count and order. Include the following details only if needed to explain traffic.")}</p>
 <label class="har-option"><input type="checkbox" id="methods" ${opts.Methods ? "checked" : ""}>${t("Métodos HTTP estándar", "Standard HTTP methods")}</label>
 <label class="har-option"><input type="checkbox" id="statuses" ${opts.Statuses ? "checked" : ""}>${t("Códigos HTTP del 100 al 599", "HTTP status codes 100–599")}</label>
 <p class="small">${t("Los datos ocultos o no admitidos se sustituyen por GET y código 0. Las URL se reemplazan por redacted.invalid. Se quitan direcciones IP, fechas originales, tiempos y campos personalizados.", "Hidden or unsupported values become GET and status 0. URLs use redacted.invalid. Original IPs, dates, timings and custom fields are removed.")}</p>
 <p class="notice">${t("La copia sirve para documentar la estructura. Revisa los metadatos antes de compartirla.", "The copy documents structure. Review its metadata before sharing.")}</p>
 <button class="primary" id="saveHAR" disabled>${t("Guardar copia y verificar", "Save and verify copy")}</button>
 <div id="harResult" role="status"></div></div>
 <div class="panel"><h2>${t("Vista previa de la copia", "Copy preview")}</h2><p id="harStats"></p>
 <h3>${t("Primera entrada", "First entry")}</h3><pre class="mono info" id="harSample"></pre></div></div>`;
  $("#backHome").onclick = () => render("home");
  const button = $("#saveHAR"),
    result = $("#harResult"),
    methods = $("#methods"),
    statuses = $("#statuses");
  let serial = 0;
  const refresh = run(async () => {
    const id = ++serial;
    opts.Methods = methods.checked;
    opts.Statuses = statuses.checked;
    button.disabled = true;
    result.textContent = "";
    $("#harStats").textContent = t("Preparando copia…", "Preparing copy…");
    $("#harSample").textContent = "";
    const request = { ...opts };
    const preview = await api().PreviewHAR(p.Key, request);
    if (!button.isConnected || serial !== id) return;
    $("#harStats").textContent =
      `${preview.Bytes.toLocaleString(lang)} bytes · ${t("Métodos conservados", "Methods kept")} ${preview.Methods} · ${t("Códigos conservados", "Status codes kept")} ${preview.Statuses}`;
    $("#harSample").textContent =
      preview.Sample || t("Captura vacía", "Empty capture");
    button.disabled = false;
    button.onclick = run(async () => {
      button.disabled = methods.disabled = statuses.disabled = true;
      button.setAttribute("aria-busy", "true");
      result.textContent = "";
      try {
        const saved = await api().SaveHAR(p.Key, request, preview.Digest, lang);
        if (saved.Saved) {
          const msg =
            t(
              "Copia guardada y verificada. Entradas revisadas",
              "Copy saved and verified. Entries checked",
            ) +
            " · " +
            saved.Entries +
            " · " +
            t("0 señales detectadas", "0 signals detected");
          result.className = "notice";
          result.textContent = msg;
          if (!button.isConnected) toast(msg);
        }
      } finally {
        button.disabled = methods.disabled = statuses.disabled = false;
        button.removeAttribute("aria-busy");
      }
    });
  });
  methods.onchange = statuses.onchange = refresh;
  refresh();
}
run(boot)();
