"use strict";
let workflowEpoch = 0;
let workflowTicket;
let returnToWorkflow = false;
let returnToAI = false;

function leaveWorkflow() {
  workflowEpoch++;
  const ticket = workflowTicket;
  workflowTicket = null;
  if (ticket)
    api()
      .CancelStage(ticket.Input.Review, ticket.Ticket)
      .catch(() => {});
}

function stageState(status) {
  return (
    {
      ready: t("Sin consultar", "Not sent"),
      running: t("Enviando…", "Sending…"),
      received: t("Respuesta recibida", "Response received"),
      failed: t("Falló el envío", "Request failed"),
      canceled: t("Cancelada", "Canceled"),
    }[status] || ""
  );
}

function evidenceFor(p) {
  if (!p.checks) {
    p.checks = Array.from({ length: 3 }, (_, Stage) => ({
      Stage,
      Checked: false,
      Note: "",
    }));
    for (const item of p.meta?.Evidence || [])
      p.checks[item.Stage] = { ...item };
  }
  return p.checks;
}

async function workflow(restart = false, focusStage = false) {
  const p = cur;
  const epoch = ++workflowEpoch;
  const current = () =>
    epoch === workflowEpoch && view === "workflow" && cur === p;
  const index = p.stage || 0;
  const input = { Review: p.Key, Base: p.base, Language: lang, Stage: index };
  page.innerHTML = `<div class="panel" role="status">${t("Preparando plan local…", "Preparing local plan…")}</div>`;
  let plan;
  try {
    plan = await api().ReadPlan(input, restart);
  } catch (e) {
    if (current()) page.textContent = errorMessage(e);
    return;
  }
  if (!current()) return;
  if (p.planGeneration !== plan.Generation) {
    p.planGeneration = plan.Generation;
    p.replies = [];
    p.stageErrors = [];
  }
  const checks = evidenceFor(p),
    check = checks[index],
    step = plan.Steps[index],
    status = plan.Status[index];
  const progress = () =>
    t("Revisión manual", "Manual review") +
    " · " +
    checks.filter((c) => c.Checked).length +
    " / " +
    checks.length;
  page.innerHTML = `<div class="heading"><div><h1>${t("Guía de corrección", "Fix guide")}</h1><p>${t("Elige una tarjeta. La IA propone y tú confirmas cada revisión.", "Choose a card. AI suggests and you confirm each review.")}</p></div>
 <button id="planSave">${t("Ir a Proyectos", "Go to Projects")}</button></div>
 <div class="line planSummary"><strong id="checkCount" role="status">${progress()}</strong><span>${t("Envíos del plan", "Plan requests")} · ${plan.Used} / ${plan.Limit}</span></div>
 <div id="board" aria-live="polite"></div>
 ${plan.Coverage ? `<p class="notice">${esc(plan.Coverage)}</p>` : ""}
 <div class="cols"><section class="panel"><div class="line"><h2>${esc(step.Title)}</h2><small class="green">${t("Guía local", "Offline guide")}</small></div>
 <p>${esc(step.Goal)}</p><ul class="planList">${step.Items.map((s) => `<li>${esc(s)}</li>`).join("")}</ul>
 <label class="har-option"><input id="checkedStage" type="checkbox" ${check.Checked ? "checked" : ""}>${t("Revisé esta etapa manualmente", "I reviewed this stage manually")}</label>
 <label for="evidence" class="field">${t("Evidencia privada · sin secretos", "Private evidence · omit secrets")}</label>
 <textarea id="evidence" rows="3" maxlength="1000" spellcheck="false" autocomplete="off"></textarea>
 <p class="small">${t("Guarda la revisión en Proyectos para conservar tus notas y marcas en SQLite sin cifrar. Marcar una etapa no certifica una corrección.", "Save this review in Projects to keep notes and checks in unencrypted SQLite. Checking a stage does not certify a fix.")}</p>
 ${index < 2 ? `<button id="nextStage">${t("Siguiente etapa", "Next stage")} →</button>` : ""}
 </section>
 <section class="panel"><div class="line"><h2>${t("Asesor IA", "AI advisor")}</h2><button id="planConfig" class="link">${t("Configurar", "Configure")}</button></div>
 <p class="small" id="stageStatus" role="status">${stageState(status)}</p>
 <div id="stageBox"></div><div id="stageError" role="alert" class="Alta"></div>
 <div class="border small">${t("Un envío por etapa. Los fallos y las cancelaciones consumen el intento. Salir de esta pantalla cancela la espera. El proveedor podría cobrar una solicitud ya enviada.", "One request per stage. Failures and cancellations count. Leaving this screen stops waiting. The provider may still charge for a sent request.")}</div>
 <div id="restartBox"></div></section></div>`;

  const navigate = (i) => {
    leaveWorkflow();
    p.stage = i;
    run(() => workflow(false, true))();
  };
  function drawBoard(sending = false) {
    const lanes = [
      t("Pendiente", "To do"),
      t("En curso", "In progress"),
      t("Por revisar", "Needs review"),
      t("Revisada", "Reviewed"),
    ];
    const groups = lanes.map(() => []);
    plan.Steps.forEach((task, i) => {
      const state = sending && i === index ? "running" : plan.Status[i];
      const lane =
        state === "running"
          ? 1
          : checks[i].Checked
            ? 3
            : state === "received"
              ? 2
              : state === "failed" || state === "canceled"
                ? 0
                : i === index || checks[i].Note
                  ? 1
                  : 0;
      const owner = state === "running" ? t("IA", "AI") : t("Tú", "You");
      const detail =
        state !== "ready"
          ? stageState(state)
          : checks[i].Checked
            ? t("Revisión manual", "Manual review")
            : i === index
              ? t("Guía abierta", "Guide open")
              : checks[i].Note
                ? t("Con notas", "Notes added")
                : t("Abrir guía", "Open guide");
      groups[lane].push(
        `<button data-step="${i}" aria-pressed="${i === index}"><span>0${i + 1} · ${owner}</span><strong>${esc(task.Title)}</strong><small>${detail}</small></button>`,
      );
    });
    $("#board").innerHTML = lanes
      .map(
        (name, n) =>
          `<section data-lane="${n}"><h3>${name} <span>${groups[n].length}</span></h3>${groups[n].join("")}</section>`,
      )
      .join("");
    all("[data-step]").forEach(
      (b) =>
        (b.onclick = () => {
          if (+b.dataset.step !== index) navigate(+b.dataset.step);
        }),
    );
  }
  drawBoard();
  if (focusStage) $('[data-step="' + index + '"]').focus();
  if ($("#nextStage")) $("#nextStage").onclick = () => navigate(index + 1);
  $("#evidence").value = check.Note;
  $("#evidence").oninput = (e) => (check.Note = e.target.value);
  $("#checkedStage").onchange = (e) => {
    check.Checked = e.target.checked;
    $("#checkCount").textContent = progress();
    drawBoard();
  };
  $("#planSave").onclick = () => render("work");
  $("#planConfig").onclick = () => {
    returnToWorkflow = true;
    render("settings");
  };
  const box = $("#stageBox"),
    error = $("#stageError"),
    reset = $("#restartBox");
  error.textContent = p.stageErrors[index]
    ? errorMessage(p.stageErrors[index])
    : "";
  if (plan.Used > 0 && status !== "running") {
    reset.innerHTML = `<button class="link" id="restartPlan">${t("Iniciar otro plan", "Start another plan")}</button>`;
    $("#restartPlan").onclick = () => {
      reset.innerHTML = `<p>${t("Se borrarán las respuestas de las tres etapas y se habilitarán otros tres envíos. Se conservarán tus notas y marcas.", "Clear all three responses and enable three new requests? Your notes and checks will remain.")}</p><div class="tools"><button id="confirmRestart">${t("Nuevo plan", "New plan")}</button><button id="noRestart">${t("Cancelar", "Cancel")}</button></div>`;
      $("#noRestart").onclick = () => navigate(index);
      $("#confirmRestart").onclick = run(async () => {
        leaveWorkflow();
        await workflow(true, true);
      });
      $("#noRestart").focus();
    };
  }
  if (status === "received") {
    const reply = p.replies[index];
    if (!reply) {
      box.textContent = t(
        "La respuesta ya no está disponible.",
        "Response no longer available.",
      );
      return;
    }
    box.innerHTML = `<p class="small">${esc(reply.Model)} · ${esc(reply.Language)}</p><div class="answer"></div>
 <label class="har-option"><input id="acceptAdvice" type="checkbox" ${reply.accepted ? "checked" : ""}>${t("Acepto esta sugerencia como referencia", "Accept this suggestion as a reference")}</label>
 <p class="small">${t("Solo para esta sesión. No se ejecutan cambios ni se comparte la respuesta con otras etapas.", "Session only. No changes are run and no reply is passed to another stage.")}</p>`;
    box.querySelector(".answer").textContent = reply.Text;
    $("#acceptAdvice").onchange = (e) => (reply.accepted = e.target.checked);
    return;
  }
  if (status !== "ready") {
    box.textContent =
      status === "running"
        ? t("Espera o vuelve a abrir el plan.", "Wait or reopen the plan.")
        : t(
            "Puedes seguir con la guía local o iniciar otro plan para volver a intentarlo.",
            "Continue offline or start another plan to try again.",
          );
    return;
  }
  const needs = !cfg.Key && ["vercel", "openai"].includes(cfg.Kind);
  box.innerHTML = `<p>${esc(cfg.Model)}</p><p>${t("La guía ya está disponible sin conexión. Si quieres otra opinión, revisa primero el mensaje y su destino.", "The offline guide is ready. For another opinion, review the message and destination first.")}</p>
 <button id="previewStage">${needs ? t("Configurar clave", "Set up key") : t("Ver consulta", "Preview request")}</button>`;
  $("#previewStage").onclick = run(async () => {
    if (needs) {
      $("#planConfig").click();
      return;
    }
    const trigger = $("#previewStage");
    trigger.disabled = true;
    let preview;
    try {
      preview = await api().PreviewStage(input, plan.Generation, { ...cfg });
    } finally {
      trigger.disabled = false;
    }
    if (!current()) {
      await api().CancelStage(p.Key, preview.Ticket);
      return;
    }
    workflowTicket = preview;
    reset.replaceChildren();
    box.innerHTML = `<h3>${t("Modelo y destino", "Model and destination")}</h3><div class="info mono">${esc(preview.Model)}<br>${esc(preview.Destination)}</div><h3>${t("Texto exacto", "Exact message")}</h3>
 <div class="info" id="stageText"></div>${providerLimit()}<div class="tools"><button class="primary" id="sendStage">${t("Confirmar y enviar", "Confirm and send")}</button>
 <button id="cancelStage">${t("Cancelar", "Cancel")}</button></div>`;
    $("#stageText").textContent = preview.Text;
    $("#sendStage").focus();
    $("#cancelStage").onclick = run(async () => {
      $("#cancelStage").disabled = true;
      $("#sendStage").disabled = true;
      ++workflowEpoch;
      const cancelEpoch = workflowEpoch;
      workflowTicket = null;
      await api().CancelStage(p.Key, preview.Ticket);
      if (cancelEpoch === workflowEpoch) await workflow(false, true);
    });
    $("#sendStage").onclick = run(async () => {
      if (!current() || workflowTicket !== preview) return;
      $("#sendStage").disabled = true;
      $("#stageStatus").textContent = stageState("running");
      drawBoard(true);
      $("#checkedStage").disabled = true;
      $("#cancelStage").focus();
      try {
        const text = await api().SendStage(preview, { ...cfg });
        if (current())
          p.replies[index] = {
            Text: text,
            Model: preview.Model,
            Language: input.Language,
          };
      } catch (e) {
        if (current()) p.stageErrors[index] = String(e?.message || e);
      } finally {
        if (current()) {
          workflowTicket = null;
          await workflow(false, true);
        }
      }
    });
  });
}
