"use strict";
let packCandidate = null,
  packEpoch = 0,
  packBusy = false;
function leavePacks() {
  packEpoch++;
  const ticket = packCandidate?.Ticket;
  packCandidate = null;
  if (ticket)
    api()
      .DiscardPack(ticket)
      .catch(() => {});
}
function packDetails(v) {
  const p = v.Pack;
  const lines = Object.keys(p.Mappings)
    .sort()
    .map((id) => {
      const m = p.Mappings[id],
        label = p.Labels[m.Label],
        group = p.Categories[m.Category];
      return `<tr><th>${esc(id)}</th><td lang="es">${esc(label.ES)}<small>${esc(group.ES)}</small></td><td lang="en">${esc(label.EN)}<small>${esc(group.EN)}</small></td></tr>`;
    })
    .join("");
  return `<h2>${esc(p.Name)} · ${t("Revisión", "Revision")} ${esc(p.Revision)}</h2>
 <p>${esc(p.ID)} · ${t("Autor declarado", "Declared author")} · ${esc(p.Author)}</p>
 <p class="notice">${t("Autor sin verificar. La huella identifica el archivo, pero no certifica su origen.", "Unverified author. The digest identifies the file but does not certify its origin.")}</p>
 <small>SHA-256</small><code class="packDigest">${esc(v.Digest)}</code>
 <div class="invScroll"><table><thead><tr><th>${t("Regla", "Rule")}</th><th>Español</th><th>English</th></tr></thead><tbody>${lines}</tbody></table></div>`;
}
function packsView() {
  $("#save").disabled = true;
  $("#crumb").textContent = "ArrozTex / " + t("Paquetes", "Display packs");
  page.innerHTML = `<div class="heading"><div><h1>${t("Paquetes", "Display packs")}</h1><p>${t("Etiquetas y categorías locales · JSON de hasta 64 KiB", "Local labels and categories · JSON up to 64 KiB")}</p></div><span class="pill green">${t("Solo datos", "Data only")}</span></div>
 <div id="packArea"><section class="panel"><h2>${t("Personaliza las señales", "Customize signals")}</h2><p>${t("Se añaden etiquetas junto al título original. La gravedad, las decisiones de seguridad, los informes exportados y las consultas de IA se conservan sin cambios.", "Labels appear beside the original title. Severity, security decisions, exported reports and AI requests stay unchanged.")}</p>
 <div id="packCurrent"></div><div class="tools gap"><button class="primary" id="packOpen">${t("Elegir JSON", "Choose JSON")}</button><button id="packDemo">${t("Probar ejemplo", "Try example")}</button></div></section>
 <section id="packPreview" class="panel gap" hidden></section></div>`;
  const choose = (demo) =>
    run(async () => {
      if (packBusy) return;
      leavePacks();
      const epoch = packEpoch;
      packBusy = true;
      packsView();
      try {
        const next = await api().PreviewPack(demo, lang);
        if (epoch === packEpoch) packCandidate = next?.Ticket ? next : null;
        else if (next?.Ticket) await api().DiscardPack(next.Ticket);
      } finally {
        packBusy = false;
        if (view === "packs") packsView();
      }
    });
  $("#packOpen").onclick = choose(false);
  $("#packDemo").onclick = choose(true);
  $("#packOpen").disabled = $("#packDemo").disabled = packBusy;
  if (packCandidate) {
    const host = $("#packPreview");
    host.hidden = false;
    host.innerHTML = `<div class="line"><strong>${t("Vista previa sin activar", "Inactive preview")} ${packCandidate.Demo ? "· DEMO" : ""}</strong><button id="discardPack">${t("Descartar", "Discard")}</button></div>
 ${packDetails(packCandidate)}<div id="packApproval"></div>`;
    $("#discardPack").onclick = () => {
      leavePacks();
      packsView();
      $("#packOpen").focus();
    };
  }
  packControls();
}

let displayPack = {},
  packWarning = false;
async function restorePacks() {
  if (!api().DisplayPacks) return;
  try {
    displayPack = await api().DisplayPacks();
    packWarning = false;
  } catch {
    displayPack = {};
    packWarning = true;
  }
}
function packLabel(f) {
  const p = displayPack.Enabled && displayPack.Current?.Pack;
  const link = p?.Mappings?.[f.ID];
  if (!link) return "";
  const label = p.Labels[link.Label],
    group = p.Categories[link.Category];
  return `<small class="packCaption">${t("Paquete", "Pack")} · ${esc(t(group.ES, group.EN))} / ${esc(t(label.ES, label.EN))}</small>`;
}
function packControls() {
  const box = $("#packCurrent"),
    s = displayPack,
    curPack = s.Current,
    prior = s.Previous;
  if (packWarning) {
    box.innerHTML = `<p class="notice">${t("No se pudo verificar el almacenamiento. Se usan las etiquetas originales.", "Storage could not be verified. Original labels are in use.")}</p><button id="packRetry">${t("Reintentar", "Retry")}</button>`;
    $("#packRetry").onclick = run(async () => {
      await restorePacks();
      if (view === "packs") packsView();
    });
    return;
  }
  const update = (action) =>
    run(async () => {
      if (packBusy) return;
      const candidate = action === "activate" ? packCandidate : null;
      if (action === "activate" && !candidate) return;
      packBusy = true;
      all("#packArea button").forEach((x) => (x.disabled = true));
      try {
        displayPack = await api().ChangePack(
          action,
          s.Token || "",
          candidate?.Ticket || 0,
          candidate?.Digest || "",
        );
        toast(t("Paquetes actualizados.", "Display packs updated."));
      } catch (e) {
        await restorePacks();
        throw e;
      } finally {
        leavePacks();
        packBusy = false;
        if (view === "packs") packsView();
      }
    });
  if (curPack) {
    box.innerHTML = `<div class="info"><strong>${s.Enabled ? t("Activo", "Active") : t("Desactivado", "Disabled")} · ${esc(curPack.Pack.Name)} · r${curPack.Pack.Revision}</strong>
 <details><summary>${t("Ver detalles", "View details")}</summary>${packDetails(curPack)}</details>
 ${prior ? `<details><summary>${t("Versión anterior", "Previous version")} · ${esc(prior.Pack.Name)} · r${prior.Pack.Revision}</summary>${packDetails(prior)}</details>` : ""}
 <div class="tools gap"><button id="togglePack">${s.Enabled ? t("Desactivar", "Disable") : t("Activar", "Enable")}</button>
 ${prior ? `<button id="rollbackPack">${t("Restaurar anterior", "Roll back")}</button>` : ""}
 <button id="removePack" class="danger">${t("Eliminar", "Remove")}</button></div><div id="packConfirm"></div></div>`;
    $("#togglePack").onclick = update(s.Enabled ? "disable" : "enable");
    $("#removePack").onclick = () =>
      confirmDelete(
        $("#packConfirm"),
        t(
          "¿Eliminar el paquete y su versión anterior?",
          "Remove the pack and its previous version?",
        ),
        update("remove"),
      );
    if (prior)
      $("#rollbackPack").onclick = () => {
        const confirm = $("#packConfirm");
        confirm.innerHTML = `<p>${t("La versión actual se descartará.", "The current version will be discarded.")}</p><div class="tools"><button id="restoreNow">${t("Confirmar restauración", "Confirm rollback")}</button><button id="skipRestore">${t("Cancelar", "Cancel")}</button></div>`;
        $("#restoreNow").onclick = update("rollback");
        $("#skipRestore").onclick = () => confirm.replaceChildren();
      };
  }
  if (packCandidate) {
    const same = curPack?.Pack.ID === packCandidate.Pack.ID;
    const blocked =
      same && curPack.Pack.Revision >= packCandidate.Pack.Revision;
    const info = blocked
      ? t(
          "Para actualizar el mismo paquete, aumenta la revisión.",
          "Increase the revision to update this pack.",
        )
      : curPack
        ? t(
            "El paquete actual quedará como única copia anterior. Se descartará cualquier copia más antigua.",
            "The current pack becomes the only backup. Any older backup will be discarded.",
          )
        : t(
            "La activación guardará el paquete en este equipo y se conservará al reiniciar.",
            "Enabling saves the pack locally across restarts.",
          );
    $("#packApproval").innerHTML =
      `<p>${info}</p>${blocked ? "" : `<button class="primary" id="activatePack">${t("Guardar y activar", "Save and enable")}</button>`}`;
    if (!blocked) $("#activatePack").onclick = update("activate");
  }
  if (packBusy) all("#packArea button").forEach((x) => (x.disabled = true));
}
