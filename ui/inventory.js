"use strict";
const inv = {
  slots: [null, null],
  active: 0,
  pending: false,
  mode: "table",
  id: 1,
  offset: 0,
  search: "",
  filter: "all",
  left: 0,
  right: 0,
};
function resetInventory(slot) {
  Object.assign(inv, {
    active: slot,
    id: 1,
    offset: 0,
    search: "",
    filter: "all",
    left: 0,
    right: 0,
    mode: "table",
  });
}
function inventoryView() {
  $("#save").disabled = true;
  $("#crumb").textContent = "ArrozTex / " + t("Inventarios", "Inventories");
  const b = inv.slots[inv.active];
  page.innerHTML = `<div class="heading"><div><h1>${t("Inventarios", "Inventories")}</h1>
 <p>${t("Herramienta aparte: compara listas de componentes (CycloneDX JSON 1.5 / 1.6). No depende de tu proyecto ni del código abierto. Demo A y B son listas de ejemplo.", "A separate tool: it compares component lists (CycloneDX JSON 1.5 / 1.6). It does not depend on your project or open code. Demo A and B are sample lists.")} ${t("Solo en memoria", "Memory only")}.</p></div><span class="pill green">${t("Sin conexión", "Offline")}</span></div>
 <div id="invArea"><div class="cols">${inv.slots
   .map(
     (
       x,
       i,
     ) => `<section class="panel invSlot ${i === inv.active ? "chosen" : ""}">
 <button class="invTitle" data-slot="${i}" aria-pressed="${i === inv.active}"><strong>${i ? "B" : "A"}</strong> ${x ? `${x.Demo ? "DEMO · " : ""}${x.Nodes.length} ${t("componentes", "components")} · v${esc(x.Spec)}` : t("Sin inventario", "Empty slot")}</button>
 <div class="tools"><button data-pick="${i}" class="${!x ? "primary" : ""}">${x ? t("Reemplazar", "Replace") : t("Abrir JSON", "Open JSON")}</button>
 <button data-demo-inv="${i}">Demo ${i ? "B" : "A"}</button>${x ? `<button data-drop="${i}" aria-label="${t("Cerrar", "Close")} ${i ? "B" : "A"}">×</button>` : ""}</div></section>`,
   )
   .join("")}</div>
 <div id="invMain" class="gap"></div></div>`;
  const refresh = () => {
    if (view === "inventory") inventoryView();
  };
  const action = (i, demo, closing = false) =>
    run(async () => {
      if (inv.pending) return;
      inv.pending = true;
      all(".invSlot button").forEach((x) => (x.disabled = true));
      try {
        if (closing) {
          await api().CloseInventory(inv.slots[i].Key);
          inv.slots[i] = null;
          resetInventory(inv.slots[1 - i] ? 1 - i : i);
        } else {
          const next = await api().ImportInventory(i, demo, lang);
          if (!next?.Key) return;
          inv.slots[i] = next;
          resetInventory(i);
        }
      } finally {
        inv.pending = false;
        refresh();
      }
    });
  all("[data-pick]").forEach(
    (x) => (x.onclick = action(+x.dataset.pick, false)),
  );
  all("[data-demo-inv]").forEach(
    (x) => (x.onclick = action(+x.dataset.demoInv, true)),
  );
  all("[data-drop]").forEach(
    (x) => (x.onclick = action(+x.dataset.drop, false, true)),
  );
  all("[data-slot]").forEach(
    (x) =>
      (x.onclick = () => {
        resetInventory(+x.dataset.slot);
        refresh();
      }),
  );
  if (inv.pending) all(".invSlot button").forEach((x) => (x.disabled = true));
  if (!b) {
    $("#invMain").innerHTML =
      `<section class="panel"><h2>${t("Explora las dependencias de un proyecto", "Explore project dependencies")}</h2><p>${t("Elige un inventario local o carga la demo A para ver un ciclo. Las flechas apuntan a las dependencias. No se descargan paquetes ni se consulta a la IA.", "Choose a local inventory or load demo A to see a cycle. Arrows point to dependencies. No package downloads or AI requests.")}</p><small>4 MiB · 2,000 ${t("componentes", "components")} · 10,000 ${t("relaciones", "relationships")}</small></section>`;
    return;
  }
  inventoryPanel(b);
}
function inventoryPanel(b) {
  const s = b.Stats;
  const cards = [
    [t("Componentes", "Components"), b.Nodes.length],
    [t("Relaciones", "Edges"), s.Edges],
    [t("Grupos cíclicos", "Cyclic groups"), s.Cycles],
    [t("Aislados", "Isolated"), s.Isolated],
  ];
  const notes = [
    [t("Referencias ausentes", "Missing refs"), s.MissingRefs],
    [
      t(
        "Componentes con referencia duplicada",
        "Components with duplicate refs",
      ),
      s.DuplicateRefs,
    ],
    [t("Relaciones sin resolver", "Unresolved edges"), s.Unresolved],
    [t("Relaciones ambiguas", "Ambiguous edges"), s.Ambiguous],
    [t("Repetidas", "Repeated edges"), s.Repeated],
    [t("Orígenes sin resolver", "Unresolved sources"), s.UnknownSources],
    [t("Servicios omitidos", "Services omitted"), b.Services],
    [t("Entradas provides omitidas", "Omitted provides entries"), b.Provides],
  ].filter((x) => x[1]);
  $("#invMain").innerHTML =
    `<div class="cards" id="invStats">${cards.map(([k, v]) => `<div class="card"><span>${k}</span><div>${v}</div></div>`).join("")}</div>
 <p class="small">${s.Clusters} ${t("grupos conexos", "connected groups")} · ${s.SelfLinks} ${t("autorreferencias", "self-links")} · ${t("Solo relaciones declaradas en dependsOn.", "Only declared dependsOn relationships.")}</p>
 ${notes.length ? `<div class="notice">${notes.map(([k, v]) => k + " · " + v).join(" &nbsp; / &nbsp; ")}</div>` : ""}
 <div class="tools gap" id="invModes"></div><section id="invBody" class="panel gap"></section>`;
  const modes = [
    ["table", t("Tabla", "Table")],
    ["graph", t("Grafo", "Graph")],
  ];
  if (inv.slots.every(Boolean))
    modes.push(["compare", t("Comparar A → B", "Compare A → B")]);
  if (inv.mode === "compare") {
    for (const element of Array.from($("#invMain").children)) {
      if (element.id !== "invModes" && element.id !== "invBody")
        element.remove();
    }
  }
  $("#invModes").innerHTML = modes
    .map(
      ([mode, label]) =>
        `<button data-inv-mode="${mode}" aria-pressed="${inv.mode === mode}">${label}</button>`,
    )
    .join("");
  all("[data-inv-mode]").forEach(
    (x) =>
      (x.onclick = () => {
        inv.mode = x.dataset.invMode;
        inventoryPanel(b);
        $("#invModes [aria-pressed=true]").focus();
      }),
  );
  if (inv.mode === "compare") return run(inventoryCompare)();
  if (inv.mode === "graph") inventoryMap(b);
  else inventoryTable(b);
}
function componentTitle(n) {
  return "#" + n.ID + " · " + (n.Group ? n.Group + "/" : "") + n.Name;
}
function componentTags(n) {
  const origin = {
    root: t("Raíz", "Root"),
    list: t("Lista", "List"),
    nested: t("Anidado", "Nested"),
  };
  return [
    origin[n.Origin],
    n.Type,
    t("Grupo ", "Group ") + n.Cluster,
    n.Cycle ? t("Ciclo ", "Cycle ") + n.Cycle : "",
    n.Self ? t("Autorreferencia", "Self-link") : "",
    n.Isolated ? t("Aislado", "Isolated") : "",
    n.DuplicateRef ? t("Ref. duplicada", "Duplicate ref") : "",
    n.MissingRef ? t("Sin ref.", "No ref") : "",
  ]
    .filter(Boolean)
    .join(" · ");
}
function inventoryTable(b) {
  const host = $("#invBody");
  host.innerHTML = `<div class="tools"><input id="invSearch" type="search" maxlength="256" aria-label="${t("Buscar componente", "Find component")}" placeholder="${t("Buscar componente", "Find component")}">
 <select id="invFilter" aria-label="${t("Filtrar", "Filter")}">${opts(
   [
     ["all", t("Todos", "All")],
     ["Cycle", t("En ciclos", "In cycles")],
     ["Isolated", t("Aislados", "Isolated")],
     ["DuplicateRef", t("Ref. duplicada", "Duplicate ref")],
     ["MissingRef", t("Sin referencia", "No reference")],
   ],
   inv.filter,
 )}</select></div>
 <div id="invRows"></div>`;
  const search = $("#invSearch");
  search.value = inv.search;
  function rows() {
    const list = b.Nodes.filter(
      (n) =>
        (inv.filter === "all" || n[inv.filter]) &&
        (componentTitle(n) + " " + n.Version + " " + n.Type)
          .toLowerCase()
          .includes(inv.search.toLowerCase()),
    );
    const slice = list.slice(inv.offset, inv.offset + 25);
    $("#invRows").innerHTML =
      `<div class="invScroll"><table><thead><tr><th>${t("Componente y origen", "Component and origin")}</th><th>${t("Versión", "Version")}</th><th>${t("Entradas", "Incoming")}</th><th>${t("Salidas", "Outgoing")}</th></tr></thead>
 <tbody>${slice.map((n) => `<tr><td><button class="link" data-node="${n.ID}">${esc(componentTitle(n))}</button><small>${esc(componentTags(n))}</small></td><td>${esc(n.Version || "—")}</td><td>${n.Incoming?.length || 0}</td><td>${n.Outgoing?.length || 0}</td></tr>`).join("")}</tbody></table></div>
 <div class="tools gap"><span role="status">${list.length ? inv.offset + 1 : 0}–${inv.offset + slice.length} / ${list.length}</span>
 <button id="invPrev" ${!inv.offset ? "disabled" : ""}>${t("Anterior", "Previous")}</button><button id="invNext" ${inv.offset + 25 >= list.length ? "disabled" : ""}>${t("Siguiente", "Next")}</button></div>`;
    $("#invPrev").onclick = () => {
      inv.offset -= 25;
      rows();
      $("#invNext").focus();
    };
    $("#invNext").onclick = () => {
      inv.offset += 25;
      rows();
      $("#invPrev").focus();
    };
    all("[data-node]").forEach(
      (x) => (x.onclick = () => showNode(b, +x.dataset.node)),
    );
  }
  search.oninput = () => {
    inv.search = search.value;
    inv.offset = 0;
    rows();
  };
  $("#invFilter").onchange = (e) => {
    inv.filter = e.target.value;
    inv.offset = 0;
    rows();
  };
  rows();
}
function showNode(b, id) {
  inv.id = id;
  inv.left = inv.right = 0;
  inv.mode = "graph";
  inventoryPanel(b);
  $("#invFocus").focus();
}
function inventoryMap(b) {
  const n = b.Nodes[inv.id - 1];
  function branch(ids = [], key, title) {
    const start = inv[key];
    return `<div class="invBranch"><strong>${title} · ${ids.length}</strong>${
      ids
        .slice(start, start + 4)
        .map((id) => {
          const v = b.Nodes[id - 1];
          return `<button data-neighbor="${id}"><bdi>${esc(componentTitle(v))}</bdi><small>${esc(v.Version || "—")}</small></button>`;
        })
        .join("") || "<p>—</p>"
    }
 ${ids.length > 4 ? `<button data-side="${key}">${t("Más", "More")} · ${start + 1}–${Math.min(ids.length, start + 4)} / ${ids.length}</button>` : ""}</div>`;
  }
  $("#invBody").innerHTML =
    `<div class="tools"><label for="invFocus">${t("Componente central", "Focus component")}</label><select id="invFocus">${opts(
      b.Nodes.map((x) => [x.ID, componentTitle(x)]),
      n.ID,
    )}</select></div>
 <p class="small">${t("Usa las flechas del selector o Tab y Enter para seguir una relación.", "Use the selector arrows or Tab and Enter to follow an edge.")}</p>
 <div class="invGraph">${branch(n.Incoming || [], "left", t("Dependen de él", "Used by"))}<span aria-hidden="true">${n.Incoming?.length ? "→" : ""}</span>
 <div class="invCenter"><strong>${esc(componentTitle(n))}</strong><div>${esc(n.Version || "—")}</div><small>${esc(componentTags(n))}</small></div><span aria-hidden="true">${n.Outgoing?.length ? "→" : ""}</span>
 ${branch(n.Outgoing || [], "right", t("Depende de", "Depends on"))}</div>`;
  $("#invFocus").onchange = (e) => showNode(b, +e.target.value);
  all("[data-neighbor]").forEach(
    (x) => (x.onclick = () => showNode(b, +x.dataset.neighbor)),
  );
  all("[data-side]").forEach(
    (x) =>
      (x.onclick = () => {
        const key = x.dataset.side,
          ids = key === "left" ? n.Incoming : n.Outgoing;
        inv[key] = inv[key] + 4 >= ids.length ? 0 : inv[key] + 4;
        inventoryMap(b);
        $(`[data-side=${key}]`).focus();
      }),
  );
}

async function inventoryCompare() {
  const host = $("#invBody"),
    [a, b] = inv.slots,
    locale = lang;
  if (a.Demo !== b.Demo) {
    host.textContent = t(
      "Elige dos archivos locales o ambas demos para comparar.",
      "Choose two local files or both demos to compare.",
    );
    return;
  }
  host.textContent = t("Comparando…", "Comparing…");
  const d = await api().CompareInventories(a.Key, b.Key, locale);
  if (!host.isConnected) return;
  const states = {
    added: t("Altas", "Added"),
    removed: t("Bajas", "Removed"),
    changed: t("Otra versión", "Different version"),
    same: t("Misma versión", "Same version"),
    uncertain: t("Por revisar", "Uncertain"),
  };
  host.innerHTML = `<div class="line"><h2>${t("Identidades", "Identities")} · A → B</h2><button id="invPreview">${t("Vista previa de recuentos", "Preview counts")}</button></div>
 <p>${t("Se comparan tipo, grupo y nombre exactos. Una identidad repetida o dos componentes sin versiones comparables quedan por revisar. Los recuentos dependen de lo declarado.", "Matches require exact type, group and name. Duplicate identities or missing versions in matched pairs need review. Counts depend on the declared data.")}</p>
 <div id="invReport" hidden><pre class="invReport"></pre><div class="tools"><button class="primary" id="exportCounts">${t("Guardar recuentos en un TXT nuevo", "Save counts to a new TXT")}</button><button id="invCancel">${t("Cancelar", "Cancel")}</button></div></div>
 <div class="tools gap" id="invStates"></div><div class="invScroll" id="invDiff"></div>`;
  const report = $("#invReport"),
    save = $("#exportCounts");
  report.querySelector("pre").textContent = d.Preview;
  $("#invPreview").onclick = () => {
    report.hidden = false;
    save.focus();
  };
  $("#invCancel").onclick = () => {
    report.hidden = true;
    $("#invPreview").focus();
  };
  save.onclick = run(async () => {
    if (save.disabled || report.hidden || !host.isConnected) return;
    save.disabled = true;
    try {
      const saved = await api().ExportInventory(
        a.Key,
        b.Key,
        locale,
        d.Preview,
      );
      if (saved) {
        report.hidden = true;
        toast(
          t("Recuentos guardados y verificados.", "Counts saved and verified."),
        );
      }
    } finally {
      save.disabled = false;
    }
  });
  const keys = ["all", ...Object.keys(states)];
  $("#invStates").innerHTML = keys
    .map(
      (k) =>
        `<button data-status-inv="${k}">${states[k] || t("Todas", "All")} · ${k === "all" ? d.Rows.length : d.Rows.filter((r) => r.Status === k).length}</button>`,
    )
    .join("");
  function versions(ids, slot) {
    return (
      (ids || [])
        .map((id) => {
          const n = inv.slots[slot].Nodes[id - 1];
          return `<button class="link" data-inspect="${slot}" data-id="${id}">#${id} · ${esc(n.Version || "?")}</button>`;
        })
        .join("") || "—"
    );
  }
  function list(status = "all", offset = 0) {
    all("[data-status-inv]").forEach((x) =>
      x.setAttribute("aria-pressed", String(x.dataset.statusInv === status)),
    );
    const rows = d.Rows.filter((r) => status === "all" || r.Status === status);
    $("#invDiff").innerHTML =
      `<table><thead><tr><th>${t("Identidad", "Identity")}</th><th>A</th><th>B</th><th>${t("Resultado", "Result")}</th></tr></thead>
 <tbody>${rows
   .slice(offset, offset + 25)
   .map((r) => {
     const n = r.A?.length ? a.Nodes[r.A[0] - 1] : b.Nodes[r.B[0] - 1];
     return `<tr><td>${esc(n.Name)}<small>${esc(n.Type)} · ${esc(n.Group || "—")}</small></td><td>${versions(r.A, 0)}</td><td>${versions(r.B, 1)}</td><td>${states[r.Status]}</td></tr>`;
   })
   .join(
     "",
   )}</tbody></table><div class="tools gap"><span role="status">${rows.length ? offset + 1 : 0}–${Math.min(rows.length, offset + 25)} / ${rows.length}</span><button id="deltaPrev" ${offset === 0 ? "disabled" : ""}>${t("Anterior", "Previous")}</button><button id="deltaNext" ${offset + 25 >= rows.length ? "disabled" : ""}>${t("Siguiente", "Next")}</button></div>`;
    $("#deltaPrev").onclick = () => {
      list(status, offset - 25);
      $("#deltaNext").focus();
    };
    $("#deltaNext").onclick = () => {
      list(status, offset + 25);
      $("#deltaPrev").focus();
    };
    all("[data-inspect]").forEach(
      (x) =>
        (x.onclick = () => {
          resetInventory(+x.dataset.inspect);
          inv.id = +x.dataset.id;
          inv.mode = "graph";
          inventoryView();
          $("#invFocus").focus();
        }),
    );
  }
  all("[data-status-inv]").forEach(
    (x) => (x.onclick = () => list(x.dataset.statusInv)),
  );
  list();
}
