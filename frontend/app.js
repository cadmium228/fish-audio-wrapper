(() => {
  "use strict";

  const backend = window.go?.main?.App;
  const byId = (id) => document.getElementById(id);
  const elements = {
    form: byId("generate-form"),
    source: byId("source-text"),
    sourceError: byId("source-error"),
    characterCount: byId("character-count"),
    instructions: byId("instructions"),
    instructionsDetails: byId("instructions-details"),
    model: byId("model-input"),
    modelOptions: byId("model-options"),
    modelHint: byId("model-hint"),
    modelError: byId("model-error"),
    refreshModels: byId("refresh-models"),
    voiceSearch: byId("voice-search"),
    voiceSelect: byId("voice-select"),
    voiceHint: byId("voice-hint"),
    moreVoices: byId("more-voices"),
    format: byId("format-select"),
    formatHint: byId("format-hint"),
    speedRange: byId("speed-range"),
    speedNumber: byId("speed-number"),
    wordTiming: byId("word-timing"),
    timingState: byId("timing-state"),
    generate: byId("generate-button"),
    cancel: byId("cancel-button"),
    retry: byId("retry-generation"),
    connection: byId("connection-status"),
    connectionLabel: byId("connection-label"),
    openApi: byId("open-api-dialog"),
    apiDialog: byId("api-dialog"),
    apiForm: byId("api-form"),
    apiKey: byId("api-key-input"),
    rememberKey: byId("remember-key"),
    closeApi: byId("close-api-dialog"),
    toggleKey: byId("toggle-key-visibility"),
    keyVisibilityIcon: byId("key-visibility-icon"),
    keyVisibilityLabel: byId("key-visibility-label"),
    connect: byId("connect-button"),
    forgetKey: byId("forget-api-key"),
    apiError: byId("api-form-error"),
    resultBadge: byId("result-badge"),
    resultEmpty: byId("result-empty"),
    resultLoading: byId("result-loading"),
    resultReady: byId("result-ready"),
    resultError: byId("result-error"),
    resultErrorMessage: byId("result-error-message"),
    resultMeta: byId("result-meta"),
    audio: byId("audio-player"),
    pcmNotice: byId("pcm-notice"),
    saveAudio: byId("save-audio"),
    saveTimings: byId("save-timings"),
    timingsPanel: byId("timings-panel"),
    timingsTitle: byId("timings-title"),
    timingWords: byId("timing-words"),
    timingPosition: byId("timing-position"),
    toastRegion: byId("toast-region"),
    announcer: byId("announcer"),
    bridgeError: byId("bridge-error"),
  };

  const state = {
    models: [],
    defaultModel: "",
    voices: [],
    voiceId: "",
    voiceTitle: "",
    voicePage: 1,
    voiceHasMore: false,
    voiceTotal: 0,
    voiceRequest: 0,
    hasApiKey: false,
    keySaved: false,
    generating: false,
    result: null,
    audioUrl: "",
    activeTiming: -1,
    searchTimer: 0,
    preferencesTimer: 0,
    spinnerTimer: 0,
  };

  function errorText(error) {
    if (error instanceof Error) return error.message;
    if (error && typeof error.message === "string") return error.message;
    return String(error || "Неизвестная ошибка");
  }

  function isCancellation(error) {
    const message = errorText(error).toLowerCase();
    return message.includes("context canceled") || message.includes("cancelled") || message.includes("отмен");
  }

  function announce(message) {
    elements.announcer.textContent = "";
    window.setTimeout(() => { elements.announcer.textContent = message; }, 30);
  }

  function plural(number, forms) {
    const n = Math.abs(number) % 100;
    const n1 = n % 10;
    if (n > 10 && n < 20) return forms[2];
    if (n1 > 1 && n1 < 5) return forms[1];
    if (n1 === 1) return forms[0];
    return forms[2];
  }

  function base64Size(encoded) {
    if (!encoded) return 0;
    const padding = encoded.endsWith("==") ? 2 : (encoded.endsWith("=") ? 1 : 0);
    return Math.max(0, Math.floor(encoded.length * 3 / 4) - padding);
  }

  function formatBytes(bytes) {
    if (!Number.isFinite(bytes) || bytes < 0) return "";
    if (bytes < 1024) return `${bytes} Б`;
    const units = ["КБ", "МБ", "ГБ"];
    let value = bytes / 1024;
    let unit = units[0];
    for (let index = 1; index < units.length && value >= 1024; index += 1) {
      value /= 1024;
      unit = units[index];
    }
    return `${new Intl.NumberFormat("ru-RU", { maximumFractionDigits: 1 }).format(value)} ${unit}`;
  }

  function formatSeconds(seconds) {
    return Number(seconds).toFixed(2).replace(".", ",");
  }

  function formatDuration(seconds) {
    if (!Number.isFinite(seconds)) return "";
    const minutes = Math.floor(seconds / 60);
    const rest = Math.floor(seconds % 60);
    return `${minutes}:${String(rest).padStart(2, "0")}`;
  }

  function setPending(button, pending) {
    button.classList.toggle("is-pending", pending);
    button.disabled = pending;
    button.setAttribute("aria-busy", String(pending));
  }

  function showToast(message, type = "info") {
    const toast = document.createElement("div");
    toast.className = "toast";
    toast.dataset.type = type;

    const icon = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    icon.setAttribute("class", "icon");
    icon.setAttribute("aria-hidden", "true");
    const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", type === "error" ? "#icon-alert" : "#icon-check");
    icon.append(use);

    const text = document.createElement("span");
    text.textContent = message;

    const close = document.createElement("button");
    close.className = "icon-button";
    close.type = "button";
    close.setAttribute("aria-label", "Закрыть уведомление");
    close.innerHTML = '<svg class="icon" aria-hidden="true"><use href="#icon-x"/></svg>';

    toast.append(icon, text, close);
    elements.toastRegion.replaceChildren(toast);

    let timer = 0;
    const remove = () => {
      window.clearTimeout(timer);
      if (toast.isConnected) toast.remove();
    };
    const schedule = () => {
      window.clearTimeout(timer);
      timer = window.setTimeout(remove, 5000);
    };
    close.addEventListener("click", remove);
    toast.addEventListener("mouseenter", () => window.clearTimeout(timer));
    toast.addEventListener("mouseleave", schedule);
    toast.addEventListener("focusin", () => window.clearTimeout(timer));
    toast.addEventListener("focusout", schedule);
    schedule();
  }

  async function api(method, ...args) {
    if (!backend || typeof backend[method] !== "function") {
      throw new Error("Связь с backend недоступна. Перезапустите приложение.");
    }
    return backend[method](...args);
  }

  function updateCharacterCount() {
    const count = Array.from(elements.source.value).length;
    elements.characterCount.textContent = `${count} ${plural(count, ["символ", "символа", "символов"])}`;
    elements.source.removeAttribute("aria-invalid");
    elements.sourceError.hidden = true;
  }

  function updateRange() {
    const value = Number(elements.speedRange.value);
    const progress = ((value - 0.5) / 1.5) * 100;
    elements.speedRange.style.setProperty("--range-progress", `${progress}%`);
    elements.speedRange.setAttribute("aria-valuetext", `${formatSeconds(value)} раза`);
    if (document.activeElement !== elements.speedNumber) {
      elements.speedNumber.value = String(value);
    }
  }

  function updateFormatHint() {
    const hints = {
      mp3: "128 кбит/с по умолчанию.",
      wav: "Несжатый звук, большой размер файла.",
      opus: "Эффективное сжатие для потокового звука.",
      pcm: "Сырые данные: сохранение есть, плеера нет.",
    };
    elements.formatHint.textContent = hints[elements.format.value] || "";
  }

  function selectedVoice() {
    const option = elements.voiceSelect.selectedOptions[0];
    return { id: option?.value || "", title: option?.dataset.title || "" };
  }

  function readPreferences() {
    const voice = selectedVoice();
    return {
      model: elements.model.value.trim(),
      voiceId: voice.id,
      voiceTitle: voice.title,
      format: elements.format.value,
      speed: Number(elements.speedRange.value),
      wordTiming: elements.wordTiming.checked,
      instructions: elements.instructions.value.trim(),
    };
  }

  function schedulePreferencesSave() {
    if (!backend) return;
    window.clearTimeout(state.preferencesTimer);
    state.preferencesTimer = window.setTimeout(async () => {
      try {
        await api("SavePreferences", readPreferences());
      } catch (error) {
        showToast(`Настройки не сохранены: ${errorText(error)}`, "error");
      }
    }, 450);
  }

  function renderModels() {
    elements.modelOptions.replaceChildren();
    for (const model of state.models) {
      const option = document.createElement("option");
      option.value = model.id;
      elements.modelOptions.append(option);
    }
  }

  function renderVoiceOptions() {
    const selected = selectedVoice();
    const selectedId = selected.id || state.voiceId;
    const selectedTitle = selected.title || state.voiceTitle;
    elements.voiceSelect.replaceChildren();

    const defaultOption = document.createElement("option");
    defaultOption.value = "";
    defaultOption.textContent = "Голос по умолчанию Fish Audio";
    elements.voiceSelect.append(defaultOption);

    const hasSelected = state.voices.some((voice) => voice.id === selectedId);
    if (selectedId && !hasSelected) {
      const savedOption = document.createElement("option");
      savedOption.value = selectedId;
      savedOption.dataset.title = selectedTitle || selectedId;
      savedOption.textContent = `${selectedTitle || selectedId} · сохранённый`;
      elements.voiceSelect.append(savedOption);
    }

    for (const voice of state.voices) {
      const option = document.createElement("option");
      option.value = voice.id;
      option.dataset.title = voice.title;
      const languages = Array.isArray(voice.languages) ? voice.languages.join(", ").toUpperCase() : "";
      option.textContent = languages ? `${voice.title} · ${languages}` : voice.title;
      elements.voiceSelect.append(option);
    }
    elements.voiceSelect.value = selectedId;
    if (elements.voiceSelect.value !== selectedId) elements.voiceSelect.value = "";
    state.voiceId = elements.voiceSelect.value;
    state.voiceTitle = selectedVoice().title;
  }

  function syncConnection() {
    elements.connection.dataset.state = state.hasApiKey ? "online" : "offline";
    elements.connectionLabel.textContent = state.hasApiKey
      ? (state.keySaved ? "API подключён · ключ сохранён" : "API подключён · на сеанс")
      : "Ключ не добавлен";
    elements.voiceSearch.disabled = !state.hasApiKey || state.generating;
    elements.voiceSelect.disabled = !state.hasApiKey || state.generating;
    elements.voiceSearch.placeholder = state.hasApiKey ? "Найти в библиотеке…" : "Добавьте API-ключ…";
    elements.forgetKey.hidden = !state.hasApiKey;
    if (!state.hasApiKey) {
      state.voices = [];
      state.voiceHasMore = false;
      renderVoiceOptions();
      elements.moreVoices.hidden = true;
      elements.voiceHint.textContent = "Добавьте API-ключ, чтобы загрузить библиотеку.";
    }
  }

  function applyState(next) {
    const preferences = next.preferences || {};
    state.models = Array.isArray(next.models) ? next.models : [];
    state.defaultModel = next.defaultModel || "";
    state.hasApiKey = Boolean(next.hasApiKey);
    state.keySaved = Boolean(next.keySaved);
    state.voiceId = preferences.voiceId || "";
    state.voiceTitle = preferences.voiceTitle || "";
    elements.model.value = preferences.model || state.defaultModel;
    elements.format.value = preferences.format || "mp3";
    elements.speedRange.value = String(preferences.speed || 1);
    elements.speedNumber.value = String(preferences.speed || 1);
    elements.wordTiming.checked = Boolean(preferences.wordTiming);
    elements.instructions.value = preferences.instructions || "";
    elements.instructionsDetails.open = Boolean(preferences.instructions);
    elements.timingState.textContent = elements.wordTiming.checked ? "Вкл" : "Выкл";
    elements.rememberKey.checked = state.keySaved;
    renderModels();
    renderVoiceOptions();
    updateRange();
    updateFormatHint();
    syncConnection();
  }

  async function refreshModels() {
    if (elements.refreshModels.disabled) return;
    setPending(elements.refreshModels, true);
    elements.modelHint.textContent = "Обновляем каталог из OpenAPI…";
    try {
      const models = await api("RefreshModels");
      state.models = Array.isArray(models) ? models : [];
      const latest = await api("GetState");
      state.defaultModel = latest.defaultModel || state.defaultModel;
      if (!elements.model.value.trim()) elements.model.value = state.defaultModel;
      renderModels();
      const count = state.models.length;
      elements.modelHint.textContent = `${count} ${plural(count, ["модель", "модели", "моделей"])} · обновлено ${new Intl.DateTimeFormat("ru-RU", { hour: "2-digit", minute: "2-digit" }).format(new Date())}`;
    } catch (error) {
      elements.modelHint.textContent = "Не удалось обновить каталог. ID модели можно ввести вручную.";
      showToast(`Каталог моделей: ${errorText(error)}`, "error");
    } finally {
      setPending(elements.refreshModels, false);
    }
  }

  async function loadVoices(page = 1, append = false) {
    if (!state.hasApiKey) return;
    const requestId = ++state.voiceRequest;
    const query = elements.voiceSearch.value.trim();
    elements.moreVoices.disabled = true;
    elements.voiceHint.textContent = append ? "Загружаем следующую страницу…" : "Загружаем голоса…";
    try {
      const result = await api("SearchVoices", query, page);
      if (requestId !== state.voiceRequest) return;
      const items = Array.isArray(result.items) ? result.items : [];
      state.voices = append ? [...state.voices, ...items] : items;
      state.voicePage = page;
      state.voiceTotal = Number(result.total) || state.voices.length;
      state.voiceHasMore = Boolean(result.hasMore);
      renderVoiceOptions();
      elements.moreVoices.hidden = !state.voiceHasMore;
      elements.voiceHint.textContent = `Найдено: ${state.voiceTotal}. Загружено: ${state.voices.length}.`;
    } catch (error) {
      if (requestId !== state.voiceRequest) return;
      elements.voiceHint.textContent = "Не удалось загрузить голоса. Нажмите Enter в поле поиска для повторной попытки.";
      showToast(`Библиотека голосов: ${errorText(error)}`, "error");
    } finally {
      if (requestId === state.voiceRequest) {
        elements.moreVoices.disabled = false;
      }
    }
  }

  function setResultBadge(mode, label) {
    elements.resultBadge.dataset.state = mode;
    elements.resultBadge.textContent = label;
  }

  function setFormGenerating(generating) {
    state.generating = generating;
    setPending(elements.generate, generating);
    elements.cancel.hidden = !generating;
    elements.cancel.disabled = false;
    elements.source.disabled = generating;
    elements.instructions.disabled = generating;
    elements.model.disabled = generating;
    elements.format.disabled = generating;
    elements.speedRange.disabled = generating;
    elements.speedNumber.disabled = generating;
    elements.wordTiming.disabled = generating;
    elements.refreshModels.disabled = generating;
    elements.moreVoices.disabled = generating;
    elements.openApi.disabled = generating;
    syncConnection();
  }

  function clearAudio() {
    elements.audio.pause();
    elements.audio.removeAttribute("src");
    elements.audio.load();
    if (state.audioUrl) {
      URL.revokeObjectURL(state.audioUrl);
      state.audioUrl = "";
    }
  }

  function setActiveTiming(index) {
    if (index === state.activeTiming) return;
    const buttons = elements.timingWords.children;
    if (state.activeTiming >= 0 && buttons[state.activeTiming]) {
      buttons[state.activeTiming].classList.remove("is-active");
      buttons[state.activeTiming].removeAttribute("aria-current");
    }
    state.activeTiming = index;
    if (index >= 0 && buttons[index]) {
      const button = buttons[index];
      button.classList.add("is-active");
      button.setAttribute("aria-current", "true");
      button.scrollIntoView({ block: "nearest", inline: "nearest" });
      const timing = state.result?.timings[index];
      if (timing) {
        elements.timingPosition.textContent = `${formatSeconds(timing.start)}–${formatSeconds(timing.end)} с · ${timing.text}`;
      }
    }
  }

  function updateActiveTiming() {
    const timings = state.result?.timings || [];
    if (!timings.length || !Number.isFinite(elements.audio.currentTime)) return;
    const time = elements.audio.currentTime;
    let low = 0;
    let high = timings.length - 1;
    let found = -1;
    while (low <= high) {
      const middle = (low + high) >> 1;
      const timing = timings[middle];
      if (time < timing.start) high = middle - 1;
      else if (time >= timing.end) low = middle + 1;
      else {
        found = middle;
        break;
      }
    }
    setActiveTiming(found);
    if (found === -1 && elements.audio.ended) {
      elements.timingPosition.textContent = "Воспроизведение завершено.";
    }
  }

  function renderTimings(result) {
    const timings = Array.isArray(result.timings) ? result.timings : [];
    elements.timingWords.replaceChildren();
    state.activeTiming = -1;
    elements.saveTimings.disabled = timings.length === 0;
    elements.timingsPanel.hidden = timings.length === 0;
    if (!timings.length) return;

    elements.timingsTitle.textContent = `Word Timing · ${timings.length} ${plural(timings.length, ["слово", "слова", "слов"])}`;
    const hint = elements.timingsPanel.querySelector(".timings-content > .field-hint");
    hint.textContent = result.extension === "pcm"
      ? "Время указано в секундах. Переход по словам недоступен для PCM без плеера."
      : "Нажмите на слово, чтобы перейти к его началу. Время указано в секундах.";

    timings.forEach((timing, index) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "timing-word";
      button.disabled = result.extension === "pcm";
      button.setAttribute("aria-label", `Перейти к ${formatSeconds(timing.start)} секунды: ${timing.text}`);

      const word = document.createElement("span");
      word.textContent = timing.text;
      const start = document.createElement("small");
      start.textContent = formatSeconds(timing.start);
      button.append(word, start);
      button.addEventListener("click", () => {
        if (result.extension === "pcm") return;
        elements.audio.currentTime = timing.start;
        setActiveTiming(index);
      });
      elements.timingWords.append(button);
    });
    elements.timingPosition.textContent = "Выберите слово или запустите воспроизведение.";
  }

  function updateResultMeta() {
    if (!state.result) return;
    const result = state.result;
    const parts = [String(result.extension || "").toUpperCase(), formatBytes(base64Size(result.audioBase64))];
    const duration = Number.isFinite(result.duration) ? result.duration : elements.audio.duration;
    if (Number.isFinite(duration)) parts.push(formatDuration(duration));
    if (result.timings?.length) parts.push(`${result.timings.length} ${plural(result.timings.length, ["метка", "метки", "меток"])}`);
    else if (readPreferences().wordTiming) parts.push("Fish Audio не вернул тайминги для этого текста");
    elements.resultMeta.textContent = parts.filter(Boolean).join(" · ");
  }

  function renderResult(result) {
    state.result = result;
    clearAudio();
    elements.resultLoading.hidden = true;
    elements.resultEmpty.hidden = true;
    elements.resultError.hidden = true;
    elements.resultReady.hidden = false;
    elements.saveAudio.disabled = false;
    elements.audio.hidden = result.extension === "pcm";
    elements.pcmNotice.hidden = result.extension !== "pcm";

    if (result.extension !== "pcm") {
      const binary = atob(result.audioBase64 || "");
      const bytes = new Uint8Array(binary.length);
      for (let index = 0; index < binary.length; index += 1) bytes[index] = binary.charCodeAt(index);
      const blob = new Blob([bytes], { type: result.mime || "application/octet-stream" });
      state.audioUrl = URL.createObjectURL(blob);
      elements.audio.src = state.audioUrl;
    }

    setResultBadge("ready", "Готово");
    renderTimings(result);
    updateResultMeta();
    announce("Аудио создано. Плеер доступен в разделе результатов.");
  }

  function validateGeneration() {
    if (!elements.source.value.trim()) {
      elements.source.setAttribute("aria-invalid", "true");
      elements.sourceError.hidden = false;
      elements.source.focus();
      return false;
    }
    if (!elements.model.value.trim()) {
      elements.model.setAttribute("aria-invalid", "true");
      elements.modelError.hidden = false;
      elements.model.focus();
      return false;
    }
    const speed = Number(elements.speedRange.value);
    if (!Number.isFinite(speed) || speed < 0.5 || speed > 2) {
      elements.speedNumber.focus();
      showToast("Скорость должна быть от 0,50× до 2,00×.", "error");
      return false;
    }
    return true;
  }

  async function generate() {
    if (state.generating || !validateGeneration()) return;
    if (!state.hasApiKey) {
      openApiDialog();
      return;
    }

    setFormGenerating(true);
    elements.resultError.hidden = true;
    elements.resultEmpty.hidden = true;
    elements.resultLoading.hidden = Boolean(state.result);
    elements.resultReady.hidden = !state.result;
    setResultBadge("loading", "Создаём…");
    const spinner = elements.resultLoading.querySelector(".spinner");
    spinner.classList.remove("is-visible");
    state.spinnerTimer = window.setTimeout(() => spinner.classList.add("is-visible"), 200);
    announce("Создаём аудио.");

    const request = {
      text: elements.source.value,
      instructions: elements.instructions.value,
      model: elements.model.value.trim(),
      voiceId: selectedVoice().id,
      voiceTitle: selectedVoice().title,
      format: elements.format.value,
      speed: Number(elements.speedRange.value),
      wordTiming: elements.wordTiming.checked,
    };

    try {
      const result = await api("Generate", request);
      renderResult(result);
    } catch (error) {
      elements.resultLoading.hidden = true;
      elements.resultReady.hidden = !state.result;
      elements.resultEmpty.hidden = Boolean(state.result);
      if (isCancellation(error)) {
        setResultBadge(state.result ? "ready" : "empty", state.result ? "Готово" : "Пусто");
        showToast("Генерация отменена. Текст и настройки сохранены.");
        announce("Генерация отменена.");
      } else {
        setResultBadge("error", "Ошибка");
        elements.resultErrorMessage.textContent = `${errorText(error)}. Проверьте настройки и попробуйте ещё раз.`;
        elements.resultError.hidden = false;
        announce("Не удалось создать аудио.");
      }
    } finally {
      window.clearTimeout(state.spinnerTimer);
      setFormGenerating(false);
    }
  }

  function openApiDialog() {
    elements.apiKey.value = "";
    elements.apiKey.type = "password";
    elements.keyVisibilityLabel.textContent = "Показать";
    elements.keyVisibilityIcon.setAttribute("href", "#icon-eye");
    elements.apiError.hidden = true;
    elements.rememberKey.checked = state.keySaved;
    elements.forgetKey.hidden = !state.hasApiKey;
    if (!elements.apiDialog.open) elements.apiDialog.showModal();
    elements.apiKey.focus();
  }

  async function connect(event) {
    event.preventDefault();
    const key = elements.apiKey.value.trim();
    if (!key) {
      elements.apiKey.setAttribute("aria-invalid", "true");
      elements.apiError.textContent = "Введите API-ключ Fish Audio.";
      elements.apiError.hidden = false;
      elements.apiKey.focus();
      return;
    }

    setPending(elements.connect, true);
    elements.apiError.hidden = true;
    try {
      const next = await api("Connect", key, elements.rememberKey.checked);
      applyState(next);
      elements.apiDialog.close();
      showToast(state.keySaved ? "API подключён, ключ сохранён в системном хранилище." : "API подключён на текущий сеанс.", "success");
      announce("Fish Audio подключён.");
      refreshModels();
      loadVoices();
    } catch (error) {
      elements.apiError.textContent = `Не удалось подключиться: ${errorText(error)}`;
      elements.apiError.hidden = false;
      elements.apiKey.focus();
    } finally {
      setPending(elements.connect, false);
    }
  }

  async function saveResult(kind) {
    const method = kind === "audio" ? "SaveAudio" : "SaveTimings";
    const button = kind === "audio" ? elements.saveAudio : elements.saveTimings;
    button.disabled = true;
    try {
      const path = await api(method);
      if (path) showToast(`${kind === "audio" ? "Аудио" : "Timings"} сохранено: ${path}`, "success");
    } catch (error) {
      showToast(`Не удалось сохранить: ${errorText(error)}`, "error");
    } finally {
      button.disabled = kind === "timings" && !(state.result?.timings?.length);
    }
  }

  function bindEvents() {
    elements.source.addEventListener("input", updateCharacterCount);
    elements.model.addEventListener("input", () => {
      elements.model.removeAttribute("aria-invalid");
      elements.modelError.hidden = true;
    });
    elements.model.addEventListener("change", schedulePreferencesSave);
    elements.instructions.addEventListener("change", schedulePreferencesSave);
    elements.format.addEventListener("change", () => {
      updateFormatHint();
      schedulePreferencesSave();
    });
    elements.wordTiming.addEventListener("change", () => {
      elements.timingState.textContent = elements.wordTiming.checked ? "Вкл" : "Выкл";
      schedulePreferencesSave();
    });
    elements.speedRange.addEventListener("input", () => {
      updateRange();
      schedulePreferencesSave();
    });
    elements.speedNumber.addEventListener("change", () => {
      const value = Math.min(2, Math.max(0.5, Number(elements.speedNumber.value) || 1));
      elements.speedNumber.value = String(value);
      elements.speedRange.value = String(value);
      updateRange();
      schedulePreferencesSave();
    });
    elements.voiceSelect.addEventListener("change", () => {
      state.voiceId = selectedVoice().id;
      state.voiceTitle = selectedVoice().title;
      schedulePreferencesSave();
    });
    elements.voiceSearch.addEventListener("input", () => {
      window.clearTimeout(state.searchTimer);
      state.searchTimer = window.setTimeout(() => loadVoices(), 350);
    });
    elements.voiceSearch.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        event.preventDefault();
        window.clearTimeout(state.searchTimer);
        loadVoices();
      }
    });
    elements.moreVoices.addEventListener("click", () => loadVoices(state.voicePage + 1, true));
    elements.refreshModels.addEventListener("click", refreshModels);
    elements.form.addEventListener("submit", (event) => {
      event.preventDefault();
      generate();
    });
    elements.form.addEventListener("keydown", (event) => {
      if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
        event.preventDefault();
        elements.form.requestSubmit();
      }
    });
    elements.cancel.addEventListener("click", async () => {
      elements.cancel.disabled = true;
      try {
        await api("CancelGeneration");
      } catch (error) {
        showToast(`Не удалось отменить запрос: ${errorText(error)}`, "error");
        elements.cancel.disabled = false;
      }
    });
    elements.retry.addEventListener("click", () => elements.form.requestSubmit());
    elements.saveAudio.addEventListener("click", () => saveResult("audio"));
    elements.saveTimings.addEventListener("click", () => saveResult("timings"));
    elements.audio.addEventListener("timeupdate", updateActiveTiming);
    elements.audio.addEventListener("seeked", updateActiveTiming);
    elements.audio.addEventListener("loadedmetadata", updateResultMeta);
    elements.audio.addEventListener("error", () => {
      if (elements.audio.getAttribute("src")) showToast("Плеер не смог прочитать это аудио. Сохраните файл и попробуйте другой проигрыватель.", "error");
    });
    elements.openApi.addEventListener("click", openApiDialog);
    elements.closeApi.addEventListener("click", () => elements.apiDialog.close());
    elements.apiDialog.addEventListener("toggle", () => {
      document.documentElement.classList.toggle("dialog-open", elements.apiDialog.open);
    });
    elements.apiForm.addEventListener("submit", connect);
    elements.apiKey.addEventListener("input", () => {
      elements.apiKey.removeAttribute("aria-invalid");
      elements.apiError.hidden = true;
    });
    elements.toggleKey.addEventListener("click", () => {
      const show = elements.apiKey.type === "password";
      elements.apiKey.type = show ? "text" : "password";
      elements.keyVisibilityLabel.textContent = show ? "Скрыть" : "Показать";
      elements.keyVisibilityIcon.setAttribute("href", show ? "#icon-eye-off" : "#icon-eye");
    });
    elements.forgetKey.addEventListener("click", async () => {
      if (!window.confirm("Удалить API-ключ из приложения и системного хранилища?")) return;
      try {
        await api("ForgetAPIKey");
        state.hasApiKey = false;
        state.keySaved = false;
        syncConnection();
        elements.apiDialog.close();
        showToast("API-ключ удалён.");
      } catch (error) {
        elements.apiError.textContent = errorText(error);
        elements.apiError.hidden = false;
      }
    });
    window.addEventListener("beforeunload", () => {
      window.clearTimeout(state.searchTimer);
      window.clearTimeout(state.spinnerTimer);
      if (state.audioUrl) URL.revokeObjectURL(state.audioUrl);
    });
  }

  async function init() {
    bindEvents();
    updateCharacterCount();
    updateRange();
    updateFormatHint();

    if (!backend) {
      elements.bridgeError.hidden = false;
      document.querySelectorAll("[data-requires-backend]").forEach((control) => { control.disabled = true; });
      return;
    }

    try {
      const initial = await api("GetState");
      applyState(initial);
      if (initial.startupError) showToast(initial.startupError, "error");
      await refreshModels();
      if (state.hasApiKey) await loadVoices();
    } catch (error) {
      elements.bridgeError.hidden = false;
      elements.bridgeError.querySelector("p").textContent = errorText(error);
      showToast(`Не удалось запустить приложение: ${errorText(error)}`, "error");
    }
  }

  init();
})();
