"use strict";
/* The fix guide is a manual checklist. The only assistant is the session agent. */
let workflowEpoch = 0;

/* Opens the session that goes with the open code, or the step that creates it. */
function openAgent() {
  if (fromSession) return render("plan");
  toSession = true;
  render("start");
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
  const checks = evidenceFor(p),
    check = checks[index],
    step = plan.Steps[index];
  const progress = () =>
    t("Revisión manual", "Manual review") +
    " · " +
    checks.filter((c) => c.Checked).length +
    " / " +
    checks.length;
  page.innerHTML = `<div class="heading"><div><h1>${t("Guía de corrección", "Fix guide")}</h1><p>${t("Elige una tarjeta, sigue la lista y confirma cada revisión tú mismo.", "Choose a card, follow the list and confirm each review yourself.")}</p></div>
 <button id="planSave">${t("Ir a Proyectos", "Go to Projects")}</button></div>
 <div class="line planSummary"><strong id="checkCount" role="status">${progress()}</strong></div>
 <div id="board" aria-live="polite"></div>
 ${plan.Coverage ? `<p class="notice">${esc(plan.Coverage)}</p>` : ""}
 <section class="panel"><div class="line"><h2>${esc(step.Title)}</h2><small class="green">${t("Guía local", "Offline guide")}</small></div>
 <p>${esc(step.Goal)}</p><ul class="planList">${step.Items.map((s) => `<li>${esc(s)}</li>`).join("")}</ul>
 <label class="har-option"><input id="checkedStage" type="checkbox" ${check.Checked ? "checked" : ""}>${t("Revisé esta etapa manualmente", "I reviewed this stage manually")}</label>
 <label for="evidence" class="field">${t("Evidencia privada · sin secretos", "Private evidence · omit secrets")}</label>
 <textarea id="evidence" rows="3" maxlength="1000" spellcheck="false" autocomplete="off"></textarea>
 <p class="small">${t("Guarda la revisión en Proyectos para conservar tus notas y marcas en SQLite sin cifrar. Marcar una etapa no certifica una corrección.", "Save this review in Projects to keep notes and checks in unencrypted SQLite. Checking a stage does not certify a fix.")}</p>
 <div class="tools">${index < 2 ? `<button id="nextStage">${t("Siguiente etapa", "Next stage")} →</button>` : ""}<button id="askAgent">${t("Preguntar al agente en una sesión", "Ask the agent in a session")}</button><button id="myAgent">${t("Pasar a mi agente", "Send to my agent")}</button></div>
 </section>`;

  const navigate = (i) => {
    workflowEpoch++;
    p.stage = i;
    run(() => workflow(false, true))();
  };
  function drawBoard() {
    const lanes = [
      t("Pendiente", "To do"),
      t("En curso", "In progress"),
      t("Revisada", "Reviewed"),
    ];
    const groups = lanes.map(() => []);
    plan.Steps.forEach((task, i) => {
      const lane = checks[i].Checked
        ? 2
        : i === index || checks[i].Note
          ? 1
          : 0;
      const detail = checks[i].Checked
        ? t("Revisión manual", "Manual review")
        : i === index
          ? t("Guía abierta", "Guide open")
          : checks[i].Note
            ? t("Con notas", "Notes added")
            : t("Abrir guía", "Open guide");
      groups[lane].push(
        `<button data-step="${i}" aria-pressed="${i === index}"><span>0${i + 1}</span><strong>${esc(task.Title)}</strong><small>${detail}</small></button>`,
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
  $("#myAgent").onclick = openBridge;
  $("#askAgent").onclick = openAgent;
}
