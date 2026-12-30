"use strict";
/* Recent sessions and source loading. Everything shown here comes from the Go
   engine, which records its own executions. */
let activityTimer,
  openRun = 0,
  importPanel;

window.runtime?.EventsOn("progress", (p) => importPanel?.update(p));

function loadingPanel(host, source, detail = "") {
  if (!host) return { close() {}, update() {} };
  const steps =
    source === "github"
      ? [
          ["validate", t("Validando origen", "Validating source")],
          ["download", t("Descargando archivos", "Downloading files")],
          ["inspect", t("Preparando inventario", "Preparing inventory")],
          ["open", t("Abriendo espacio de trabajo", "Opening workspace")],
        ]
      : [
          [
            "validate",
            source === "folder"
              ? t("Esperando que elijas una carpeta", "Waiting for a folder")
              : t("Esperando que elijas un archivo", "Waiting for a file"),
          ],
          ["inspect", t("Preparando inventario", "Preparing inventory")],
          ["open", t("Abriendo espacio de trabajo", "Opening workspace")],
        ];
  host.innerHTML = `<div class="panel loading gap"><h2>${t("Preparando proyecto", "Preparing project")}</h2>${detail ? `<small>${esc(detail)}</small>` : ""}<div class="indeterminate" aria-hidden="true"></div>
 <ol>${steps.map(([id, name]) => `<li data-phase="${id}"><span>${name}</span></li>`).join("")}</ol>
 ${source === "github" ? `<button type="button" id="cancelImport">${t("Cancelar", "Cancel")}</button>` : ""}</div>`;
  const panel = {
    update(p) {
      const at = steps.findIndex(([id]) => id === p.Phase);
      if (at < 0) return;
      [...host.querySelectorAll("li")].forEach((li, i) => {
        li.dataset.state = i < at ? "done" : i === at ? "active" : "";
      });
      if (p.Phase === "download" && p.Bytes)
        host.querySelector('[data-phase="download"] span').textContent =
          `${steps[at][1]} · ${(p.Bytes / 1048576).toFixed(1)} MB`;
    },
    close() {
      if (importPanel === panel) importPanel = undefined;
      host.textContent = "";
    },
  };
  importPanel = panel;
  panel.update({ Phase: "validate" });
  const cancel = host.querySelector("#cancelImport");
  if (cancel)
    cancel.onclick = run(async () => {
      cancel.disabled = true;
      cancel.setAttribute("aria-busy", "true");
      await api().CancelImport();
    });
  return panel;
}

function leaveActivity() {
  clearTimeout(activityTimer);
}

function runName(kind) {
  return (
    {
      demo: t("Carga de práctica", "Practice load"),
      file: t("Revisión de archivo", "File review"),
      folder: t("Revisión de carpeta", "Folder review"),
      github: t("Importación de GitHub", "GitHub import"),
      export: t("Exportación de informe", "Report export"),
      assistant: t("Consulta al modelo", "Model request"),
      stage: t("Etapa del plan", "Plan stage"),
      har: t("Copia HAR", "HAR copy"),
      plan: t("Plan propuesto por el agente", "Plan proposed by the agent"),
      agent: t("Consulta del agente", "Agent request"),
      tool: t("Herramienta de lectura", "Read tool"),
      speech: t("Dictado local", "Local dictation"),
      model: t("Descarga del modelo de voz", "Voice model download"),
    }[kind] || kind
  );
}

function runState(r) {
  if (r.Status === "running") return t("En curso", "Running");
  if (r.Status === "failed") return t("Falló", "Failed");
  if (r.Status === "canceled") return t("Cancelado", "Canceled");
  return t("Completado", "Completed");
}

const isReview = (kind) => ["demo", "file", "folder", "github"].includes(kind);
const isModel = (kind) =>
  ["assistant", "stage", "plan", "agent"].includes(kind);
const seconds = (ms) =>
  ms < 1000 ? `${ms} ms` : `${(ms / 1000).toFixed(1)} s`;

function runDetail(r) {
  if (r.Status === "failed")
    return t(
      "La operación no terminó. Repítela desde su pantalla para ver la causa.",
      "The operation did not finish. Run it again from its screen to see why.",
    );
  if (r.Status === "canceled")
    return t("Se detuvo a pedido tuyo.", "Stopped at your request.");
  if (r.Status === "running") return t("Todavía en curso.", "Still running.");
  if (isReview(r.Kind))
    return t(
      `Observado por reglas locales: ${r.Count} señales y ${r.Skipped} elementos omitidos. Una señal no confirma un problema.`,
      `Observed by local rules: ${r.Count} signals and ${r.Skipped} skipped items. A signal does not confirm a problem.`,
    );
  if (isModel(r.Kind))
    return t(
      "El modelo devolvió texto. Es una sugerencia sin verificar.",
      "The model returned text. It is an unverified suggestion.",
    );
  return t("La operación terminó.", "The operation finished.");
}

async function activityView() {
  clearTimeout(activityTimer);
  const runs = (await api().Activity()) || [];
  if (view !== "activity") return;
  const longest = Math.max(1, ...runs.map((r) => r.Millis));
  const review = (key) => projects.find((p) => p.Key === key);
  page.innerHTML = `<div class="heading"><div><h1>${t("Sesiones recientes", "Recent sessions")}</h1><p>${t("El motor registra cada ejecución. El historial se borra al cerrar la app.", "The engine records each execution. History is cleared when the app closes.")}</p></div></div>
 ${projects.length ? `<div class="panel"><h2>${t("Revisiones abiertas", "Open reviews")}</h2><div class="reviews">${projects.map((p) => `<button class="project ${p === cur ? "active" : ""}" data-key="${p.Key}">${esc(display(p))}</button>`).join("")}</div></div>` : ""}
 <div class="cards gap">${[
   [t("Ejecuciones", "Executions"), runs.length],
   [
     t("Señales observadas", "Signals observed"),
     runs.reduce((n, r) => n + (isReview(r.Kind) ? r.Count : 0), 0),
   ],
   [t("Fallidas", "Failed"), runs.filter((r) => r.Status === "failed").length],
   [
     t("Tiempo total", "Total time"),
     seconds(runs.reduce((n, r) => n + r.Millis, 0)),
   ],
 ]
   .map(([k, v]) => `<div class="card"><span>${k}</span><div>${v}</div></div>`)
   .join("")}</div>
 <div class="panel gap"><h2>${t("Historial de ejecuciones", "Execution history")}</h2>
 ${
   runs.length
     ? `<ol class="runs">${runs
         .map((r) => {
           const p = review(r.Review);
           const found = r.Status === "done" && isReview(r.Kind) && r.Count;
           return `<li><button data-run="${r.ID}" aria-expanded="${openRun === r.ID}">
 <span class="${r.Status === "running" ? "spin" : `dot ${found ? "found" : r.Status}`}" aria-hidden="true"></span>
 <span>${runName(r.Kind)}<small>${p ? esc(display(p)) + " · " : ""}${runState(r)}</small></span>
 <span class="duration" aria-hidden="true"><i style="width:${Math.max(2, (100 * r.Millis) / longest)}%"></i></span>
 <time datetime="${esc(r.Started)}">${seconds(r.Millis)}</time></button>
 ${openRun === r.ID ? `<div class="runDetail"><p>${runDetail(r)}</p><small>${new Date(r.Started).toLocaleTimeString(lang)}</small>${p ? ` <button data-open="${p.Key}">${t("Abrir revisión", "Open review")}</button>` : ""}</div>` : ""}</li>`;
         })
         .join("")}</ol>`
     : `<p>${t("Aún no hay ejecuciones. Importa un proyecto desde Inicio.", "No executions yet. Import a project from Home.")}</p>`
 }</div>`;
  all("[data-run]").forEach(
    (b) =>
      (b.onclick = run(async () => {
        const id = Number(b.dataset.run);
        openRun = openRun === id ? 0 : id;
        await activityView();
        $(`[data-run="${id}"]`)?.focus();
      })),
  );
  all("[data-key], [data-open]").forEach(
    (b) =>
      (b.onclick = () => {
        cur = review(Number(b.dataset.key || b.dataset.open));
        reset();
        render("home");
      }),
  );
  if (runs.some((r) => r.Status === "running"))
    activityTimer = setTimeout(run(activityView), 500);
}
