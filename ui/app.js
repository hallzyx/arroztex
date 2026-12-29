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
  home: "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z",
  list: "M3 6h2m4 0h12M3 12h2m4 0h12M3 18h2m4 0h12",
  ai: "M10 3Q10 11 2 12Q10 13 10 21Q11 13 18 12Q11 11 10 3ZM19 2v6M16 5h6",
  settings: "M3 7h6m4 0h8M3 17h10m4 0h4M9 4h4v6H9zM13 14h4v6h-4z",
  help: "M12 2a10 10 0 1 1-.01 0M9 9c0-5 8-4 6 0-1 2-3 2-3 5m0 3v1",
};
all("[data-nav]").forEach((b) => {
  b.insertAdjacentHTML(
    "afterbegin",
    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="${icons[b.dataset.nav]}"/></svg>`,
  );
  b.onclick = () => render(b.dataset.nav);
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
      toast(e);
    }
  };
}
function reset() {
  q = level = area = pending = "";
  selected = -1;
}
function add(p) {
  if (!p?.Key) return;
  p.done = new Set();
  p.answer = "";
  p.mode = 0;
  projects.unshift(p);
  if (projects.length > 12) projects.pop();
  cur = p;
  reset();
  render("home");
}
async function loadFile() {
  if (busy) return;
  busy = true;
  let btn = $("#open");
  btn.disabled = true;
  btn.textContent = "Analizando…";
  try {
    add(await api().Import());
  } finally {
    busy = false;
    btn.textContent = "＋ Abrir archivo";
  }
}
$("#open").onclick = run(loadFile);
$("#save").onclick = run(async () => {
  if (cur && (await api().Export(cur.Key, [...cur.done])))
    toast("Informe guardado sin nombres ni contenido original.");
});
function sidebar() {
  all("[data-nav]").forEach((b) =>
    b.classList.toggle("active", view === b.dataset.nav),
  );
  $("#num").textContent = cur?.Review.Findings.length ?? 0;
  $("#projects").innerHTML = projects
    .map(
      (p) =>
        `<button class="project ${p === cur ? "active" : ""}" data-key="${p.Key}" title="${esc(p.Review.Name)}">${esc(p.Review.Name)}</button>`,
    )
    .join("");
  all(".project").forEach(
    (b) =>
      (b.onclick = () => {
        cur = projects.find((x) => x.Key === Number(b.dataset.key));
        reset();
        render("home");
      }),
  );
  $("#save").disabled = !cur;
  $("#crumb").textContent =
    "ArrozTex   /   " + (cur?.Review.Name ?? "Sesión vacía");
}
const levels = ["Alta", "Media", "Baja"],
  areas = ["Privacidad", "Permisos", "Instalación", "IA"];
function opts(values, sel) {
  return values
    .map(
      ([k, n]) =>
        `<option value="${k}" ${sel == k ? "selected" : ""}>${n}</option>`,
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
  view = v;
  sidebar();
  window.scrollTo(0, 0);
  if (v === "help") return help();
  if (v === "settings") return settings();
  if (!cur) {
    page.innerHTML =
      '<div class="panel"><h1>Empieza una revisión</h1><p>Abre un ZIP, un HAR o un documento de texto. Puedes practicar con datos ficticios.</p><button id="demo">Cargar ejemplo</button></div>';
    $("#demo").onclick = run(async () => add(await api().Demo()));
    return;
  }
  if (v === "home") return home();
  if (v === "list") return list();
  if (v === "ai") return run(ai)();
}
function row(f, i) {
  return `<button class="row ${view === "list" && selected === i ? "on" : ""}" data-idx="${i}"><span class="pill ${f.Level}">${f.Level}</span><div>${esc(f.Title)}<small>${esc(f.File)} · ${f.Line < 0 ? "Entrada HAR " + -f.Line : "Línea " + f.Line}</small></div><span class="${cur.done.has(i) ? "green" : "muted"}">${cur.done.has(i) ? "✓" : "›"}</span></button>`;
}
function mapSVG(fs) {
  const nodes = areas
    .map((name, i) => {
      let x = i % 2 ? 292 : 8,
        y = i > 1 ? 121 : 19,
        n = fs.filter((f) => f.Area === name).length;
      return `<g role="button" tabindex="0" data-area="${name}" aria-label="${name}, ${n} señales"><rect x="${x}" y="${y}" width="132" height="40" rx="9" stroke="#465469" fill="#202b3b"/><text x="${x + 10}" y="${y + 25}">${name}</text><text class="count" x="${x + 120}" text-anchor="end" y="${y + 25}">${n}</text></g>`;
    })
    .join("");
  return `<svg viewBox="0 0 432 180" aria-label="Mapa de categorías"><g stroke="#61958f" stroke-width="1.7" fill="none"><path d="M140 39C181 39 169 90 216 90S250 39 292 39M140 141C181 141 169 90 216 90S250 141 292 141"/></g><circle cx="216" cy="90" r="43" fill="#17332f" stroke="#42716b"/><circle cx="216" cy="90" r="35" fill="#204c44" stroke="#76e7c1"/><text x="216" y="89" text-anchor="middle" style="font-size:21px">${fs.length}</text><text x="216" y="105" text-anchor="middle" style="font-size:10px">señales</text>${nodes}</svg>`;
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
  page.innerHTML = `<div class="heading"><div><h1>${esc(r.Name)}${r.Demo ? '<span class="pill tag">DEMO</span>' : ""}</h1><p>${r.Demo ? "Datos ficticios · Abre un archivo para iniciar tu revisión" : "Revisión local · " + r.When}</p></div><button class="link" id="close">Cerrar análisis</button></div>
 ${r.Truncated || r.Skipped ? `<p class="notice">Cobertura parcial · ${r.Skipped} archivos omitidos · ${r.Truncated} coincidencias fuera del límite. Consulta la guía.</p>` : ""}
 <div class="cards">${[
   ["Archivos leídos", r.Files, ""],
   ["Señales", n, ""],
   ["Prioridad alta", counts[0], "Alta"],
   ["Revisadas", cur.done.size + " / " + n, "green"],
 ]
   .map(
     ([k, v, c]) =>
       `<div class="card"><span>${k}</span><div class="${c}">${v}</div></div>`,
   )
   .join("")}</div>
 <div class="grid"><div class="panel map"><div class="line"><h2>Mapa de revisión</h2><small>Por categoría</small></div>${mapSVG(fs)}</div>
 <div class="panel"><h2>Prioridad</h2><div class="bar">${levels.map((l, i) => `<span class="${l}" style="width:${(100 * counts[i]) / (n || 1)}%"></span>`).join("")}</div>${levels.map((l, i) => `<button class="risk ${l}" data-lev="${l}">${l}<span>${counts[i]} · ${Math.round((100 * counts[i]) / (n || 1))}%</span></button>`).join("")}<div class="border"><button id="ask" class="link">Consultar al asistente →</button></div></div></div>
 <div class="panel"><div class="line"><h2>Señales para revisar</h2><button id="all" class="link">Ver todas →</button></div><div class="table">${
   sorted
     .slice(0, 4)
     .map((i) => row(fs[i], i))
     .join("") ||
   "<p>Sin coincidencias. La revisión por patrones no garantiza que el archivo sea seguro.</p>"
 }</div></div>`;
  $("#all").onclick = () => goList();
  $("#ask").onclick = () => render("ai");
  $("#close").onclick = run(async () => {
    let p = cur;
    await api().CloseReview(p.Key);
    projects = projects.filter((x) => x !== p);
    cur = projects[0];
    reset();
    render("home");
  });
  all("[data-area]").forEach((b) => {
    b.onclick = () => goList(-1, "", b.dataset.area);
    b.onkeydown = (e) => {
      if (e.key === "Enter") b.onclick();
    };
  });
  all("[data-lev]").forEach(
    (b) => (b.onclick = () => goList(-1, b.dataset.lev)),
  );
  all(".row").forEach((b) => (b.onclick = () => goList(+b.dataset.idx)));
}
function list() {
  page.innerHTML = `<div class="heading"><h1>Señales</h1><button id="reset" class="link">Limpiar filtros</button></div><div class="tools"><input aria-label="Buscar" id="query" placeholder="Buscar archivo o señal…" value="${esc(q)}"><select id="level" aria-label="Prioridad">${opts([["", "Prioridad"], ...levels.map((l) => [l, l])], level)}</select><select id="area" aria-label="Categoría">${opts([["", "Categoría"], ...areas.map((l) => [l, l])], area)}</select><select id="state" aria-label="Estado">${opts(
    [
      ["", "Estado"],
      ["no", "Pendiente"],
      ["yes", "Revisada"],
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
          (!pending || cur.done.has(i) === (pending === "yes")) &&
          [f.File, f.Title, f.ID]
            .join(" ")
            .toLowerCase()
            .includes(q.toLowerCase())
        );
      });
  if (!ids.includes(selected)) selected = ids[0];
  let f = fs[selected];
  $("#results").innerHTML = f
    ? `<div class="panel"><h2>Resultados · ${ids.length}</h2><div class="table">${ids.map((i) => row(fs[i], i)).join("")}</div></div><div class="panel sticky"><div class="line"><span class="pill ${f.Level}">${f.Level}</span><small>${f.ID} · ${f.Area}</small></div><h2 class="em">${esc(f.Title)}</h2><div class="info mono">${esc(f.File)}<br>${f.Line < 0 ? "Entrada HAR " + -f.Line : "Línea " + f.Line}${f.Count > 1 ? " · " + f.Count + " entradas" : ""}</div><h3>Qué detectamos</h3><p>${esc(f.Why)}</p><h3>Recomendación</h3><p>${esc(f.Fix)}</p><button class="primary gap" id="mark">${cur.done.has(selected) ? "Marcar como pendiente" : "Marcar como revisada"}</button><p class="small">El estado se guarda durante esta sesión. Tu archivo no se modifica.</p></div>`
    : '<div class="panel"><p>No hay señales que coincidan con los filtros.</p></div>';
  all(".row").forEach(
    (b) =>
      (b.onclick = () => {
        selected = +b.dataset.idx;
        draw();
      }),
  );
  if (f)
    $("#mark").onclick = () => {
      if (cur.done.has(selected)) cur.done.delete(selected);
      else cur.done.add(selected);
      draw();
    };
}
function settings() {
  page.innerHTML = `<div class="heading"><h1>Proveedor de IA</h1></div><div class="cols"><div class="panel"><h2>Conexión de esta sesión</h2><label class="field" for="kind">Proveedor</label><select id="kind">${opts(
    Object.entries(presets).map(([k, v]) => [k, v[0]]),
    cfg.Kind,
  )}</select>
 <label class="field" for="base">URL base de Chat Completions</label><input id="base" spellcheck="false" autocomplete="off">
 <label class="field" for="model">Identificador del modelo</label><input id="model" spellcheck="false" autocomplete="off" placeholder="Modelo disponible en tu proveedor">
 <label class="field" for="key">Clave de API · opcional en local</label><input id="key" type="password" autocomplete="off" placeholder="Solo en memoria">
 <div class="line gap"><button id="apply" class="primary">Aplicar</button><button id="forget" class="link">Olvidar clave</button></div></div>
 <div class="panel"><h2>Control de datos</h2><p class="notice">Abrir y revisar archivos funciona sin IA. Solo se envía una consulta cuando la confirmas en el asistente.</p><h3>Vercel Token Pass</h3><p>Usa una clave limitada a Token Pass si quieres evitar el consumo de créditos adicionales del Gateway.</p><h3>Servicios compatibles</h3><p>La app añade <code>/chat/completions</code> a la URL base. Requiere HTTPS fuera de tu equipo. Verifica siempre quién gestiona el destino.</p><p>Al cambiar de proveedor o dirección, vuelve a introducir la clave. No se guarda al salir.</p></div></div>`;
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
  $("#forget").onclick = () => {
    cfg.Key = "";
    $("#key").value = "";
    toast("Clave eliminada de la sesión.");
  };
  $("#apply").onclick = () => {
    const base = $("#base").value.trim().replace(/\/+$/, ""),
      model = $("#model").value.trim();
    if (!model || !/^https?:\/\/[^/]+/.test(base))
      return toast("Comprueba el modelo y la URL base.");
    cfg = {
      Kind: $("#kind").value,
      Base: base,
      Model: model,
      Key: $("#key").value.trim(),
    };
    toast("Configuración aplicada a esta sesión.");
    render(cur ? "ai" : "home");
  };
}
async function ai() {
  const project = cur;
  page.innerHTML =
    "<h1>Asistente IA</h1><p>Preparando la vista previa local…</p>";
  const preview = await api().Preview(project.Key, project.mode);
  if (view !== "ai" || cur !== project) return;
  let needs = !cfg.Key && ["vercel", "openai"].includes(cfg.Kind);
  page.innerHTML = `<div class="heading"><div><h1>Asistente IA</h1><p>${esc(presets[cfg.Kind][0])} · ${esc(cfg.Model)}</p></div><button id="configure">Configurar</button></div>
 <div class="cols"><div class="panel"><h2>Consulta</h2><label class="field" for="mode">Qué necesitas</label><select id="mode">${opts(
   [
     [0, "Priorizar señales"],
     [1, "Lista de protección de datos"],
     [2, "Resumen ejecutivo"],
   ],
   project.mode,
 )}</select>
 <h3>Texto que se enviará</h3><div class="info">${esc(preview)}</div><p class="small">Destino</p><div class="info mono">${esc(cfg.Base)}/chat/completions</div><button class="primary" id="send" ${project.sending ? "disabled" : ""}>${project.sending ? "Esperando respuesta…" : needs ? "Configurar clave" : "Confirmar y enviar"}</button><p class="small">El proveedor puede consumir saldo. No se adjuntan rutas, archivos ni fragmentos.</p></div>
 <div class="panel"><h2>${project.answer ? "Última respuesta" : "Respuesta"}</h2>${project.answer ? `<p class="small">${esc(project.origin)}</p><div class="answer">${esc(project.answer)}</div>` : "<p>La IA puede explicar las señales y sugerir medidas de protección. No tiene acceso a tu equipo ni puede ejecutar acciones.</p>"}<div class="border small">Comprueba las recomendaciones antes de aplicarlas.</div></div></div>`;
  $("#configure").onclick = () => render("settings");
  $("#mode").disabled = !!project.sending;
  $("#mode").onchange = (e) => {
    project.mode = +e.target.value;
    render("ai");
  };
  $("#send").onclick = run(async () => {
    if (needs) return render("settings");
    if (project.sending) return;
    project.sending = true;
    $("#send").disabled = true;
    $("#mode").disabled = true;
    $("#send").textContent = "Esperando respuesta…";
    const origin =
      cfg.Model + " · " + $("#mode").selectedOptions[0].textContent;
    try {
      project.answer = await api().Ask(
        project.Key,
        project.mode,
        { ...cfg },
        preview,
      );
      project.origin = origin;
    } finally {
      project.sending = false;
      if (view === "ai" && cur === project) render("ai");
    }
  });
}
function help() {
  page.innerHTML = `<div class="heading"><h1>Guía y privacidad</h1><button id="demo">Cargar ejemplo</button></div><div class="panel guide"><h2>Revisión en tres pasos</h2>
 <h3>1. Abre una copia de tus datos</h3><p>Elige un proyecto ZIP, un archivo HAR o un texto UTF-8. ArrozTex procesa la copia en memoria. No descomprime en disco, ejecuta scripts ni abre páginas del archivo.</p>
 <h3>2. Investiga cada señal</h3><p>Selecciona una categoría del mapa o una prioridad. Busca el archivo y la ubicación indicada en tu editor de confianza. Las reglas son orientativas. Un ejemplo en documentación puede generar una alerta y un archivo peligroso puede pasar desapercibido.</p>
 <h3>3. Exporta antes de cerrar</h3><p>Se mantienen hasta 12 análisis en memoria. Al abrir el siguiente se retira el más antiguo. Exporta las conclusiones en Markdown usando un nombre nuevo. El informe sustituye rutas por identificadores.</p>
 <h3>Límites de esta versión</h3><p>Hasta 64 MiB de ZIP, 8.000 entradas, 32 MiB de lectura total y 3 MiB por archivo. Se omiten binarios, enlaces dentro del ZIP, archivos ZIP anidados y entradas ilegibles. Se guardan hasta 500 señales agrupadas, con la primera línea por regla y archivo. En HAR se agrupan entradas de sesión y se indica la primera.</p>
 <p>La sesión se pierde al salir. El análisis por patrones no es un antivirus ni una certificación de seguridad. No instales software basándote únicamente en este resultado.</p><p class="notice">La vista previa de IA se construye con los títulos de las reglas y los recuentos. Las recomendaciones no se ejecutan. Cerrar una revisión no cancela una consulta ya enviada.</p></div>`;
  $("#demo").onclick = run(async () => add(await api().Demo()));
}
async function boot() {
  for (let n = 0; n < 100; n++) {
    if (window.go?.main?.App) {
      add(await api().Demo());
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 50));
  }
  throw new Error(
    "No se pudo iniciar la conexión con el motor local. Reinicia ArrozTex.",
  );
}
run(boot)();
