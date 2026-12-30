let workspaceID = 0,
  workspaceEpoch = 0;
function confirmDelete(container, message, accept) {
  // One visible confirmation at a time, scoped to the object being removed.
  const previous = document.querySelector("[data-confirming]");
  if (previous) {
    previous.replaceChildren();
    delete previous.dataset.confirming;
  }
  container.dataset.confirming = "true";
  container.innerHTML = `<p class="notice"></p><div class="tools"><button class="danger" id="confirmDelete">${t("Sí, eliminar", "Confirm deletion")}</button><button id="cancelDelete">${t("Cancelar", "Cancel")}</button></div>`;
  container.querySelector("p").textContent = message;
  const cancel = container.querySelector("#cancelDelete");
  cancel.onclick = () => {
    container.replaceChildren();
    delete container.dataset.confirming;
  };
  container.querySelector("#confirmDelete").onclick = run(accept);
  cancel.focus();
}
async function workspaceView() {
  const epoch = ++workspaceEpoch;
  page.innerHTML = `<h1>${t("Proyectos", "Projects")}</h1><div class="notice">${t("Abriendo base local…", "Opening local database…")}</div>`;
  let list;
  try {
    list = await api().Workspaces();
  } catch (e) {
    if (view === "work" && epoch === workspaceEpoch)
      $("#page .notice").textContent = errorMessage(e);
    return;
  }
  if (view !== "work" || epoch !== workspaceEpoch) return;
  const current = list.find((w) => w.ID === workspaceID) || list[0];
  workspaceID = current?.ID || 0;
  page.innerHTML = `<div class="heading"><div><h1>${t("Proyectos", "Projects")}</h1><p>${t("Almacenamiento local · SQLite sin cifrar", "Local storage · Unencrypted SQLite")}</p></div><button id="importReport">${t("Importar SARIF / JSON", "Import SARIF / JSON")}</button></div>
 <div class="work-grid"><section class="panel"><h2>${t("Mis proyectos", "My projects")} · ${list.length}</h2>
 <form class="work-form" id="newWork"><input required maxlength="80" autocomplete="off" placeholder="${t("Nombre del proyecto", "Project name")}" aria-label="${t("Nombre del proyecto", "Project name")}"><button class="primary">${t("Crear", "Create")}</button></form>
 ${list.map((w) => `<button class="workspace ${current === w ? "chosen" : ""}" data-work="${w.ID}"><span>${esc(w.Name)}</span><small>${w.Reviews}</small></button>`).join("")}</section>
 <section class="panel" id="workDetail">${
   current
     ? `<div class="line"><h2>${esc(current.Name)}</h2><button class="link" id="editWork">${t("Editar", "Edit")}</button></div>
 <form class="work-form" id="renameWork" hidden><input required maxlength="80" value="${esc(current.Name)}" aria-label="${t("Nuevo nombre", "New name")}"><button>${t("Renombrar", "Rename")}</button></form>
 <div id="sessions"></div><div id="history"></div><div class="border"><button class="danger" id="deleteWork">${t("Eliminar proyecto", "Delete project")}</button></div><div id="confirmWork"></div>`
     : `<h2>${t("Crea tu primer proyecto", "Create your first project")}</h2><p>${t("Elige un nombre sin información privada. Solo se guardan las revisiones que selecciones.", "Choose a name without private data. Only reviews you select will be saved.")}</p>`
 }</section></div>`;
  $("#importReport").onclick = run(async () =>
    add(await api().ImportReport(lang)),
  );
  function bindForm(selector, id) {
    const form = $(selector);
    form.onsubmit = (e) => {
      e.preventDefault();
      run(async () => {
        workspaceID = await api().SaveWorkspace(
          id,
          form.querySelector("input").value,
        );
        render("work");
      })();
    };
  }
  bindForm("#newWork", 0);
  all("[data-work]").forEach(
    (b) =>
      (b.onclick = () => {
        workspaceID = +b.dataset.work;
        render("work");
      }),
  );
  if (!current) return;
  bindForm("#renameWork", current.ID);
  $("#editWork").onclick = () => {
    const form = $("#renameWork");
    form.hidden = !form.hidden;
    if (!form.hidden) form.querySelector("input").focus();
  };
  $("#deleteWork").onclick = () =>
    confirmDelete(
      $("#confirmWork"),
      t(
        "¿Eliminar este proyecto y todas sus revisiones guardadas? Las copias abiertas seguirán en memoria.",
        "Delete this project and all saved reviews? Open copies will remain in memory.",
      ) +
        " · " +
        current.Name,
      async () => {
        await api().DeleteWorkspace(current.ID, current.Name);
        workspaceID = 0;
        render("work");
      },
    );
  run(() => showSessions(current))();
  await showHistory(current);
}
function reviewMeta(p) {
  return {
    Done: [...p.done],
    CopyNote: p.copyNote ?? p.meta?.CopyNote ?? "",
    Evidence: evidenceFor(p).filter((v) => v.Checked || v.Note),
    Annotations: [...p.annotations.values()].filter(
      (a) => a.Priority || a.Note || a.Working,
    ),
  };
}
async function showHistory(w) {
  const host = $("#history"),
    p = cur;
  const rows = await api().History(w.ID);
  if (!host.isConnected) return;
  host.innerHTML = `<h3>${t("Revisiones guardadas", "Saved reviews")} · ${rows.length}</h3>
 <div class="notice">${p ? esc(display(p)) + " · " + p.Review.Findings.length + " " + t("señales", "signals") : t("Abre un archivo para guardar su revisión.", "Open a file to save a review.")}</div>
 <p class="small">${t("Se guardan las notas y evidencias sin cifrar, las marcas, los resultados y la comparación activa. Las rutas se sustituyen por identificadores. Vuelve a abrir el HAR original para limpiarlo.", "Unencrypted notes, results, review marks and the active comparison are saved. IDs replace paths. Reopen the original HAR to redact it.")}</p>
 <button class="primary" id="saveReview" ${p ? "" : "disabled"}>${t("Guardar revisión actual", "Save current review")}</button>
 <p id="saveRecovery" class="notice" role="alert" hidden></p>
 <div id="trend"></div>
 ${rows
   .map(
     (
       row,
     ) => `<div class="savedRow"><div><b>#${row.ID} · ${esc(row.Saved)}</b> ${row.Demo ? "· DEMO" : ""}
 <small>${row.Redactions ? row.Redactions + t(" sustituciones · ", " replacements · ") : ""}${row.Reviewed} / ${row.Total} ${t("revisadas", "reviewed")} ${row.Pair ? t("· Con comparación", "· Comparison included") : ""} ${row.Partial ? t("· Cobertura parcial", "· Partial coverage") : ""}</small></div>
 <button data-restore="${row.ID}">${t("Abrir", "Open")}</button><button class="danger" data-remove="${row.ID}">${t("Eliminar", "Delete")}</button></div><div id="delete-${row.ID}"></div>`,
   )
   .join("")}`;
  drawTrend(rows);
  $("#saveReview").onclick = run(async () => {
    const btn = $("#saveReview"),
      recovery = $("#saveRecovery");
    recovery.hidden = true;
    btn.disabled = true;
    try {
      await api().SaveReview(w.ID, p.Key, p.base, reviewMeta(p));
      toast(t("Revisión guardada", "Review saved"));
      if (host.isConnected) render("work");
    } catch (e) {
      recovery.textContent = t(
        "No se confirmó el guardado. Conserva esta revisión abierta. Comprueba el historial, el espacio disponible y los permisos antes de reintentar.",
        "Save was not confirmed. Keep this review open. Check history, available space and permissions before retrying.",
      );
      recovery.hidden = false;
      throw e;
    } finally {
      btn.disabled = false;
    }
  });
  all("[data-restore]").forEach(
    (b) =>
      (b.onclick = run(async () => {
        const data = await api().RestoreReview(w.ID, +b.dataset.restore);
        if (data.Baseline) add(data.Baseline);
        data.Current.meta = data.Meta;
        add(data.Current, data.Baseline?.Key || 0);
      })),
  );
  all("[data-remove]").forEach(
    (b) =>
      (b.onclick = () => {
        const id = +b.dataset.remove;
        confirmDelete(
          $("#delete-" + id),
          t("¿Eliminar la revisión guardada?", "Delete saved review?") +
            " #" +
            id,
          async () => {
            await api().DeleteReview(w.ID, id);
            render("work");
          },
        );
      }),
  );
}
function setupAnnotations(p) {
  p.annotations = new Map((p.meta?.Annotations || []).map((a) => [a.Index, a]));
  p.Review.Findings.forEach((f, i) => {
    f.original = f.original || f.Level;
    f.Level = p.annotations.get(i)?.Priority || f.original;
  });
}
function annotation(p, i) {
  if (!p.annotations.has(i))
    p.annotations.set(i, { Index: i, Note: "", Working: false, Priority: "" });
  return p.annotations.get(i);
}
function findingState(p, i) {
  return p.done.has(i)
    ? "yes"
    : p.annotations.get(i)?.Working
      ? "working"
      : "no";
}
function annotationPanel(f, i) {
  const a = annotation(cur, i);
  return `<div class="annotation"><div><label for="priorityEdit" class="field">${t("Prioridad local", "Local priority")}</label><select id="priorityEdit">${opts([["", t("Regla", "Rule") + " · " + label(f.original)], ...levels.map((k) => [k, label(k)])], a.Priority)}</select></div>
 <div><label for="stateEdit" class="field">${t("Estado", "Status")}</label><select id="stateEdit">${opts(
   [
     ["no", t("Pendiente", "Pending")],
     ["working", t("En curso", "In progress")],
     ["yes", t("Revisada", "Reviewed")],
   ],
   findingState(cur, i),
 )}</select></div></div>
 <label class="field" for="noteEdit">${t("Nota privada · sin secretos", "Private note · omit secrets")}</label>
 <textarea id="noteEdit" maxlength="1000" rows="3" spellcheck="false" autocomplete="off">${esc(a.Note)}</textarea>
 <p class="small">${t("Las notas y prioridades locales se conservan al guardar en Proyectos. La IA y el informe usan la prioridad original y omiten las notas.", "Save in Projects to keep notes and local priorities. AI and reports use original priorities and omit notes.")}</p>`;
}
function bindAnnotation(i, f) {
  const a = annotation(cur, i);
  $("#priorityEdit").onchange = (e) => {
    a.Priority = e.target.value;
    f.Level = a.Priority || f.original;
    draw();
  };
  $("#stateEdit").onchange = (e) => {
    const state = e.target.value;
    a.Working = state === "working";
    if (state === "yes") cur.done.add(i);
    else cur.done.delete(i);
    draw();
  };
  $("#noteEdit").oninput = (e) => (a.Note = e.target.value);
}

// The timeline shows saved reviews, not a cumulative count of distinct issues.
function drawTrend(rows) {
  const panel = $("#trend");
  if (!rows.length) {
    panel.innerHTML = `<p class="small">${t("Guarda una revisión para iniciar el historial.", "Save a review to start the timeline.")}</p>`;
    return;
  }
  const scope = (r) => (r.Demo ? "demo" : r.External ? "external" : "local");
  const groups = [
    ["local", t("Archivos", "Files")],
    ["external", t("Informes", "Reports")],
    ["demo", "Demo"],
  ].filter(([k]) => rows.some((r) => scope(r) === k));
  panel.innerHTML = `<div class="line"><h2>${t("Evolución", "Progress")}</h2><select id="trendScope" aria-label="${t("Origen", "Source")}">${opts(groups, scope(rows[0]))}</select></div>
 <p class="small">${t("Últimas ocho revisiones guardadas · elige una barra", "Last eight saved reviews · select a bar")}</p>
 <div class="legend">${t("Revisadas", "Reviewed")}<span>${t("En curso", "In progress")}</span><span>${t("Pendientes", "Pending")}</span></div>
 <div id="trendBars"></div><div id="trendInfo" aria-live="polite"></div>`;
  const picker = $("#trendScope");
  function plot() {
    const latest = rows
      .filter((r) => scope(r) === picker.value)
      .slice(0, 8)
      .reverse();
    const max = Math.max(1, ...latest.map((r) => r.Total));
    $("#trendBars").innerHTML = latest
      .map((r) => {
        const working = r.Working || 0;
        const pending = r.Total - working - r.Reviewed;
        const caption = `#${r.ID} · ${r.Saved} · ${r.Reviewed} ${t("revisadas", "reviewed")} · ${working} ${t("en curso", "in progress")} · ${pending} ${t("pendientes", "pending")}`;
        return `<button class="trendBar" title="${esc(caption)}" aria-label="${esc(caption)}"><span>#${r.ID}</span>
 <span class="rail">${[r.Reviewed, working, pending].map((v) => `<span style="width:${(100 * v) / max}%"></span>`).join("")}</span><b>${r.Total}${r.Partial ? " *" : ""}</b></button>`;
      })
      .join("");
    const bars = all(".trendBar");
    function select(i) {
      bars.forEach((el, n) => el.setAttribute("aria-pressed", String(n === i)));
      const r = latest[i];
      const changes = [
        [r.New, t("Nuevas", "New")],
        [r.Persistent, t("Persistentes", "Persistent")],
        [r.Absent, t("Ya no detectadas", "No longer detected")],
        [r.Unknown, t("Sin verificar", "Unverified")],
      ];
      $("#trendInfo").innerHTML = `<strong>#${r.ID} · ${esc(r.Saved)}</strong>
 <p>${r.Reviewed} / ${r.Total} ${t("revisadas", "reviewed")} · ${r.Working || 0} ${t("en curso", "in progress")} · ${r.Total - r.Reviewed - (r.Working || 0)} ${t("pendientes", "pending")} · ${r.High || 0} ${t("de prioridad alta", "high priority")}</p>
 ${r.Pair ? `<b>${t("Comparación guardada", "Saved comparison")}</b><div class="changeCounts">${changes.map(([v, name]) => `<span>${name} <strong>${v}</strong></span>`).join("")}</div>` : ""}
 ${r.Partial ? `<p class="Media">${t("* Cobertura parcial. Comprueba las omisiones.", "* Partial coverage. Check omissions.")}</p>` : ""}
 <small>${t("Las marcas de revisión y las señales ausentes no demuestran una corrección.", "Review marks and missing signals do not prove a fix.")}</small>`;
    }
    bars.forEach((b, i) => (b.onclick = () => select(i)));
    select(bars.length - 1);
  }
  picker.onchange = plot;
  plot();
}
