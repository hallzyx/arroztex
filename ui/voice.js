"use strict";
/* Local dictation. Audio is recorded here, turned into 16 kHz WAV and read by
   the bundled engine. It is never sent over the network. */
const voiceRate = 16000,
  voiceLimit = 120;
let recording = null,
  modelBytes = null;

window.runtime?.EventsOn("progress", (p) => {
  if (p.Phase !== "model" || !modelBytes) return;
  modelBytes(p.Bytes);
});

const megabytes = (n) => Math.round(n / 1e6);

function voiceWav(chunks, rate) {
  const total = chunks.reduce((n, c) => n + c.length, 0),
    input = new Float32Array(total);
  let at = 0;
  for (const c of chunks) {
    input.set(c, at);
    at += c.length;
  }
  const length = Math.min(
      Math.floor((total * voiceRate) / rate),
      voiceRate * voiceLimit,
    ),
    view = new DataView(new ArrayBuffer(44 + 2 * length));
  const text = (o, s) =>
    [...s].forEach((c, i) => view.setUint8(o + i, c.charCodeAt(0)));
  text(0, "RIFF");
  view.setUint32(4, 36 + 2 * length, true);
  text(8, "WAVEfmt ");
  view.setUint32(16, 16, true);
  view.setUint16(20, 1, true);
  view.setUint16(22, 1, true);
  view.setUint32(24, voiceRate, true);
  view.setUint32(28, 2 * voiceRate, true);
  view.setUint16(32, 2, true);
  view.setUint16(34, 16, true);
  text(36, "data");
  view.setUint32(40, 2 * length, true);
  // Each output sample averages the input samples it covers.
  const step = rate / voiceRate;
  for (let i = 0; i < length; i++) {
    const from = Math.floor(i * step),
      to = Math.max(from + 1, Math.floor((i + 1) * step));
    let sum = 0;
    for (let j = from; j < to && j < total; j++) sum += input[j];
    const v = Math.max(-1, Math.min(1, sum / (to - from)));
    view.setInt16(44 + 2 * i, v * 32767, true);
  }
  return new Uint8Array(view.buffer);
}

function base64(bytes) {
  let out = "";
  for (let i = 0; i < bytes.length; i += 0x8000)
    out += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
  return btoa(out);
}

async function openMic() {
  const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
  const context = new AudioContext(),
    source = context.createMediaStreamSource(stream),
    node = context.createScriptProcessor(4096, 1, 1),
    chunks = [];
  node.onaudioprocess = (e) =>
    chunks.push(new Float32Array(e.inputBuffer.getChannelData(0)));
  source.connect(node);
  node.connect(context.destination);
  return {
    chunks,
    rate: context.sampleRate,
    close() {
      node.onaudioprocess = null;
      source.disconnect();
      node.disconnect();
      stream.getTracks().forEach((track) => track.stop());
      context.close();
    },
  };
}

function stopRecording() {
  const r = recording;
  if (!r) return null;
  recording = null;
  clearInterval(r.timer);
  r.mic.close();
  r.reset();
  return r;
}

const micIcon = `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"><path d="M12 3a3 3 0 0 0-3 3v6a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3zM5 11a7 7 0 0 0 14 0M12 18v3"/></svg>`;

/* The model is downloaded only when the person accepts, where they need it. */
function offerVoice(anchor, info) {
  $(".voiceOffer")?.remove();
  const box = document.createElement("div");
  box.className = "voiceOffer";
  box.innerHTML = `<p>${t("Para usar la voz hace falta el modelo local", "Voice needs the local model")} (${megabytes(info.Size)} MB · ${esc(info.ModelName)} · ${esc(info.ModelLicense)}). ${t("Se descarga una vez desde", "Downloaded once from")} ${esc(info.DownloadOwner)}. ${t("Tu audio no sale del equipo.", "Your audio stays on this device.")}</p>
 <div class="tools"><button type="button" class="primary" id="getVoice">${t("Descargar modelo", "Download model")}</button><button type="button" id="noVoice">${t("Ahora no", "Not now")}</button></div><p class="small" role="status"></p>`;
  anchor.after(box);
  const status = box.querySelector("p.small"),
    get = box.querySelector("#getVoice"),
    no = box.querySelector("#noVoice");
  let loading = false;
  no.onclick = run(async () => {
    if (loading) await api().CancelDownload();
    box.remove();
  });
  get.onclick = run(async () => {
    loading = true;
    get.disabled = true;
    no.textContent = t("Cancelar", "Cancel");
    status.textContent = t("Conectando…", "Connecting…");
    modelBytes = (n) =>
      (status.textContent = `${t("Descargando", "Downloading")} ${megabytes(n)} / ${megabytes(info.Size)} MB`);
    try {
      await api().DownloadModel();
      box.innerHTML = `<p class="ok">${t("Modelo listo. Pulsa Hablar para dictar.", "Model ready. Press Speak to dictate.")}</p>`;
    } catch (e) {
      get.disabled = false;
      no.textContent = t("Ahora no", "Not now");
      throw e;
    } finally {
      loading = false;
      modelBytes = null;
    }
  });
}

/* Asked for in the installer: offer it once, on the first screen. */
async function voiceWelcome() {
  const info = await api().Speech();
  await api().ClearVoiceRequest();
  if (info.Engine && !info.Source) offerVoice($("header"), info);
}

/* Adds a dictation control under a text area. */
function attachMic(area) {
  const row = document.createElement("div");
  row.className = "voice";
  row.innerHTML = `<button type="button" class="mic">${micIcon}<span>${t("Hablar", "Speak")}</span></button><button type="button" class="link" hidden>${t("Descartar", "Discard")}</button><small role="status">${t("Voz local · el audio no sale de tu equipo", "Local voice · audio stays on your device")}</small>`;
  area.after(row);
  const [main, discard] = row.querySelectorAll("button"),
    status = row.querySelector("small"),
    idle = status.textContent;
  const label = main.querySelector("span");
  const reset = () => {
    label.textContent = t("Hablar", "Speak");
    discard.hidden = true;
    status.textContent = idle;
  };
  const finish = async () => {
    const r = stopRecording();
    if (!r) return;
    main.disabled = true;
    status.textContent = t(
      "Transcribiendo en tu equipo…",
      "Transcribing on your device…",
    );
    try {
      const said = await api().Transcribe(
        base64(voiceWav(r.mic.chunks, r.mic.rate)),
        lang,
      );
      if (!area.isConnected) return;
      area.value = [area.value.trim(), said].filter(Boolean).join(" ");
      area.dispatchEvent(new Event("input", { bubbles: true }));
      area.focus();
    } finally {
      main.disabled = false;
      reset();
    }
  };
  discard.onclick = () => stopRecording();
  main.onclick = run(async () => {
    if (recording?.row === row) return finish();
    if (recording) return;
    const info = await api().Speech();
    if (!info.Engine || !navigator.mediaDevices?.getUserMedia)
      return toast(
        t(
          "El dictado no está disponible en esta instalación. Por ahora funciona en Windows.",
          "Dictation is not available in this installation. It currently works on Windows.",
        ),
      );
    if (!info.Source) return offerVoice(row, info);
    let mic;
    try {
      mic = await openMic();
    } catch {
      return toast(
        t(
          "No se pudo usar el micrófono. Revisa el permiso del sistema.",
          "Cannot use the microphone. Check the system permission.",
        ),
      );
    }
    const started = Date.now();
    recording = { row, mic, reset };
    label.textContent = t("Detener y transcribir", "Stop and transcribe");
    discard.hidden = false;
    const tick = () => {
      // Leaving the screen discards the recording and releases the microphone.
      if (!row.isConnected) return stopRecording();
      const seconds = Math.floor((Date.now() - started) / 1000);
      status.textContent = `${t("Grabando", "Recording")} ${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
      if (seconds >= voiceLimit) run(finish)();
    };
    tick();
    recording.timer = setInterval(tick, 500);
  });
}

/* Settings: reuse the Hex model or download it, only when asked. */
async function voiceSettings(host) {
  const info = await api().Speech();
  if (!host.isConnected) return;
  const head = `<h2>${t("Voz local", "Local voice")}</h2><p>${esc(info.ModelName)} · ${esc(info.ModelLicense)} · ${megabytes(info.Size)} MB</p>`;
  const engine = info.Engine
    ? ""
    : `<p class="notice">${t("Esta instalación no incluye el motor de voz.", "This installation does not include the voice engine.")}</p>`;
  if (info.Source === "hex")
    host.innerHTML = `${head}${engine}<p class="ok">${t("Ya incluido: se usa el modelo que descargó Hex. No se descarga otra vez.", "Already included: the model downloaded by Hex is used. Nothing is downloaded again.")}</p>`;
  else if (info.Source === "app")
    host.innerHTML = `${head}${engine}<p class="ok">${t("Modelo descargado y verificado.", "Model downloaded and verified.")}</p><button class="danger" id="removeModel">${t("Eliminar modelo", "Remove model")}</button>`;
  else
    host.innerHTML = `${head}${engine}<label class="har-option"><input type="checkbox" id="wantModel"> ${t("Descargar el modelo de voz local desde", "Download the local voice model from")} ${esc(info.DownloadOwner)} (${megabytes(info.Size)} MB)</label>
 <div class="tools"><button class="primary" id="getModel" disabled>${t("Descargar", "Download")}</button><button id="stopModel" hidden>${t("Cancelar", "Cancel")}</button></div><p class="small" id="modelStatus" role="status"></p>`;
  const q = (s) => host.querySelector(s);
  if (q("#removeModel"))
    q("#removeModel").onclick = run(async () => {
      await api().RemoveModel();
      await voiceSettings(host);
    });
  if (!q("#getModel")) return;
  q("#wantModel").onchange = (e) =>
    (q("#getModel").disabled = !e.target.checked);
  q("#stopModel").onclick = run(() => api().CancelDownload());
  q("#getModel").onclick = run(async () => {
    q("#getModel").disabled = true;
    q("#stopModel").hidden = false;
    modelBytes = (n) => {
      const el = q("#modelStatus");
      if (el)
        el.textContent = `${t("Descargando", "Downloading")} ${megabytes(n)} / ${megabytes(info.Size)} MB`;
    };
    q("#modelStatus").textContent = t("Conectando…", "Connecting…");
    try {
      await api().DownloadModel();
    } finally {
      modelBytes = null;
      await voiceSettings(host);
    }
  });
}
