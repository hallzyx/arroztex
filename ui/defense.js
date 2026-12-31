"use strict";
/* Defense: incident response from logs, and the catalog of small tools. */
let incident = null,
  incidentDone = new Set(),
  toolID = "headers",
  toolInput = "",
  toolResult = null,
  integrity = null;

/* Synthetic attack with documentation addresses, to practice safely. */
function sampleAttack() {
  const lines = [];
  let second = 0;
  const web = (ip, method, path, status, agent = "Mozilla/5.0") => {
    const at = `10/Jan/2026:09:${String((second / 60) | 0).padStart(2, "0")}:${String(second % 60).padStart(2, "0")} +0000`;
    second++;
    lines.push(
      `${ip} - - [${at}] "${method} ${path} HTTP/1.1" ${status} 100 "-" "${agent}"`,
    );
  };
  web("192.0.2.10", "GET", "/", 200);
  for (let i = 0; i < 45; i++) web("203.0.113.9", "GET", "/ruta" + i, 404);
  web("203.0.113.9", "GET", "/.env", 200);
  web("203.0.113.9", "GET", "/items?q=1'%20or%20'1'='1", 200);
  for (let i = 0; i < 12; i++) web("198.51.100.4", "POST", "/login", 401);
  web("198.51.100.4", "POST", "/login", 302);
  return lines.join("\n");
}

const levelName = (l) => (l === "OK" ? "OK" : label(l));
const pill = (l) => `<span class="pill ${l}">${levelName(l)}</span>`;

const phases = () => ({
  contener: t("1. Contener", "1. Contain"),
  rotar: t("2. Cambiar claves", "2. Rotate secrets"),
  reparar: t("3. Reparar", "3. Repair"),
  verificar: t("4. Comprobar", "4. Verify"),
});

function incidentPanel() {
  const i = incident;
  if (!i) return "";
  const sources = i.Sources.length
    ? i.Sources.map(
        (s) =>
          `<article class="edit"><div class="line"><b class="mono">${esc(s.Address)}</b>${pill(s.Level)}</div>
 <p class="small">${s.Requests} ${t("peticiones", "requests")} · ${s.Errors} ${t("con error", "failed")} · ${esc(s.First)} → ${esc(s.Last)}</p>
 ${s.Signals.map((v) => `<p><b>${esc(v.Title)}</b> (${v.Count}). ${esc(v.Why)}</p><pre class="info">${v.Examples.map(esc).join("\n")}</pre>`).join("")}</article>`,
      ).join("")
    : `<p class="notice">${t("No encontré señales de ataque en este registro. No demuestra que no lo haya habido.", "No attack signals in this log. That does not prove there was no attack.")}</p>`;
  let phase = "";
  const plan = i.Plan.map((s, n) => {
    const head =
      s.Phase === phase ? "" : `<h3>${esc(phases()[s.Phase] || s.Phase)}</h3>`;
    phase = s.Phase;
    return `${head}<article class="edit"><label class="har-option"><input type="checkbox" data-done="${n}" ${incidentDone.has(n) ? "checked" : ""}> ${esc(s.Title)}</label>
 <p>${esc(s.Why)}</p><p class="small"><b>${t("Qué cambia", "What changes")}:</b> ${esc(s.Changes)}</p>
 ${s.Command ? `<pre class="after">${esc(s.Command)}</pre><div class="tools"><button data-copy="${n}">${t("Copiar comando", "Copy command")}</button></div>` : ""}
 ${s.Undo ? `<p class="small">${t("Para deshacer", "To undo")}: <span class="mono">${esc(s.Undo)}</span></p>` : ""}</article>`;
  }).join("");
  const serious = i.Sources.filter((x) => x.Level === "Alta").length;
  return `<section class="panel" id="found" tabindex="-1"><h2>${t("Qué pasó", "What happened")}</h2>
 ${i.Plan.length ? `<div class="next"><span><b>${t("Orígenes con señales", "Sources with signals")}: ${i.Sources.length}</b> · ${t("graves", "serious")}: ${serious}</span><button class="primary" id="toPlan">${t("Ver qué hacer", "See what to do")}</button></div>` : ""}
 <p>${esc(i.Name)} · ${i.Parsed} ${t("líneas leídas", "lines read")}${i.Skipped ? ` · ${i.Skipped} ${t("no reconocidas", "unrecognized")}` : ""} · ${esc(i.From)} → ${esc(i.To)}</p>
 ${sources}
 ${i.Others ? `<p class="small">${i.Others} ${t("orígenes sin señales no se muestran.", "sources without signals are not shown.")}</p>` : ""}
 ${i.Timeline.length ? `<details><summary>${t("Línea de tiempo", "Timeline")} (${i.Timeline.length})</summary>${i.Timeline.map((m) => `<p class="small">${pill(m.Level)} ${esc(m.Time)} · <span class="mono">${esc(m.Source)}</span> · ${esc(m.Text)}</p>`).join("")}</details>` : ""}
 </section>
 ${
   i.Plan.length
     ? `<section class="panel" id="response"><h2>${t("Plan de respuesta", "Response plan")}</h2>
 <p class="notice">${t("ArrozTex no ejecuta nada ni toca tu servidor. Revisa cada paso y ejecútalo tú.", "ArrozTex runs nothing and does not touch your server. Review each step and run it yourself.")}</p>${plan}
 <div class="tools"><button class="primary" id="exportIncident">${t("Exportar informe del incidente", "Export incident report")}</button><button id="toAgent">${t("Pasar a mi agente", "Send to my agent")}</button><button id="repairCode">${t("Reparar el código con el agente", "Repair the code with the agent")}</button></div></section>`
     : ""
 }`;
}

function quarantineView() {
  page.innerHTML = `<div class="heading"><div><h1>${t("Respuesta a ataques", "Attack response")}</h1><p>${t("Trae el registro de tu servidor. Verás qué pasó y qué hacer, en orden.", "Bring your server log. See what happened and what to do, in order.")}</p></div></div>
 <section class="panel"><h2>${t("1. Carga el registro", "1. Load the log")}</h2>
 <p class="small">${t("Sirven los accesos de Nginx o Apache, JSON por líneas y accesos SSH (auth.log). Se lee en tu equipo y no se envía a nadie.", "Nginx or Apache access logs, JSON lines and SSH logins (auth.log). It is read on your computer and sent to no one.")}</p>
 <div class="tools"><button class="primary" id="openLog">${t("Abrir archivo de registro", "Open log file")}</button><button id="sampleLog">${t("Probar con un ataque simulado", "Try a simulated attack")}</button></div>
 <details><summary>${t("O pega las líneas", "Or paste the lines")}</summary><form id="pasteLog"><textarea id="logText" rows="6" required spellcheck="false"></textarea><button>${t("Analizar", "Analyze")}</button></form></details>
 </section>${incidentPanel()}`;
  const use = async (call) => {
    const result = await call();
    if (!result?.Parsed) return;
    incident = result;
    incidentDone = new Set();
    if (view === "quarantine") {
      quarantineView();
      $("#found").scrollIntoView?.({ block: "start" });
      $("#found").focus({ preventScroll: true });
    }
  };
  $("#openLog").onclick = run(() => use(() => api().AnalyzeLogFile(lang)));
  $("#sampleLog").onclick = run(() =>
    use(() => api().AnalyzeLogText(sampleAttack(), lang)),
  );
  $("#pasteLog").onsubmit = (e) => {
    e.preventDefault();
    run(() => use(() => api().AnalyzeLogText($("#logText").value, lang)))();
  };
  all("[data-done]").forEach(
    (b) =>
      (b.onchange = () =>
        b.checked
          ? incidentDone.add(+b.dataset.done)
          : incidentDone.delete(+b.dataset.done)),
  );
  all("[data-copy]").forEach(
    (b) =>
      (b.onclick = run(async () => {
        await navigator.clipboard.writeText(
          incident.Plan[+b.dataset.copy].Command,
        );
        toast(t("Comando copiado.", "Command copied."));
      })),
  );
  if ($("#exportIncident"))
    $("#exportIncident").onclick = run(async () => {
      if (await api().ExportIncident(lang))
        toast(t("Informe guardado.", "Report saved."));
    });
  if ($("#toPlan"))
    $("#toPlan").onclick = () =>
      $("#response").scrollIntoView?.({ block: "start" });
  if ($("#toAgent")) $("#toAgent").onclick = openBridge;
  if ($("#repairCode")) $("#repairCode").onclick = openAgent;
}

/* Text tools share one screen: explain, paste or try an example, read. */
function textTools() {
  return {
    headers: {
      name: t("Cabeceras de tu web", "Your site headers"),
      when: t(
        "Para saber si tu sitio le pide al navegador las protecciones básicas.",
        "To know whether your site asks the browser for basic protections.",
      ),
      how: t(
        "En el navegador: F12, Red, elige tu página y copia las cabeceras de respuesta.",
        "In the browser: F12, Network, pick your page and copy the response headers.",
      ),
      sample:
        "Server: nginx/1.18.0\nSet-Cookie: session=abc; Path=/\nAccess-Control-Allow-Origin: *\nContent-Type: text/html",
      call: (v) => api().CheckHeaders(v, lang),
    },
    mail: {
      name: t("Correo sospechoso", "Suspicious email"),
      when: t(
        "Para revisar si un correo viene de quien dice.",
        "To check whether an email comes from who it says.",
      ),
      how: t(
        "En tu correo elige «Mostrar original» y pega el inicio del mensaje.",
        "In your mail choose “Show original” and paste the top of the message.",
      ),
      sample:
        "From: Banco <avisos@banco.example>\nReply-To: cobros@otro.example\nSubject: Verifica tu cuenta\nAuthentication-Results: mx.example; spf=fail; dkim=none",
      call: (v) => api().CheckMailHeaders(v, lang),
    },
    indicators: {
      name: t("Extraer indicadores", "Extract indicators"),
      when: t(
        "Para sacar direcciones, dominios y huellas de una alerta y compartirlos sin que se puedan pulsar.",
        "To pull addresses, domains and hashes from an alert and share them unclickable.",
      ),
      how: t(
        "Pega el texto de la alerta, el correo o las notas.",
        "Paste the alert, email or notes.",
      ),
      sample:
        "El equipo contactó http://descarga.example.test/a.bin desde 203.0.113.9.\nSHA256 e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      call: (v) => api().ExtractIndicators(v, lang),
    },
    token: {
      name: t("Revisar un token JWT", "Check a JWT"),
      when: t(
        "Para ver qué lleva dentro un token de sesión y si caduca.",
        "To see what a session token carries and whether it expires.",
      ),
      how: t(
        "Pega el token. Se decodifica en tu equipo; no uses uno de producción si puedes evitarlo.",
        "Paste the token. It is decoded on your computer; avoid production tokens when you can.",
      ),
      sample:
        "eyJhbGciOiJub25lIn0.eyJ1c2VyIjoiYW5hIiwicGFzc3dvcmQiOiJlamVtcGxvIn0.",
      call: (v) => api().InspectToken(v, lang),
    },
  };
}

function resultPanel(r) {
  if (!r) return "";
  return `<section class="panel" role="status"><h2>${esc(r.Summary)}</h2>${r.Checks.map(
    (c) =>
      `<article class="edit"><div class="line"><b>${esc(c.Title)}</b>${pill(c.Level)}</div>${c.Detail ? `<pre class="info">${esc(c.Detail)}</pre>` : ""}${c.Fix ? `<p>${esc(c.Fix)}</p>` : ""}</article>`,
  ).join(
    "",
  )}${r.Output ? `<details><summary>${t("Texto para copiar", "Text to copy")}</summary><pre class="info">${esc(r.Output)}</pre></details>` : ""}</section>`;
}

function toolView() {
  const tool = textTools()[toolID];
  page.innerHTML = `<div class="heading"><div><h1>${tool.name}</h1><p>${tool.when}</p></div><button id="allTools">${t("← Herramientas", "← Tools")}</button></div>
 <section class="panel"><form id="toolForm"><label class="field" for="toolText">${tool.how}</label><textarea id="toolText" rows="8" required spellcheck="false"></textarea>
 <div class="tools"><button class="primary">${t("Revisar", "Check")}</button><button type="button" id="toolSample">${t("Probar con un ejemplo", "Try an example")}</button></div></form></section>${resultPanel(toolResult)}`;
  $("#toolText").value = toolInput;
  $("#toolText").oninput = (e) => (toolInput = e.target.value);
  const check = async () => {
    const id = toolID;
    toolResult = null;
    const result = await tool.call(toolInput);
    if (view !== "tool" || id !== toolID) return;
    toolResult = result;
    toolView();
  };
  $("#toolForm").onsubmit = (e) => {
    e.preventDefault();
    run(check)();
  };
  $("#toolSample").onclick = run(async () => {
    toolInput = tool.sample;
    $("#toolText").value = toolInput;
    await check();
  });
  $("#allTools").onclick = () => render("tools");
}

function integrityView() {
  const i = integrity;
  const list = (title, names) =>
    names.length
      ? `<h3>${title} · ${names.length}</h3><pre class="info">${names.slice(0, 200).map(esc).join("\n")}</pre>`
      : "";
  const changed = i && i.Added.length + i.Changed.length + i.Removed.length;
  page.innerHTML = `<div class="heading"><div><h1>${t("Integridad de archivos", "File integrity")}</h1><p>${t("Para saber si alguien añadió, cambió o borró archivos en una carpeta.", "To know whether someone added, changed or removed files in a folder.")}</p></div><button id="allTools">${t("← Herramientas", "← Tools")}</button></div>
 <section class="panel"><p>${t("La primera vez se toma una foto de la carpeta. La siguiente vez que la elijas, verás qué cambió. La foto se guarda en este equipo.", "The first time takes a snapshot of the folder. The next time you choose it, you see what changed. The snapshot stays on this computer.")}</p>
 <div class="tools"><button class="primary" id="watch">${t("Elegir carpeta", "Choose folder")}</button></div></section>
 ${
   !i
     ? ""
     : `<section class="panel" role="status"><h2>${esc(i.Folder)} · ${i.Total} ${t("archivos", "files")}</h2>
 ${
   i.First
     ? `<p class="notice">${t("Foto guardada. Vuelve a elegir esta carpeta cuando quieras comparar.", "Snapshot saved. Choose this folder again to compare.")}</p>`
     : `<p class="notice">${changed ? t("Hay cambios desde la foto del", "Changes since the snapshot of") : t("Sin cambios desde la foto del", "No changes since the snapshot of")} ${esc(i.Before)}.</p>
 ${list(t("Nuevos", "Added"), i.Added)}${list(t("Modificados", "Changed"), i.Changed)}${list(t("Borrados", "Removed"), i.Removed)}
 ${changed ? `<div class="tools"><button id="accept">${t("Dar por buenos y guardar nueva foto", "Accept and save new snapshot")}</button></div>` : ""}`
 }
 ${i.Skipped ? `<p class="small">${i.Skipped} ${t("elementos omitidos (node_modules, historial de Git, enlaces o ilegibles).", "items skipped (node_modules, Git history, links or unreadable).")}</p>` : ""}</section>`
 }`;
  $("#allTools").onclick = () => render("tools");
  $("#watch").onclick = run(async () => {
    $("#watch").disabled = true;
    try {
      const result = await api().CheckIntegrity(lang);
      if (result?.Folder) integrity = result;
    } finally {
      if (view === "integrity") integrityView();
    }
  });
  if ($("#accept"))
    $("#accept").onclick = run(async () => {
      await api().SaveSnapshot();
      integrity = null;
      toast(t("Nueva foto guardada.", "New snapshot saved."));
      integrityView();
    });
}

/* Every tool in one place, grouped by what the person needs. */
function toolsView() {
  const card = (attr, name, text) =>
    `<button class="toolcard" ${attr}><b>${name}</b><small>${text}</small></button>`;
  const text = (id) => {
    const x = textTools()[id];
    return card(`data-tool="${id}"`, x.name, x.when);
  };
  page.innerHTML = `<div class="heading"><div><h1>${t("Herramientas", "Tools")}</h1><p>${t("Todas funcionan en tu equipo, sin IA. Cada una trae un ejemplo para probar.", "All work on your computer, without AI. Each has an example to try.")}</p></div></div>
 <h2>${t("Me están atacando o sospecho", "I am under attack, or suspect it")}</h2><div class="toolgrid">
 ${card('data-go="quarantine"', t("Respuesta a ataques", "Attack response"), t("Analiza el registro y arma un plan.", "Analyze the log and get a plan."))}
 ${card('data-go="integrity"', t("Integridad de archivos", "File integrity"), t("Qué se añadió, cambió o borró.", "What was added, changed or removed."))}
 ${text("indicators")}${text("mail")}</div>
 <h2>${t("Quiero revisar antes de publicar", "Review before publishing")}</h2><div class="toolgrid">
 ${card('data-go="start"', t("Revisar código", "Review code"), t("Carpeta, repositorio o archivo.", "Folder, repository or file."))}
 ${text("headers")}${text("token")}
 ${card('data-go="inventory"', t("Inventario de componentes", "Component inventory"), t("Qué dependencias usas y qué cambió.", "Your dependencies and what changed."))}</div>
 <h2>${t("Voy a compartir algo", "I am about to share something")}</h2><div class="toolgrid">
 ${card('data-go="redact"', t("Limpiar texto", "Redact text"), t("Quita claves y datos de un texto o JSON.", "Remove keys and data from text or JSON."))}
 ${card('data-go="har"', t("Limpiar captura HAR", "Redact HAR capture"), t("Quita sesiones de una captura del navegador.", "Remove sessions from a browser capture."))}</div>
 <h2>${t("Quiero corregir con mi agente", "Fix with my agent")}</h2><div class="toolgrid">
 ${card('data-go="bridge"', t("Continuar en mi agente", "Continue in my agent"), t("Claude Code, Codex, Cursor: copiar o conectar.", "Claude Code, Codex, Cursor: copy or connect."))}</div>`;
  all("[data-go]").forEach((b) => (b.onclick = () => render(b.dataset.go)));
  all("[data-tool]").forEach(
    (b) =>
      (b.onclick = () => {
        toolID = b.dataset.tool;
        toolInput = "";
        toolResult = null;
        render("tool");
      }),
  );
}

/* Hand the work to the person's own agent. ArrozTex only writes text. */
let link = null;

function openBridge() {
  link = null;
  render("bridge");
}

function bridgeView() {
  const hasCode = !!cur,
    hasIncident = !!incident;
  page.innerHTML = `<div class="heading"><div><h1>${t("Continuar en mi agente", "Continue in my agent")}</h1><p>${t("ArrozTex encuentra y comprueba. Tu agente (Claude Code, Codex, Cursor u otro) corrige.", "ArrozTex finds and checks. Your agent (Claude Code, Codex, Cursor or another) fixes.")}</p></div><button id="allTools">${t("← Herramientas", "← Tools")}</button></div>
 <section class="panel"><h2>${t("Opción 1 · Copiar y pegar", "Option 1 · Copy and paste")}</h2>
 ${
   hasCode || hasIncident
     ? `<p>${t("Revisa el texto y pégalo en tu agente. Incluye nombres de archivo y líneas, no su contenido.", "Read the text and paste it into your agent. It includes file names and lines, not their contents.")}</p>
 ${hasCode ? `<label class="har-option"><input type="checkbox" id="withCode" checked> ${t("Señales pendientes de", "Pending signals of")} ${esc(display(cur))}</label>` : ""}
 ${hasIncident ? `<label class="har-option"><input type="checkbox" id="withIncident" checked> ${t("Incidente analizado (sin líneas del registro)", "Analyzed incident (without log lines)")}</label>` : ""}
 <textarea id="brief" rows="10" readonly aria-label="${t("Texto para tu agente", "Text for your agent")}"></textarea>
 <div class="tools"><button class="primary" id="copyBrief">${t("Copiar para mi agente", "Copy for my agent")}</button><button id="saveBrief">${t("Guardar como archivo", "Save as a file")}</button></div>`
     : `<p class="notice">${t("Todavía no hay nada que enviar. Revisa código o analiza un registro.", "Nothing to send yet. Review code or analyze a log.")}</p><div class="tools"><button data-go="start">${t("Revisar código", "Review code")}</button><button data-go="quarantine">${t("Analizar un registro", "Analyze a log")}</button></div>`
 }</section>
 <section class="panel"><h2>${t("Opción 2 · Conectar (MCP)", "Option 2 · Connect (MCP)")}</h2>
 <p>${t("Tu agente pide la revisión y, después de corregir, pide comprobar. Solo lee la carpeta que elijas: no edita ni ejecuta nada.", "Your agent asks for the review and, after fixing, asks to verify. It only reads the folder you choose: it edits and runs nothing.")}</p>
 <p class="small">${t("Lo que tu agente lea lo recibe su proveedor de IA.", "Whatever your agent reads goes to its AI provider.")}</p>
 <div class="tools"><button class="primary" id="pickFolder">${t("Elegir carpeta", "Choose folder")}</button></div>
 ${
   link
     ? `<p><b>${t("Carpeta", "Folder")}:</b> <span class="mono">${esc(link.Folder)}</span></p>
 ${[
   [
     "Claude",
     "Claude Code",
     t(
       "Ejecútalo una vez en la terminal (PowerShell en Windows).",
       "Run it once in a terminal (PowerShell on Windows).",
     ),
   ],
   [
     "Codex",
     "Codex",
     t("Ejecútalo una vez en la terminal.", "Run it once in a terminal."),
   ],
   [
     "Cursor",
     "Cursor",
     t("Pégalo en .cursor/mcp.json.", "Paste it into .cursor/mcp.json."),
   ],
 ]
   .map(
     ([key, name, how]) =>
       `<h3>${name}</h3><p class="small">${how}</p><pre class="after">${esc(link[key])}</pre><div class="tools"><button data-link="${key}">${t("Copiar", "Copy")} · ${name}</button></div>`,
   )
   .join("")}
 <p class="notice">${t("Luego dile a tu agente: «Usa arroztex para revisar, corrige con mi aprobación y verifica».", "Then tell your agent: “Use arroztex to review, fix with my approval and verify.”")}</p>`
     : ""
 }</section>`;
  $("#allTools").onclick = () => render("tools");
  all("[data-go]").forEach((b) => (b.onclick = () => render(b.dataset.go)));
  const choice = () => [
    $("#withCode")?.checked ? cur.Key : 0,
    cur ? [...cur.done] : [],
    !!$("#withIncident")?.checked,
    lang,
  ];
  if ($("#brief")) {
    const refresh = run(async () => {
      const box = $("#brief"),
        picked = choice(),
        ready = !!(picked[0] || picked[2]);
      $("#copyBrief").disabled = $("#saveBrief").disabled = true;
      box.value = ready ? await api().AgentBrief(...picked) : "";
      if ($("#brief") === box)
        $("#copyBrief").disabled = $("#saveBrief").disabled = !box.value;
    });
    all("#withCode,#withIncident").forEach((b) => (b.onchange = refresh));
    $("#copyBrief").onclick = run(async () => {
      await navigator.clipboard.writeText($("#brief").value);
      toast(
        t("Copiado. Pégalo en tu agente.", "Copied. Paste it in your agent."),
      );
    });
    $("#saveBrief").onclick = run(async () => {
      if (await api().SaveBrief(...choice()))
        toast(t("Archivo guardado.", "File saved."));
    });
    refresh();
  }
  const connect = async (pick) => {
    const found = await api().AgentConnection(cur?.Key || 0, pick, lang);
    if (view !== "bridge" || !found?.Folder || found.Folder === link?.Folder)
      return;
    link = found;
    bridgeView();
  };
  $("#pickFolder").onclick = run(() => connect(true));
  all("[data-link]").forEach(
    (b) =>
      (b.onclick = run(async () => {
        await navigator.clipboard.writeText(link[b.dataset.link]);
        toast(t("Copiado.", "Copied."));
      })),
  );
  // A review of a local folder already tells which folder to connect.
  if (!link) run(() => connect(false))();
}
