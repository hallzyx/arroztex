"use strict";
let copyOutcome = null,
  copyPreview = null,
  copyEpoch = 0;
function leaveCopy() {
  copyEpoch++;
  copyOutcome = null;
  const old = copyPreview;
  copyPreview = null;
  if (old?.Ticket)
    api()
      .RejectCopy(old.Ticket)
      .catch(() => {});
}
function copyView() {
  const draft = copyPreview;
  page.innerHTML = `<div class="heading"><div><h1>${t("Limpiar texto", "Redact text")}</h1><p>${t("Un archivo por vez · Procesamiento local", "One file at a time · Local processing")}</p></div>
 <span class="pill green">${t("Sin IA", "Offline")}</span></div><div id="copyContent"></div>`;
  const host = $("#copyContent");
  if (copyOutcome) return copyReceipt(host, copyOutcome);
  if (!draft) {
    host.innerHTML = `<div class="panel copyIntro"><h2>${t("Prepara una copia sin exponer los valores", "Prepare a copy with masked values")}</h2>
 <p>${t("Selecciona un archivo UTF-8 de hasta 3 MiB. Se revisarán claves conocidas de acceso y sesión. Verás todos los cambios antes de guardar.", "Choose one UTF-8 file up to 3 MiB. Known credential and session fields are checked. Review every change before saving.")}</p>
 <div class="cols"><div class="info"><strong>JSON</strong><br>${t("Objetos y listas anidados. Se sustituye el valor completo del campo, incluidos sus elementos.", "Nested objects and arrays. A matching field is replaced in full, including any children.")}</div>
 <div class="info"><strong>TXT · ENV · INI · CFG · CONF · LOG · PROPERTIES</strong><br>${t("Campos de una línea con signo igual o dos puntos. Se sustituye el resto de esa línea, incluidos comentarios.", "Single-line fields using = or a colon. The rest of each matching line is replaced, including comments.")}</div></div>
 <div class="tools gap"><button class="primary" id="openCopy">${t("Elegir archivo", "Choose file")}</button><button id="demoCopy">${t("Probar con datos ficticios", "Try synthetic data")}</button></div>
 <p class="small">${t("Usa la copia para revisión. El contenido sin coincidencias se conserva y puede incluir datos privados.", "Use the copy for review. Unmatched content is retained and may contain private data.")}</p></div>`;
    const open = (demo) =>
      run(async () => {
        const epoch = ++copyEpoch;
        const buttons = all("#copyContent button");
        buttons.forEach((b) => (b.disabled = true));
        try {
          const p = await api().PreviewCopy(demo, lang);
          if (!p?.Ticket) return;
          if (epoch !== copyEpoch || !host.isConnected) {
            await api().RejectCopy(p.Ticket);
            return;
          }
          copyPreview = p;
          copyView();
        } finally {
          buttons.forEach((b) => (b.disabled = false));
        }
      });
    $("#openCopy").onclick = open(false);
    $("#demoCopy").onclick = open(true);
    return;
  }
  const count = draft.Edits.length;
  const fieldTitle = (e) =>
    e.Reason === "session"
      ? t("Datos de sesión", "Session data")
      : t("Posible secreto", "Possible secret");
  host.innerHTML = `<div class="panel">
 <div class="line"><h2>${draft.Demo ? "DEMO · " : ""}${draft.JSON ? "JSON" : "TXT"} · ${count} ${t("cambios propuestos", "proposed changes")}</h2>
 <button id="rejectCopy">${count ? t("Descartar", "Discard") : t("Volver", "Back")}</button></div>
 ${
   count
     ? `<p>${t("Los nombres de campo están normalizados. Se ocultan valores y texto circundante.", "Field names are normalized. Values and surrounding text are hidden.")}</p>
 <div class="diffScroll" tabindex="0"><table class="copyDiff"><thead><tr><th>${t("Línea", "Line")}</th><th>${t("Campo y motivo", "Field and reason")}</th><th>${t("Antes", "Before")}</th><th>${t("Después", "After")}</th></tr></thead>
 <tbody>${draft.Edits.map((e) => `<tr><td>${e.Line}</td><td><code>${esc(e.Field)}</code><small>${fieldTitle(e)}</small></td><td class="Alta"><span aria-hidden="true">••••••••</span> <small>${t("Oculto", "Hidden")}</small></td><td class="green"><code>[REDACTED]</code></td></tr>`).join("")}</tbody></table></div>
 <p class="notice">${t("Se conservan los demás datos. Revisa la copia antes de compartirla. El original no se modifica.", "Other data is retained. Review the copy before sharing. The source stays unchanged.")}</p><div id="copyActions"></div>`
     : `<p role="status">${t("Ningún campo admitido requiere cambios. Esto no garantiza que el archivo esté libre de datos privados.", "No supported field needs changes. This does not guarantee the file is free of private data.")}</p>`
 }
 </div>`;
  $("#rejectCopy").onclick = () => {
    leaveCopy();
    copyView();
  };
  if (count) approvalButtons(draft);
}
function approvalButtons(draft) {
  const actions = $("#copyActions");
  actions.innerHTML = `<label class="har-option"><input type="checkbox" id="approveFields">${t("Revisé los cambios y autorizo una copia nueva", "I reviewed the changes and approve a new copy")}</label>
 <div class="tools"><button id="saveTextCopy" class="primary" disabled>${t("Elegir destino y guardar", "Choose destination and save")}</button><small>${draft.JSON ? ".json" : ".txt"} · ${t("Sin sobrescribir", "No overwrites")}</small></div>`;
  const button = $("#saveTextCopy"),
    check = $("#approveFields");
  check.onchange = () => (button.disabled = !check.checked);
  button.onclick = run(async () => {
    if (!check.checked || button.disabled || copyPreview !== draft) return;
    button.disabled = check.disabled = $("#rejectCopy").disabled = true;
    const epoch = copyEpoch;
    try {
      const result = await api().ApproveCopy(draft.Ticket, lang);
      if (epoch !== copyEpoch) return;
      copyPreview = null;
      if (result.Saved) {
        add(result.Before, 0, false);
        add(result.After, result.Before.Key, false);
        copyOutcome = result.Changes;
        sidebar();
      }
      copyView();
      toast(
        result.Saved
          ? t("Copia guardada.", "Copy saved.")
          : t(
              "Guardado cancelado. Revisa otra propuesta para reintentar.",
              "Save canceled. Preview again to retry.",
            ),
      );
    } catch (e) {
      if (epoch === copyEpoch) {
        copyPreview = null;
        copyView();
      }
      throw e;
    }
  });
}

function appendCopyNote(host, p) {
  host.insertAdjacentHTML(
    "beforeend",
    `<section class="panel gap"><label for="copyNote"><strong>${t("Evidencia manual opcional", "Optional manual evidence")}</strong> · ${p.Review.Redactions} ${t("sustituciones", "replacements")}</label>
 <p class="small">${t("Anota qué verificaste, sin datos sensibles. Solo se guarda si eliges Guardar revisión actual en Proyectos. La base local no está cifrada.", "Record what you checked without sensitive data. Only saved via Save current review in Projects. Local storage is unencrypted.")}</p>
 <textarea id="copyNote" rows="3" maxlength="1000"></textarea></section>`,
  );
  const note = $("#copyNote");
  note.value = p.copyNote ?? p.meta?.CopyNote ?? "";
  note.oninput = () => (p.copyNote = note.value);
}
function copyReceipt(host, d) {
  host.innerHTML = `<div class="panel" role="status">
 <h2>${t("La copia coincide con los cambios aprobados", "The copy matches the approved changes")}</h2>
 <p>${t("Se volvió a leer el archivo y se comprobó cada byte. Las señales se cuentan por regla, no por campo.", "The file was reopened and checked byte for byte. Signals are counted per rule, independently of field replacements.")}</p>
 <div class="cards gap">${[
   [t("Ya no detectadas", "No longer detected"), d.Absent],
   [t("Persistentes", "Persistent"), d.Persistent],
   [t("Nuevas", "New"), d.New],
   [t("Sin verificar", "Unverified"), d.Unknown],
 ]
   .map(
     ([label, n]) =>
       `<div class="card"><span>${label}</span><div>${n}</div></div>`,
   )
   .join("")}</div>
 <p class="notice">${d.Partial ? t("Cobertura parcial. ", "Partial coverage. ") : ""}${t("Puede quedar información privada. Revisa el contenido antes de compartirlo.", "Private data may remain. Inspect the contents before sharing.")}</p></div>`;
  appendCopyNote(host, cur);
  host.insertAdjacentHTML(
    "beforeend",
    `<div class="tools gap"><button class="primary" id="compareCopy">${t("Ver comparación", "View comparison")}</button><button id="projectCopy">${t("Ir a Proyectos", "Go to Projects")}</button><button id="anotherCopy">${t("Otra copia", "Another copy")}</button></div>`,
  );
  $("#compareCopy").onclick = () => render("fix");
  $("#projectCopy").onclick = () => render("work");
  $("#anotherCopy").onclick = () => {
    leaveCopy();
    copyView();
  };
}
