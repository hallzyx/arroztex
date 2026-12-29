let workspaceID = 0,
  workspaceEpoch = 0;
function confirmDelete(container, message, accept) {
  container.innerHTML = `<p class="notice"></p><div class="tools"><button class="danger" id="confirmDelete">${t("Sí, eliminar", "Confirm deletion")}</button><button id="cancelDelete">${t("Cancelar", "Cancel")}</button></div>`;
  container.querySelector("p").textContent = message;
  $("#cancelDelete").onclick = () => container.replaceChildren();
  $("#confirmDelete").onclick = run(accept);
  $("#cancelDelete").focus();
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
  page.innerHTML = `<div class="heading"><div><h1>${t("Proyectos", "Projects")}</h1><p>${t("Almacenamiento local · SQLite sin cifrar", "Local storage · Unencrypted SQLite")}</p></div></div>
 <div class="work-grid"><section class="panel"><h2>${t("Mis proyectos", "My projects")} · ${list.length}</h2>
 <form class="work-form" id="newWork"><input required maxlength="80" autocomplete="off" placeholder="${t("Nombre del proyecto", "Project name")}" aria-label="${t("Nombre del proyecto", "Project name")}"><button class="primary">${t("Crear", "Create")}</button></form>
 ${list.map((w) => `<button class="workspace ${current === w ? "chosen" : ""}" data-work="${w.ID}"><span>${esc(w.Name)}</span><small>${w.Reviews}</small></button>`).join("")}</section>
 <section class="panel" id="workDetail">${
   current
     ? `<div class="line"><h2>${esc(current.Name)}</h2><button class="link" id="editWork">${t("Editar", "Edit")}</button></div>
 <form class="work-form" id="renameWork" hidden><input required maxlength="80" value="${esc(current.Name)}" aria-label="${t("Nuevo nombre", "New name")}"><button>${t("Renombrar", "Rename")}</button></form>
 <div id="history"></div><div class="border"><button class="danger" id="deleteWork">${t("Eliminar proyecto", "Delete project")}</button></div><div id="confirmWork"></div>`
     : `<h2>${t("Crea tu primer proyecto", "Create your first project")}</h2><p>${t("Elige un nombre sin información privada. Solo se guardan las revisiones que selecciones.", "Choose a name without private data. Only reviews you select will be saved.")}</p>`
 }</section></div>`;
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
}
