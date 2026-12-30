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
}
