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
    instructionState: byId("instruction-state"),
    autoplay: byId("autoplay"),
    instructionsDetails: byId("instructions-details"),
    speakerInsert: byId("speaker-insert"),
    speakerInsertButtons: byId("speaker-insert-buttons"),
    modelSelect: byId("model-select"),
    manualModelToggle: byId("manual-model-toggle"),
    manualModelGroup: byId("manual-model-group"),
    manualModelInput: byId("manual-model-input"),
    modelHint: byId("model-hint"),
    modelError: byId("model-error"),
    refreshModels: byId("refresh-models"),
    voicePicker: byId("voice-picker"),
    copyVoiceId: byId("copy-voice-id"),
    voicePickerAvatar: byId("voice-picker-avatar"),
    voicePickerName: byId("voice-picker-name"),
    voicePickerHint: byId("voice-picker-hint"),
    singleVoiceGroup: byId("single-voice-group"),
    multiSpeakerToggle: byId("multi-speaker-toggle"),
    multiSpeakerState: byId("multi-speaker-state"),
    speakersGroup: byId("speakers-group"),
    speakerList: byId("speaker-list"),
    addSpeaker: byId("add-speaker"),
    format: byId("format-select"),
    formatHint: byId("format-hint"),
    speedRange: byId("speed-range"),
    speedNumber: byId("speed-number"),
    wordTiming: byId("word-timing"),
    timingState: byId("timing-state"),
    generate: byId("generate-button"),
    generateLabel: byId("generate-label"),
    cancel: byId("cancel-button"),
    retry: byId("retry-generation"),
    connection: byId("connection-status"),
    connectionLabel: byId("connection-label"),
    themeToggle: byId("theme-toggle"),
    themeIcon: byId("theme-icon"),
    themeColor: byId("theme-color"),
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
    voiceDialog: byId("voice-library-dialog"),
    voiceDialogTitleHint: byId("voice-library-subtitle"),
    voiceDialogBody: byId("voice-dialog-body"),
    closeVoiceDialog: byId("close-voice-library"),
    librarySearch: byId("library-voice-search"),
    libraryRefresh: byId("library-refresh"),
    libraryStatus: byId("library-status"),
    libraryRetry: byId("library-retry"),
    libraryReset: byId("library-reset"),
    profileForm: byId("profile-form"),
    profileId: byId("profile-id"),
    profileHint: byId("profile-hint"),
    libraryScopeButtons: Array.from(document.querySelectorAll("[data-library-scope]")),
    libraryFilterToggle: byId("library-filter-toggle"),
    libraryFilters: byId("library-filters"),
    librarySourceFilters: byId("library-source-filters"),
    sourceFilterButtons: Array.from(document.querySelectorAll("[data-source-filter]")),
    libraryLanguageFilters: byId("library-language-filters"),
    filterGender: byId("filter-gender"),
    filterAge: byId("filter-age"),
    filterCategory: byId("filter-category"),
    clearVoiceFilters: byId("clear-voice-filters"),
    voiceGrid: byId("voice-grid"),
    libraryState: byId("library-state"),
    libraryStateTitle: byId("library-state-title"),
    libraryStateText: byId("library-state-text"),
    libraryDefault: byId("library-default"),
    previewAudio: byId("voice-preview-audio"),
    openCloneDialog: byId("open-clone-dialog"),
    cloneDialog: byId("clone-dialog"),
    cloneForm: byId("clone-form"),
    cloneName: byId("clone-name"),
    cloneDescription: byId("clone-description"),
    chooseCloneSamples: byId("choose-clone-samples"),
    cloneFileList: byId("clone-file-list"),
    cloneSamplesError: byId("clone-samples-error"),
    cloneEnhance: byId("clone-enhance"),
    cloneGenerateSample: byId("clone-generate-sample"),
    cloneError: byId("clone-form-error"),
    cloneSubmit: byId("clone-submit"),
    cancelClone: byId("cancel-clone"),
    closeCloneDialog: byId("close-clone-dialog"),
    resultBadge: byId("result-badge"),
    resultPanel: byId("result-panel"),
    resultActions: byId("result-actions"),
    resultEmptyHint: byId("result-empty-hint"),
    resultEmpty: byId("result-empty"),
    resultLoading: byId("result-loading"),
    resultReady: byId("result-ready"),
    resultError: byId("result-error"),
    resultErrorMessage: byId("result-error-message"),
    resultMeta: byId("result-meta"),
    audio: byId("audio-player"),
    audioPlayerShell: byId("audio-player-shell"),
    playerToggle: byId("player-toggle"),
    playerToggleIcon: byId("player-toggle-icon"),
    playerCurrent: byId("player-current"),
    playerSeek: byId("player-seek"),
    playerDuration: byId("player-duration"),
    playerMute: byId("player-mute"),
    playerMuteIcon: byId("player-mute-icon"),
    pcmNotice: byId("pcm-notice"),
    saveAudio: byId("save-audio"),
    saveTimings: byId("save-timings"),
    saveTimingsLabel: byId("save-timings-label"),
    timingExport: byId("timing-export"),
    timingFormat: byId("timing-format"),
    copyTiming: byId("copy-timing"),
    timingsPanel: byId("timings-panel"),
    timingsTitle: byId("timings-title"),
    timingWords: byId("timing-words"),
    timingPosition: byId("timing-position"),
    toastRegion: byId("toast-region"),
    announcer: byId("announcer"),
    bridgeError: byId("bridge-error"),
  };

  const THEME_KEY = "fish-wrapper-theme";
  const PROFILE_KEY = "fish-wrapper-likes-profile";
  const AUTOPLAY_KEY = "fish-wrapper-autoplay";
  const THEMES = ["system", "light", "dark"];
  const state = {
    models: [],
    defaultModel: "",
    model: "",
    manualModel: false,
    voiceId: "",
    voiceTitle: "",
    voiceCoverImage: "",
    multiSpeaker: false,
    speakers: [],
    hasApiKey: false,
    keySaved: false,
    generating: false,
    result: null,
    audioUrl: "",
    activeTiming: -1,
    selectedTiming: null,
    timingFrame: 0,
    theme: readThemePreference(),
    searchTimer: 0,
    preferencesTimer: 0,
    spinnerTimer: 0,
    library: {
      profileId: readLocal(PROFILE_KEY),
      target: null,
      scope: "public",
      items: [],
      page: 1,
      total: 0,
      hasMore: false,
      request: 0,
      loading: false,
      languages: [],
      selectedLanguages: [],
      sources: [],
      gender: "",
      age: "",
      category: "",
      pendingScope: "",
    },
    clone: {
      files: [],
      choosing: false,
      pending: false,
    },
    preview: {
      id: "",
      playing: false,
      loading: false,
    },
  };

  function createIcon(reference, className = "icon") {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("class", className);
    svg.setAttribute("aria-hidden", "true");
    const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
    use.setAttribute("href", reference);
    svg.append(use);
    return svg;
  }

  function setIcon(use, reference) {
    if (use) use.setAttribute("href", reference);
  }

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

  function base64Size(encoded) {
    if (!encoded) return 0;
    const padding = encoded.endsWith("==") ? 2 : (encoded.endsWith("=") ? 1 : 0);
    return Math.max(0, Math.floor(encoded.length * 3 / 4) - padding);
  }

  function formatSeconds(seconds) {
    return Number(seconds).toFixed(2).replace(".", ",");
  }

  function formatDuration(seconds) {
    if (!Number.isFinite(seconds) || seconds < 0) return "0:00";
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

    const icon = createIcon(type === "error" ? "#icon-alert" : "#icon-check");
    const text = document.createElement("span");
    text.textContent = message;

    const close = document.createElement("button");
    close.className = "icon-button";
    close.type = "button";
    close.setAttribute("aria-label", "Закрыть уведомление");
    close.append(createIcon("#icon-x"));

    toast.append(icon, text, close);
    // Native modal dialogs render above the document, including fixed elements.
    const modal = [elements.apiDialog, elements.cloneDialog, elements.voiceDialog].find((dialog) => dialog.open);
    const host = modal || document.body;
    if (host !== elements.toastRegion.parentElement) host.append(elements.toastRegion);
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

  function readLocal(key) {
    try {
      return localStorage.getItem(key) || "";
    } catch (error) {
      return "";
    }
  }

  function writeLocal(key, value) {
    try {
      if (value) localStorage.setItem(key, value);
      else localStorage.removeItem(key);
    } catch (error) {
      showToast("Не удалось сохранить настройку на этом компьютере.", "error");
    }
  }

  function readThemePreference() {
    const stored = readLocal(THEME_KEY);
    return THEMES.includes(stored) ? stored : "system";
  }

  async function copyText(value, confirmation) {
    if (!value) return;
    try {
      if (window.runtime?.ClipboardSetText) {
        const copied = await window.runtime.ClipboardSetText(value);
        if (copied === false) throw new Error();
      } else {
        await navigator.clipboard.writeText(value);
      }
      showToast(confirmation, "success");
    } catch (error) {
      showToast("Буфер обмена недоступен. Скопируйте выделенный текст вручную.", "error");
      const field = document.createElement("input");
      field.type = "text";
      field.readOnly = true;
      field.value = value;
      field.setAttribute("aria-label", "Текст для копирования");
      elements.toastRegion.querySelector(".toast > span").append(field);
      field.focus();
      field.select();
    }
  }

  function createCopyVoiceButton(voice) {
    const button = document.createElement("button");
    button.className = "icon-button copy-voice";
    button.type = "button";
    button.title = `Скопировать ID голоса «${voice.title}»`;
    button.setAttribute("aria-label", button.title);
    button.append(createIcon("#icon-copy"));
    button.disabled = state.generating;
    button.addEventListener("click", () => copyText(voice.id, "ID голоса скопирован"));
    return button;
  }

  function applyTheme(preference, persist = false) {
    state.theme = THEMES.includes(preference) ? preference : "system";
    const systemDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
    const dark = state.theme === "dark" || (state.theme === "system" && systemDark);
    document.documentElement.dataset.theme = dark ? "dark" : "";
    if (!dark) document.documentElement.removeAttribute("data-theme");
    const background = getComputedStyle(document.documentElement).getPropertyValue("--bg").trim();
    if (background) elements.themeColor.setAttribute("content", background);

    const labels = {
      system: ["#icon-monitor", "Тема: системная. Переключить на светлую"],
      light: ["#icon-sun", "Тема: светлая. Переключить на тёмную"],
      dark: ["#icon-moon", "Тема: тёмная. Переключить на системную"],
    };
    const [icon, label] = labels[state.theme];
    setIcon(elements.themeIcon, icon);
    elements.themeToggle.setAttribute("aria-label", label);
    elements.themeToggle.title = label;

    if (persist) writeLocal(THEME_KEY, state.theme === "system" ? "" : state.theme);
  }

  function cycleTheme() {
    const index = THEMES.indexOf(state.theme);
    applyTheme(THEMES[(index + 1) % THEMES.length], true);
  }

  function updateCharacterCount() {
    const text = elements.source.value;
    const count = Array.from(text).length;
    const words = text.replace(/<\|speaker:\s*\d+\|>/g, " ").match(/\S+/gu)?.length || 0;
    const wordCount = words ? `${words} ${plural(words, ["слово", "слова", "слов"])} · ` : "";
    elements.characterCount.textContent = `${wordCount}${count} ${plural(count, ["символ", "символа", "символов"])}`;
    elements.source.removeAttribute("aria-invalid");
    elements.sourceError.textContent = "Введите текст для озвучки.";
    elements.sourceError.hidden = true;
  }

  function syncInstructions() {
    const enabled = Boolean(elements.instructions.value.trim());
    elements.instructionState.textContent = enabled ? "Добавлены" : "Необязательно";
    elements.instructionState.classList.toggle("is-enabled", enabled);
  }

  function syncTimingOption() {
    const enabled = elements.wordTiming.checked;
    elements.timingState.textContent = enabled ? "Вкл" : "Выкл";
    elements.resultEmptyHint.textContent = enabled
      ? "После генерации можно будет сохранить метки в JSON или субтитры в SRT и VTT."
      : "Включите тайминги слов, если нужны субтитры.";
  }

  function updateRange() {
    const value = Number(elements.speedRange.value);
    const progress = ((value - 0.5) / 1.5) * 100;
    elements.speedRange.style.setProperty("--range-progress", `${progress}%`);
    elements.speedRange.setAttribute("aria-valuetext", formatSeconds(value));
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
    elements.autoplay.closest("label").hidden = elements.format.value === "pcm";
  }

  function currentModel() {
    return state.manualModel ? elements.manualModelInput.value.trim() : state.model.trim();
  }

  function renderModelOptions() {
    elements.modelSelect.replaceChildren();
    if (state.models.length === 0) {
      const loading = document.createElement("option");
      loading.value = "";
      loading.textContent = "Каталог не загружен";
      loading.disabled = true;
      elements.modelSelect.append(loading);
    } else {
      for (const model of state.models) {
        const option = document.createElement("option");
        option.value = model.id;
        option.textContent = model.id;
        elements.modelSelect.append(option);
      }
    }

    const manualOption = document.createElement("option");
    manualOption.value = "__manual__";
    manualOption.textContent = "Ввести другой ID…";
    elements.modelSelect.append(manualOption);

    if (!state.model && state.defaultModel) state.model = state.defaultModel;
    if (!state.model && state.models.length > 0) {
      state.model = state.defaultModel || state.models[0].id;
    }
    const modelInCatalog = state.models.some((model) => model.id === state.model);
    if (state.model && state.models.length > 0 && !modelInCatalog) {
      state.manualModel = true;
    }
    if (!state.models.length && state.model) state.manualModel = true;

    if (state.manualModel) {
      elements.modelSelect.value = "__manual__";
      if (!elements.manualModelInput.value) elements.manualModelInput.value = state.model;
    } else if (modelInCatalog) {
      elements.modelSelect.value = state.model;
    } else if (state.models.length > 0) {
      elements.modelSelect.value = "";
    }
    elements.manualModelGroup.hidden = !state.manualModel;
    elements.manualModelToggle.setAttribute("aria-expanded", String(state.manualModel));
    elements.manualModelToggle.textContent = state.manualModel ? "Выбрать из каталога" : "Ввести ID вручную";
  }

  function setVoice(id, title, coverImage) {
    state.voiceId = id || "";
    state.voiceTitle = title || "";
    state.voiceCoverImage = coverImage || "";
    renderVoicePicker();
  }

  function fillAvatar(container, title, coverImage) {
    container.replaceChildren();
    if (coverImage) {
      const image = document.createElement("img");
      image.src = coverImage;
      image.alt = "";
      image.loading = "lazy";
      image.decoding = "async";
      image.referrerPolicy = "no-referrer";
      image.addEventListener("error", () => {
        // Keep the preview button when an external cover is unavailable.
        image.replaceWith(createIcon("#icon-mic"));
      }, { once: true });
      container.append(image);
      return;
    }
    if (title) {
      const initial = document.createElement("span");
      initial.className = "voice-initial";
      initial.textContent = Array.from(title)[0]?.toUpperCase() || "?";
      container.append(initial);
      return;
    }
    container.append(createIcon("#icon-mic"));
  }

  function renderVoicePicker() {
    elements.copyVoiceId.hidden = !state.voiceId;
    fillAvatar(elements.voicePickerAvatar, state.voiceTitle, state.voiceCoverImage);
    elements.voicePickerName.textContent = state.voiceTitle || "Голос по умолчанию Fish Audio";
    elements.voicePickerHint.textContent = state.hasApiKey
      ? "Открыть библиотеку голосов"
      : (state.voiceTitle ? "Открыть библиотеку · для синтеза нужен ключ" : "Выбрать и прослушать можно без ключа");
  }

  function speakerFromVoice(voice) {
    return {
      id: voice.id || "",
      title: voice.title || "",
      coverImage: voice.coverImage || "",
    };
  }

  function renderSpeakers() {
    elements.speakerList.replaceChildren();
    state.speakers.forEach((speaker, index) => {
      const row = document.createElement("div");
      row.className = "speaker-row";
      row.setAttribute("role", "listitem");

      const main = document.createElement("button");
      main.type = "button";
      main.className = "speaker-main";
      main.setAttribute("aria-label", `Изменить голос спикера ${index + 1}: ${speaker.title || "не выбран"}`);
      const avatar = document.createElement("span");
      avatar.className = "voice-avatar";
      fillAvatar(avatar, speaker.title, speaker.coverImage);
      const copy = document.createElement("span");
      copy.className = "speaker-copy";
      const label = document.createElement("small");
      label.textContent = `Спикер ${index + 1}`;
      const title = document.createElement("strong");
      title.textContent = speaker.title || "Выберите голос";
      copy.append(label, title);
      main.append(avatar, copy);
      main.disabled = state.generating;
      main.addEventListener("click", () => openVoiceLibrary({ type: "speaker", index }));

      const remove = document.createElement("button");
      remove.type = "button";
      remove.className = "icon-button speaker-remove";
      remove.setAttribute("aria-label", `Удалить спикера ${index + 1}`);
      remove.append(createIcon("#icon-trash"));
      remove.disabled = state.generating || state.speakers.length <= 2;
      if (remove.disabled) remove.title = "Для диалога нужно минимум два спикера";
      remove.addEventListener("click", () => {
        if (state.speakers.length <= 2) return;
        state.speakers.splice(index, 1);
        renderSpeakers();
        renderSpeakerInsertButtons();
        schedulePreferencesSave();
        showToast("Спикер удалён. Проверьте номера тегов в тексте.");
      });

      row.append(main);
      if (speaker.id) row.append(createCopyVoiceButton(speaker));
      row.append(remove);
      elements.speakerList.append(row);
    });
    elements.addSpeaker.disabled = state.generating || state.speakers.length >= 6;
  }

  function renderSpeakerInsertButtons() {
    elements.speakerInsertButtons.replaceChildren();
    state.speakers.forEach((speaker, index) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "speaker-insert-button";
      button.textContent = speaker.title ? `${index + 1} · ${speaker.title}` : `Спикер ${index + 1}`;
      button.disabled = state.generating;
      button.setAttribute("aria-label", `Вставить реплику спикера ${index + 1}`);
      button.addEventListener("click", () => insertSpeakerTag(index));
      elements.speakerInsertButtons.append(button);
    });
  }

  function syncSpeakerUI() {
    elements.multiSpeakerToggle.checked = state.multiSpeaker;
    elements.multiSpeakerState.textContent = state.multiSpeaker ? "Вкл" : "Выкл";
    elements.singleVoiceGroup.hidden = state.multiSpeaker;
    elements.speakersGroup.hidden = !state.multiSpeaker;
    elements.speakerInsert.hidden = !state.multiSpeaker || state.speakers.length === 0;
    renderSpeakers();
    renderSpeakerInsertButtons();
  }

  function setMultiSpeaker(enabled, persist = true) {
    state.multiSpeaker = Boolean(enabled);
    if (state.multiSpeaker) {
      if (state.speakers.length === 0 && state.voiceId) {
        state.speakers.push({
          id: state.voiceId,
          title: state.voiceTitle,
          coverImage: state.voiceCoverImage,
        });
      }
      while (state.speakers.length < 2) {
        state.speakers.push({ id: "", title: "", coverImage: "" });
      }
    }
    syncSpeakerUI();
    if (persist) schedulePreferencesSave();
  }

  function insertSpeakerTag(index) {
    const tag = `<|speaker:${index}|> `;
    const start = elements.source.selectionStart;
    const end = elements.source.selectionEnd;
    const before = elements.source.value.slice(0, start);
    const prefix = before.length > 0 && !before.endsWith("\n") ? "\n" : "";
    elements.source.setRangeText(prefix + tag, start, end, "end");
    elements.source.focus();
    elements.source.dispatchEvent(new Event("input", { bubbles: true }));
  }

  function selectedVoice() {
    return {
      id: state.voiceId,
      title: state.voiceTitle,
      coverImage: state.voiceCoverImage,
    };
  }

  function readPreferences() {
    const voice = selectedVoice();
    return {
      model: currentModel(),
      voiceId: voice.id,
      voiceTitle: voice.title,
      voiceCoverImage: voice.coverImage,
      format: elements.format.value,
      speed: Number(elements.speedRange.value),
      wordTiming: elements.wordTiming.checked,
      instructions: elements.instructions.value.trim(),
      multiSpeaker: state.multiSpeaker,
      speakers: state.speakers.map((speaker) => ({ ...speaker })),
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

  function syncConnection() {
    elements.connection.dataset.state = state.hasApiKey ? "online" : "offline";
    elements.connectionLabel.textContent = state.hasApiKey
      ? (state.keySaved ? "API подключён · ключ сохранён" : "API подключён · на сеанс")
      : "Ключ не добавлен";
    elements.forgetKey.hidden = !state.hasApiKey;
    elements.rememberKey.checked = state.keySaved;
    renderVoicePicker();
  }

  function applyState(next) {
    const preferences = next.preferences || {};
    state.models = Array.isArray(next.models) ? next.models : [];
    state.defaultModel = next.defaultModel || "";
    state.hasApiKey = Boolean(next.hasApiKey);
    state.keySaved = Boolean(next.keySaved);
    state.model = preferences.model || state.defaultModel;
    state.manualModel = Boolean(state.model && state.models.length > 0 && !state.models.some((model) => model.id === state.model));
    state.voiceId = preferences.voiceId || "";
    state.voiceTitle = preferences.voiceTitle || "";
    state.voiceCoverImage = preferences.voiceCoverImage || "";
    state.multiSpeaker = Boolean(preferences.multiSpeaker);
    state.speakers = Array.isArray(preferences.speakers)
      ? preferences.speakers.map((speaker) => ({
        id: speaker.id || "",
        title: speaker.title || "",
        coverImage: speaker.coverImage || "",
      }))
      : [];
    elements.format.value = ["mp3", "wav", "opus", "pcm"].includes(preferences.format) ? preferences.format : "mp3";
    elements.speedRange.value = String(preferences.speed || 1);
    elements.speedNumber.value = String(preferences.speed || 1);
    elements.wordTiming.checked = Boolean(preferences.wordTiming);
    syncTimingOption();
    elements.instructions.value = preferences.instructions || "";
    syncInstructions();
    elements.instructionsDetails.open = Boolean(preferences.instructions);
    elements.manualModelInput.value = state.manualModel ? state.model : "";
    renderModelOptions();
    renderVoicePicker();
    syncSpeakerUI();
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
      if (!state.model) state.model = state.defaultModel;
      if (state.manualModel && state.models.some((model) => model.id === currentModel())) {
        state.manualModel = false;
      }
      renderModelOptions();
      const count = state.models.length;
      elements.modelHint.textContent = `${count} ${plural(count, ["модель", "модели", "моделей"])} · обновлено ${new Intl.DateTimeFormat("ru-RU", { hour: "2-digit", minute: "2-digit" }).format(new Date())}`;
    } catch (error) {
      elements.modelHint.textContent = "Не удалось обновить каталог. ID модели можно ввести вручную.";
      showToast(`Каталог моделей: ${errorText(error)}`, "error");
    } finally {
      setPending(elements.refreshModels, false);
    }
  }

  function setLibraryState(title, text) {
    elements.libraryStateTitle.textContent = title;
    elements.libraryStateText.textContent = text;
    elements.libraryState.hidden = state.library.items.length > 0;
    elements.voiceGrid.hidden = state.library.items.length === 0;
  }

  function setProfile(id) {
    state.library.profileId = id;
    elements.profileId.value = id;
    writeLocal(PROFILE_KEY, id);
  }

  function updateProfileHint() {
    elements.profileHint.textContent = state.hasApiKey
      ? "Для автоопределения очистите поле и нажмите «Показать». ID введённого профиля сохранится на компьютере."
      : "Скопируйте адрес профиля на fish.audio из браузера. ID сохранится на компьютере.";
  }

  function librarySelectedVoiceId() {
    const target = state.library.target;
    if (!target) return "";
    if (target.type === "single") return state.voiceId;
    return target.index >= 0 ? (state.speakers[target.index]?.id || "") : "";
  }

  function speakerUsingVoice(voiceId, exceptIndex) {
    return state.speakers.findIndex((speaker, index) => speaker.id === voiceId && index !== exceptIndex);
  }

  function activeLibraryFilterCount() {
    return state.library.selectedLanguages.length
      + state.library.sources.length
      + Number(Boolean(state.library.gender))
      + Number(Boolean(state.library.age))
      + Number(Boolean(state.library.category));
  }

  function libraryFilterTags() {
    const tags = [];
    if (state.library.gender) tags.push(state.library.gender);
    if (state.library.age) tags.push(state.library.age);
    if (state.library.category) tags.push(state.library.category);
    return tags;
  }

  function syncLibraryFilters() {
    elements.profileForm.hidden = state.library.scope !== "liked";
    elements.libraryScopeButtons.forEach((button) => {
      button.setAttribute("aria-pressed", String(button.dataset.libraryScope === state.library.scope));
    });
    elements.sourceFilterButtons.forEach((button) => {
      button.setAttribute("aria-pressed", String(state.library.sources.includes(button.dataset.sourceFilter)));
    });
    elements.libraryLanguageFilters.querySelectorAll("[data-language-filter]").forEach((button) => {
      button.setAttribute("aria-pressed", String(state.library.selectedLanguages.includes(button.dataset.languageFilter)));
    });
    elements.filterGender.value = state.library.gender;
    elements.filterAge.value = state.library.age;
    elements.filterCategory.value = state.library.category;
    elements.librarySourceFilters.hidden = state.library.scope !== "public";
    const count = activeLibraryFilterCount();
    elements.libraryReset.hidden = !count && !elements.librarySearch.value.trim();
    const open = !elements.libraryFilters.hidden;
    elements.libraryFilterToggle.dataset.active = String(count > 0);
    elements.libraryFilterToggle.setAttribute(
      "aria-label",
      `${open ? "Скрыть" : "Показать"} фильтры${count > 0 ? `, активно: ${count}` : ""}`,
    );
  }

  function languageLabel(code) {
    try {
      return new Intl.DisplayNames(["ru"], { type: "language" }).of(code) || code.toUpperCase();
    } catch (error) {
      return code.toUpperCase();
    }
  }

  function renderLanguageFilters() {
    elements.libraryLanguageFilters.replaceChildren();
    if (!state.library.languages.length) {
      const placeholder = document.createElement("span");
      placeholder.className = "filter-placeholder";
      placeholder.textContent = "Языки недоступны";
      elements.libraryLanguageFilters.append(placeholder);
      return;
    }
    const sorted = [...state.library.languages].sort((a, b) => languageLabel(a).localeCompare(languageLabel(b), "ru"));
    for (const language of sorted) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "filter-chip";
      button.dataset.languageFilter = language;
      button.textContent = languageLabel(language);
      button.setAttribute("aria-pressed", String(state.library.selectedLanguages.includes(language)));
      button.addEventListener("click", () => {
        if (state.library.selectedLanguages.includes(language)) {
          state.library.selectedLanguages = state.library.selectedLanguages.filter((item) => item !== language);
        } else {
          state.library.selectedLanguages.push(language);
        }
        syncLibraryFilters();
        loadLibrary(1, false);
      });
      elements.libraryLanguageFilters.append(button);
    }
  }

  async function loadVoiceLanguages() {
    if (state.library.languages.length > 0) return;
    try {
      const languages = await api("VoiceLanguages");
      state.library.languages = Array.isArray(languages) ? languages : [];
      renderLanguageFilters();
      syncLibraryFilters();
    } catch (error) {
      elements.libraryLanguageFilters.replaceChildren();
      const placeholder = document.createElement("span");
      placeholder.className = "filter-placeholder";
      placeholder.textContent = "Не удалось загрузить языки";
      elements.libraryLanguageFilters.append(placeholder);
    }
  }

  function setLibraryScope(scope) {
    if (scope === "mine" && !state.hasApiKey) {
      state.library.pendingScope = scope;
      openApiDialog();
      showToast("Для просмотра своих голосов нужен API-ключ.");
      return;
    }
    if (state.library.scope === scope) return;
    state.library.scope = scope;
    if (scope !== "public") state.library.sources = [];
    syncLibraryFilters();
    loadLibrary(1, false);
  }

  function reloadFilteredLibrary() {
    if (!elements.voiceDialog.open) return;
    loadLibrary(1, false);
  }

  function renderLibrary(firstNewIndex = 0) {
    if (!firstNewIndex) elements.voiceGrid.replaceChildren();
    const selectedId = librarySelectedVoiceId();
    const target = state.library.target;
    state.library.items.slice(firstNewIndex).forEach((voice) => {
      const card = document.createElement("article");
      card.className = "voice-card";
      card.setAttribute("role", "listitem");
      card.dataset.selected = String(voice.id === selectedId);

      const media = document.createElement("div");
      media.className = "voice-card-media";
      fillAvatar(media, voice.title, voice.coverImage);

      const sample = Array.isArray(voice.samples) && voice.samples.length > 0 ? voice.samples[0] : null;
      if (sample?.audioUrl) {
        const preview = document.createElement("button");
        preview.type = "button";
        preview.className = "icon-button preview-button";
        preview.dataset.previewVoice = voice.id;
        preview.append(createIcon("#icon-play"));
        preview.addEventListener("click", () => toggleVoicePreview(voice));
        media.append(preview);
      }

      const body = document.createElement("div");
      body.className = "voice-card-body";
      const title = document.createElement("h3");
      title.className = "voice-card-title";
      title.textContent = voice.title;
      title.title = voice.title;

      const metaParts = [];
      if (Array.isArray(voice.languages) && voice.languages.length) {
        metaParts.push(voice.languages.map(languageLabel).join(", "));
      }
      if (voice.authorName) metaParts.push(voice.authorName);
      if (voice.source === "pvc") metaParts.push("Professional");
      if (voice.licensed) metaParts.push("Safe to use");
      if (voice.taskCount > 0) {
        metaParts.push(`${new Intl.NumberFormat("ru-RU").format(voice.taskCount)} ${plural(voice.taskCount, ["использование", "использования", "использований"])}`);
      }
      if (voice.state && voice.state !== "trained") {
        metaParts.push(voice.state === "training" ? "Обучается" : "Недоступен");
      }
      const meta = document.createElement("span");
      meta.className = "voice-card-meta";
      meta.textContent = metaParts.join(" · ");

      const actions = document.createElement("div");
      actions.className = "voice-card-actions";
      const choose = document.createElement("button");
      choose.type = "button";
      choose.className = "voice-card-choose";
      choose.dataset.selected = String(voice.id === selectedId);

      const usedIndex = target?.type === "speaker"
        ? speakerUsingVoice(voice.id, target.index)
        : -1;
      if (voice.state && voice.state !== "trained") {
        choose.textContent = voice.state === "training" ? "Обучается" : "Недоступен";
        choose.disabled = true;
      } else if (voice.id === selectedId) {
        choose.textContent = "Выбран";
        choose.setAttribute("aria-pressed", "true");
      } else if (usedIndex >= 0) {
        choose.textContent = `Занят спикером ${usedIndex + 1}`;
        choose.disabled = true;
      } else {
        choose.textContent = "Выбрать";
        choose.setAttribute("aria-pressed", "false");
      }
      choose.addEventListener("click", () => chooseLibraryVoice(voice));
      actions.append(choose, createCopyVoiceButton(voice));

      body.append(title);
      if (metaParts.length) body.append(meta);
      if (voice.description) {
        const description = document.createElement("p");
        description.className = "voice-card-description";
        description.textContent = voice.description;
        body.append(description);
      }
      body.append(actions);
      card.append(media, body);
      elements.voiceGrid.append(card);
    });

    const hasItems = state.library.items.length > 0;
    elements.libraryState.hidden = hasItems;
    elements.voiceGrid.hidden = !hasItems;
    if (hasItems) {
      elements.libraryStatus.textContent = state.library.scope === "public" || state.library.scope === "mine"
        ? `Найдено: ${state.library.total}. Загружено: ${state.library.items.length}.`
        : `Загружено: ${state.library.items.length}.`;
    } else if (state.library.hasMore) {
      setLibraryState("Ищем дальше…", "Проверяем следующую страницу библиотеки.");
    } else {
      elements.libraryStatus.textContent = "";
      const hasFilters = Boolean(elements.librarySearch.value.trim()) || activeLibraryFilterCount() > 0;
      const scopeTitles = {
        liked: "Нет доступных лайков",
        mine: "Своих голосов нет",
      };
      const scopeHints = {
        liked: "Проверьте профиль или отметьте понравившийся голос на сайте Fish Audio.",
        mine: "Создайте первый голос или измените источник.",
      };
      setLibraryState(
        hasFilters ? "Ничего не найдено" : (scopeTitles[state.library.scope] || "Голосов пока нет"),
        hasFilters
          ? "Сбросьте часть фильтров или измените запрос."
          : (scopeHints[state.library.scope] || "Обновите библиотеку или измените запрос."),
      );
    }
  }

  async function loadLibrary(page = 1, append = false) {
    if (!state.library.target) return;
    if (state.library.scope === "mine" && !state.hasApiKey) return;
    if (!append) {
      window.clearTimeout(state.searchTimer);
      state.searchTimer = 0;
    }
    const query = elements.librarySearch.value.trim();
    const request = ++state.library.request;
    const liked = state.library.scope === "liked";
    const profileId = liked ? state.library.profileId : "";
    elements.libraryRetry.hidden = true;
    elements.libraryReset.hidden = !query && !activeLibraryFilterCount();
    elements.profileId.removeAttribute("aria-invalid");
    if (liked && !append) updateProfileHint();
    state.library.loading = true;
    elements.libraryStatus.textContent = append ? "Загружаем следующую страницу…" : "Ищем голоса…";
    elements.libraryRefresh.classList.add("is-pending");
    elements.libraryRefresh.disabled = true;
    if (!append) {
      pauseVoicePreview();
      state.library.items = [];
      state.library.hasMore = false;
      elements.voiceGrid.replaceChildren();
      setLibraryState("Загружаем голоса…", "Получаем библиотеку Fish Audio.");
    }

    try {
      if (liked && !profileId && !state.hasApiKey) {
        elements.libraryStatus.textContent = "";
        setLibraryState("Выберите профиль", "Укажите ссылку на профиль Fish Audio выше, чтобы увидеть его публичные лайки.");
        return;
      }
      const result = await api("SearchVoices", {
        scope: state.library.scope,
        profileId,
        query,
        page,
        pageSize: 30,
        languages: [...state.library.selectedLanguages],
        tags: libraryFilterTags(),
        sources: state.library.scope === "public" ? [...state.library.sources] : [],
      });
      if (request !== state.library.request || query !== elements.librarySearch.value.trim()) return;
      if (liked && !append && result.profileId) {
        if (profileId) {
          // Only store a validated profile ID, never an arbitrary pasted URL.
          if (elements.profileId.value.trim() === profileId) setProfile(result.profileId);
        } else {
          elements.profileHint.textContent = `Профиль найден автоматически · ${result.profileId}`;
        }
      }
      const firstNewIndex = append ? state.library.items.length : 0;
      const items = Array.isArray(result.items) ? result.items : [];
      if (append) {
        const seen = new Set(state.library.items.map((voice) => voice.id));
        for (const voice of items) {
          if (!seen.has(voice.id)) {
            seen.add(voice.id);
            state.library.items.push(voice);
          }
        }
      } else {
        state.library.items = items;
      }
      state.library.page = page;
      state.library.total = Number(result.total) || state.library.items.length;
      state.library.hasMore = Boolean(result.hasMore);
      renderLibrary(firstNewIndex);
    } catch (error) {
      if (request !== state.library.request) return;
      state.library.hasMore = false;
      const message = errorText(error);
      if (state.library.items.length) {
        elements.libraryStatus.textContent = "Не удалось загрузить следующую страницу.";
        showToast(message, "error");
      } else if (liked && /укажите ID/i.test(message)) {
        elements.libraryStatus.textContent = "";
        elements.profileId.setAttribute("aria-invalid", String(Boolean(profileId)));
        setLibraryState(profileId ? "Проверьте профиль" : "Нужна ссылка на профиль",
          profileId ? message : "Не удалось определить профиль по ключу. Откройте свой профиль на fish.audio, вставьте ссылку выше и нажмите «Показать».");
      } else {
        elements.libraryStatus.textContent = "";
        setLibraryState("Не удалось загрузить голоса", message);
        elements.libraryRetry.hidden = false;
      }
    } finally {
      if (request === state.library.request) {
        state.library.loading = false;
        elements.libraryRefresh.classList.remove("is-pending");
        elements.libraryRefresh.disabled = false;
        updatePreviewButtons();
        window.requestAnimationFrame(maybeLoadMoreVoices);
      }
    }
  }

  function maybeLoadMoreVoices() {
    if (!elements.voiceDialog.open || state.library.loading || state.searchTimer || !state.library.hasMore) return;
    const container = elements.voiceDialogBody;
    if (elements.voiceGrid.hidden || state.library.items.length === 0 || container.scrollTop + container.clientHeight >= container.scrollHeight - 240) {
      loadLibrary(state.library.page + 1, true);
    }
  }

  function openVoiceLibrary(target) {
    state.library.target = target;
    state.library.pendingScope = "";
    state.library.items = [];
    state.library.page = 1;
    state.library.hasMore = false;
    state.library.total = 0;
    state.library.request += 1;
    if (!state.hasApiKey && state.library.scope === "mine") {
      state.library.scope = "public";
      state.library.sources = [];
    }
    elements.librarySearch.value = "";
    elements.profileId.value = state.library.profileId;
    elements.libraryStatus.textContent = "Загружаем библиотеку…";
    elements.libraryDefault.hidden = target.type !== "single";
    elements.voiceDialogTitleHint.textContent = target.type === "speaker"
      ? `Выберите голос для ${target.index >= 0 ? `спикера ${target.index + 1}` : "нового спикера"}.`
      : "Прослушайте готовый пример и выберите голос.";
    syncLibraryFilters();
    renderLanguageFilters();
    loadVoiceLanguages();
    if (!elements.voiceDialog.open) elements.voiceDialog.showModal();
    elements.voiceDialogBody.scrollTop = 0;
    elements.librarySearch.focus({ preventScroll: true });
    loadLibrary(1, false);
  }

  function closeVoiceLibrary() {
    if (elements.voiceDialog.open) elements.voiceDialog.close();
  }

  function chooseLibraryVoice(voice) {
    const target = state.library.target;
    if (!target) return;
    if (voice.state && voice.state !== "trained") {
      showToast("Этот голос ещё обучается и пока недоступен для синтеза.");
      return;
    }
    if (target.type === "single") {
      setVoice(voice.id, voice.title, voice.coverImage);
    } else {
      const usedIndex = speakerUsingVoice(voice.id, target.index);
      if (usedIndex >= 0) {
        showToast(`Этот голос уже назначен спикеру ${usedIndex + 1}.`);
        return;
      }
      const speaker = speakerFromVoice(voice);
      if (target.index >= 0) state.speakers[target.index] = speaker;
      else if (state.speakers.length < 6) state.speakers.push(speaker);
      renderSpeakers();
      renderSpeakerInsertButtons();
    }
    pauseVoicePreview();
    state.library.target = null;
    schedulePreferencesSave();
    closeVoiceLibrary();
  }

  function renderCloneFiles() {
    elements.cloneFileList.replaceChildren();
    state.clone.files.forEach((file) => {
      const row = document.createElement("li");
      row.className = "clone-file-row";
      row.append(createIcon("#icon-audio-lines"));
      const name = document.createElement("span");
      name.className = "clone-file-name";
      name.textContent = file.name;
      name.title = file.name;
      const size = document.createElement("span");
      size.className = "clone-file-size";
      size.textContent = formatBytes(file.size);
      const remove = document.createElement("button");
      remove.type = "button";
      remove.className = "icon-button speaker-remove";
      remove.setAttribute("aria-label", `Убрать файл ${file.name}`);
      remove.append(createIcon("#icon-trash"));
      remove.addEventListener("click", () => {
        state.clone.files = state.clone.files.filter((item) => item.token !== file.token);
        renderCloneFiles();
      });
      row.append(name, size, remove);
      elements.cloneFileList.append(row);
    });
    elements.cloneSamplesError.textContent = "";
    elements.cloneSamplesError.hidden = true;
  }

  function openCloneDialog() {
    if (!state.hasApiKey) {
      openApiDialog();
      showToast("Для клонирования голоса нужен API-ключ.");
      return;
    }
    state.clone.files = [];
    elements.cloneName.value = "";
    elements.cloneDescription.value = "";
    elements.cloneEnhance.checked = true;
    elements.cloneGenerateSample.checked = false;
    elements.cloneError.hidden = true;
    elements.cloneSamplesError.hidden = true;
    renderCloneFiles();
    if (!elements.cloneDialog.open) elements.cloneDialog.showModal();
    window.setTimeout(() => elements.cloneName.focus(), 30);
  }

  function closeCloneDialog() {
    if (state.clone.pending) return;
    if (elements.cloneDialog.open) elements.cloneDialog.close();
  }

  async function chooseCloneSamples() {
    if (state.clone.choosing) return;
    state.clone.choosing = true;
    setPending(elements.chooseCloneSamples, true);
    elements.cloneSamplesError.hidden = true;
    try {
      const files = await api("ChooseVoiceSamples");
      if (Array.isArray(files) && files.length > 0) {
        state.clone.files = files;
        renderCloneFiles();
        announce(`Выбрано аудиофайлов: ${files.length}.`);
      }
    } catch (error) {
      elements.cloneSamplesError.textContent = errorText(error);
      elements.cloneSamplesError.hidden = false;
    } finally {
      state.clone.choosing = false;
      setPending(elements.chooseCloneSamples, false);
    }
  }

  async function submitClone(event) {
    event.preventDefault();
    if (state.clone.pending) return;
    const title = elements.cloneName.value.trim();
    if (!title) {
      elements.cloneName.setAttribute("aria-invalid", "true");
      elements.cloneError.textContent = "Введите название голоса.";
      elements.cloneError.hidden = false;
      elements.cloneName.focus();
      return;
    }
    if (state.clone.files.length === 0) {
      elements.cloneSamplesError.textContent = "Выберите хотя бы один аудиофайл.";
      elements.cloneSamplesError.hidden = false;
      elements.chooseCloneSamples.focus();
      return;
    }

    state.clone.pending = true;
    elements.cloneError.hidden = true;
    elements.cloneForm.querySelectorAll("input, textarea, button").forEach((control) => {
      control.disabled = true;
    });
    setPending(elements.cloneSubmit, true);
    try {
      const voice = await api("CloneVoice", {
        title,
        description: elements.cloneDescription.value,
        sampleTokens: state.clone.files.map((file) => file.token),
        enhanceAudioQuality: elements.cloneEnhance.checked,
        generateSample: elements.cloneGenerateSample.checked,
      });
      state.clone.files = [];
      elements.cloneDialog.close();
      const stateLabel = voice.state === "trained" ? "готов" : (voice.state === "training" ? "обучается" : voice.state);
      showToast(`Голос «${voice.title}» создан: ${stateLabel}.`, "success");
      state.library.scope = "mine";
      state.library.selectedLanguages = [];
      state.library.sources = [];
      state.library.gender = "";
      state.library.age = "";
      state.library.category = "";
      elements.librarySearch.value = "";
      syncLibraryFilters();
      renderLanguageFilters();
      loadLibrary(1, false);
    } catch (error) {
      elements.cloneError.textContent = errorText(error);
      elements.cloneError.hidden = false;
    } finally {
      state.clone.pending = false;
      elements.cloneForm.querySelectorAll("input, textarea, button").forEach((control) => {
        control.disabled = false;
      });
      setPending(elements.cloneSubmit, false);
    }
  }

  function updatePreviewButtons() {
    elements.voiceGrid.querySelectorAll("[data-preview-voice]").forEach((button) => {
      const id = button.dataset.previewVoice;
      const active = state.preview.id === id;
      const playing = active && state.preview.playing;
      const loading = active && state.preview.loading;
      setIcon(button.querySelector("use"), playing ? "#icon-pause" : (loading ? "#icon-refresh" : "#icon-play"));
      button.classList.toggle("is-loading", loading);
      const cardTitle = button.closest(".voice-card")?.querySelector(".voice-card-title")?.textContent || "голоса";
      button.setAttribute("aria-label", playing ? `Остановить пример: ${cardTitle}` : `Прослушать пример: ${cardTitle}`);
      button.setAttribute("aria-pressed", String(playing));
    });
  }

  function toggleVoicePreview(voice) {
    const sample = Array.isArray(voice.samples) ? voice.samples[0] : null;
    if (!sample?.audioUrl) return;

    if (state.preview.id === voice.id) {
      if (elements.previewAudio.paused) {
        elements.previewAudio.play().catch((error) => {
          showToast(`Не удалось воспроизвести превью: ${errorText(error)}`, "error");
          state.preview.loading = false;
          updatePreviewButtons();
        });
      } else {
        elements.previewAudio.pause();
      }
      return;
    }

    elements.previewAudio.pause();
    state.preview.id = voice.id;
    state.preview.playing = false;
    state.preview.loading = true;
    elements.previewAudio.src = sample.audioUrl;
    updatePreviewButtons();
    elements.previewAudio.play().catch((error) => {
      showToast(`Не удалось воспроизвести превью: ${errorText(error)}`, "error");
      state.preview.loading = false;
      state.preview.playing = false;
      updatePreviewButtons();
    });
  }

  function pauseVoicePreview() {
    elements.previewAudio.pause();
    elements.previewAudio.removeAttribute("src");
    elements.previewAudio.load();
    state.preview.id = "";
    state.preview.playing = false;
    state.preview.loading = false;
    updatePreviewButtons();
  }

  function setResultBadge(mode, label) {
    elements.resultBadge.dataset.state = mode;
    elements.resultBadge.textContent = label;
  }

  function setFormGenerating(generating) {
    state.generating = generating;
    elements.generateLabel.textContent = generating ? "Создаём…" : "Создать аудио";
    elements.form.querySelectorAll("input, select, textarea, button").forEach((control) => {
      control.disabled = generating;
    });
    if (generating) {
      setPending(elements.generate, true);
      elements.cancel.hidden = false;
      elements.cancel.disabled = false;
      elements.openApi.disabled = true;
    } else {
      setPending(elements.generate, false);
      elements.cancel.hidden = true;
      elements.openApi.disabled = false;
    }
    syncConnection();
    renderSpeakers();
  }

  function resetPlayerUI() {
    window.cancelAnimationFrame(state.timingFrame);
    elements.audio.pause();
    elements.audio.removeAttribute("src");
    elements.audio.load();
    setIcon(elements.playerToggleIcon, "#icon-play");
    elements.playerToggle.setAttribute("aria-label", "Воспроизвести аудио");
    elements.playerToggle.removeAttribute("aria-busy");
    elements.playerCurrent.textContent = "0:00";
    elements.playerDuration.textContent = "0:00";
    elements.playerSeek.value = "0";
    elements.playerSeek.style.setProperty("--seek-progress", "0%");
    elements.playerMute.setAttribute("aria-label", "Выключить звук");
    setIcon(elements.playerMuteIcon, "#icon-volume");
    elements.audio.muted = false;
  }

  function clearAudio() {
    resetPlayerUI();
    if (state.audioUrl) {
      URL.revokeObjectURL(state.audioUrl);
      state.audioUrl = "";
    }
    setActiveTiming(-1);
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
      // Follow the word inside the transcript without moving the entire editor.
      if (elements.timingsPanel.open) {
        const list = elements.timingWords;
        const top = button.offsetTop;
        const bottom = top + button.offsetHeight;
        if (top < list.scrollTop) list.scrollTop = top;
        else if (bottom > list.scrollTop + list.clientHeight) list.scrollTop = bottom - list.clientHeight;
      }
    }
    if (!state.selectedTiming) updateTimingPosition(state.result?.timings?.[index]);
  }

  function updateTimingPosition(timing) {
    elements.timingPosition.textContent = timing
      ? `${formatSeconds(timing.start)}–${formatSeconds(timing.end)} с · ${timing.text}`
      : "Выберите метку.";
  }

  function followTimings() {
    window.cancelAnimationFrame(state.timingFrame);
    if (!elements.timingsPanel.open || elements.timingsPanel.hidden || elements.audio.paused) return;
    updateActiveTiming();
    state.timingFrame = window.requestAnimationFrame(followTimings);
  }

  function updateActiveTiming() {
    const timings = state.result?.timings || [];
    if (!timings.length || state.result.extension === "pcm" || !Number.isFinite(elements.audio.currentTime)) return;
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
    if (found === -1 && elements.audio.ended && !state.selectedTiming) {
      elements.timingPosition.textContent = "Воспроизведение завершено.";
    }
  }

  function seekPlayer(seconds) {
    if (!Number.isFinite(seconds)) return;
    const duration = elements.audio.duration;
    elements.audio.currentTime = Number.isFinite(duration) ? Math.min(seconds, Math.max(0, duration - 0.01)) : seconds;
  }

  function playTiming(timing) {
    if (!state.result || state.result.extension === "pcm") return;
    const result = state.result;
    const play = () => {
      if (result !== state.result) return;
      seekPlayer(timing.start);
      elements.audio.play().catch((error) => {
        showToast(`Не удалось запустить воспроизведение: ${errorText(error)}`, "error");
      });
    };
    if (elements.audio.readyState >= 1) play();
    else elements.audio.addEventListener("loadedmetadata", play, { once: true });
  }

  function renderTimings(result) {
    const timings = Array.isArray(result.timings) ? result.timings : [];
    elements.timingWords.replaceChildren();
    state.activeTiming = -1;
    state.selectedTiming = null;
    elements.copyTiming.hidden = true;
    elements.timingExport.hidden = timings.length === 0;
    elements.timingsPanel.hidden = timings.length === 0;
    elements.timingsPanel.open = timings.length > 0;
    if (!timings.length) return;

    elements.timingsTitle.textContent = `Тайминги · ${timings.length} ${plural(timings.length, ["метка", "метки", "меток"])}`;
    const hint = elements.timingsPanel.querySelector(".timings-content > .field-hint");
    hint.textContent = result.extension === "pcm"
      ? "Выберите слово, чтобы увидеть и скопировать его время."
      : "Нажмите на слово, чтобы начать с него воспроизведение. Время указано в секундах.";

    const fragment = document.createDocumentFragment();
    timings.forEach((timing, index) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "timing-word";
      button.title = `${formatSeconds(timing.start)}–${formatSeconds(timing.end)} с`;
      button.setAttribute("aria-label", `${timing.text}, ${button.title}`);
      const word = document.createElement("span");
      word.textContent = timing.text;
      const start = document.createElement("small");
      start.textContent = formatSeconds(timing.start);
      button.append(word, start);
      button.addEventListener("click", () => {
        // Keep the chosen time range available for copying as playback continues.
        elements.timingWords.querySelector(".is-selected")?.classList.remove("is-selected");
        button.classList.add("is-selected");
        state.selectedTiming = timing;
        updateTimingPosition(timing);
        elements.copyTiming.hidden = false;
        setActiveTiming(index);
        playTiming(timing);
      });
      fragment.append(button);
    });
    elements.timingWords.append(fragment);
    elements.timingWords.scrollTop = 0;
    elements.timingPosition.textContent = "Выберите метку.";
  }

  function updateResultMeta() {
    if (!state.result) return;
    const result = state.result;
    const parts = [String(result.extension || "").toUpperCase(), formatBytes(base64Size(result.audioBase64))];
    const duration = Number.isFinite(result.duration) ? result.duration : elements.audio.duration;
    if (Number.isFinite(duration)) parts.push(`${formatSeconds(duration)} с`);
    if (result.timings?.length) parts.push(`${result.timings.length} ${plural(result.timings.length, ["метка", "метки", "меток"])}`);
    else if (elements.wordTiming.checked) parts.push("Fish Audio не вернул тайминги для этого текста");
    elements.resultMeta.textContent = parts.filter(Boolean).join(" · ");
  }

  function renderResult(result) {
    clearAudio();
    state.result = result;
    elements.resultLoading.hidden = true;
    elements.resultEmpty.hidden = true;
    elements.resultError.hidden = true;
    elements.resultReady.hidden = false;
    elements.resultActions.hidden = false;
    elements.saveAudio.disabled = false;
    elements.audioPlayerShell.hidden = result.extension === "pcm";
    elements.pcmNotice.hidden = result.extension !== "pcm";

    if (result.extension !== "pcm") {
      const binary = atob(result.audioBase64 || "");
      const bytes = new Uint8Array(binary.length);
      for (let index = 0; index < binary.length; index += 1) bytes[index] = binary.charCodeAt(index);
      const blob = new Blob([bytes], { type: result.mime || "application/octet-stream" });
      state.audioUrl = URL.createObjectURL(blob);
      elements.audio.src = state.audioUrl;
      elements.audio.load();
      if (Number.isFinite(result.duration)) {
        elements.playerDuration.textContent = formatDuration(result.duration);
      }
      const autoplay = () => {
        if (state.result !== result || !elements.autoplay.checked) return;
        elements.audio.play().catch((error) => {
          if (error?.name === "NotAllowedError") {
            showToast("Для прослушивания нажмите кнопку воспроизведения.");
          }
        });
      };
      if (elements.audio.readyState >= 1) autoplay();
      else elements.audio.addEventListener("loadedmetadata", autoplay, { once: true });
    }

    setResultBadge("ready", "Готово");
    renderTimings(result);
    updateResultMeta();
    announce("Аудио создано. Файл доступен в разделе результатов.");
    revealResult();
  }

  function revealResult() {
    const top = elements.resultPanel.getBoundingClientRect().top;
    if (top > window.innerHeight - 160) elements.resultPanel.scrollIntoView({ block: "start" });
  }

  function validateGeneration() {
    if (!elements.source.value.trim()) {
      elements.source.setAttribute("aria-invalid", "true");
      elements.sourceError.textContent = "Введите текст для озвучки.";
      elements.sourceError.hidden = false;
      elements.source.focus();
      return false;
    }
    if (!currentModel()) {
      elements.modelSelect.setAttribute("aria-invalid", "true");
      elements.modelError.hidden = false;
      (state.manualModel ? elements.manualModelInput : elements.modelSelect).focus();
      return false;
    }

    if (state.multiSpeaker) {
      if (state.speakers.length < 2) {
        showToast("Для диалога выберите минимум два голоса.");
        return false;
      }
      const seen = new Set();
      for (let index = 0; index < state.speakers.length; index += 1) {
        const speaker = state.speakers[index];
        if (!speaker.id) {
          showToast(`Выберите голос для спикера ${index + 1}.`);
          return false;
        }
        if (seen.has(speaker.id)) {
          showToast("Один голос нельзя назначить нескольким спикерам.");
          return false;
        }
        seen.add(speaker.id);
      }
      const tags = [...elements.source.value.matchAll(/<\|speaker:\s*(\d+)\|>/g)];
      const invalidTag = tags.find((tag) => Number(tag[1]) >= state.speakers.length);
      if (!tags.length || invalidTag) {
        elements.source.setAttribute("aria-invalid", "true");
        elements.sourceError.textContent = invalidTag
          ? "Для выделенной реплики нет спикера. Замените тег кнопкой под текстом."
          : "Добавьте реплики кнопками спикеров под текстом.";
        elements.sourceError.hidden = false;
        elements.source.focus();
        if (invalidTag) elements.source.setSelectionRange(invalidTag.index, invalidTag.index + invalidTag[0].length);
        return false;
      }
    }

    const speed = Number(elements.speedRange.value);
    if (!Number.isFinite(speed) || speed < 0.5 || speed > 2) {
      elements.speedNumber.focus();
      showToast("Скорость должна быть от 0,50 до 2,00.");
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
      model: currentModel(),
      voiceId: state.voiceId,
      voiceTitle: state.voiceTitle,
      voiceCoverImage: state.voiceCoverImage,
      format: elements.format.value,
      speed: Number(elements.speedRange.value),
      wordTiming: elements.wordTiming.checked,
      multiSpeaker: state.multiSpeaker,
      speakers: state.speakers.map((speaker) => ({ ...speaker })),
    };

    try {
      const result = await api("Generate", request);
      renderResult(result);
    } catch (error) {
      elements.resultLoading.hidden = true;
      elements.resultReady.hidden = !state.result;
      elements.resultEmpty.hidden = Boolean(state.result);
      if (isCancellation(error)) {
        setResultBadge(state.result ? "ready" : "empty", state.result ? "Готово" : "");
        showToast("Генерация отменена. Текст и настройки сохранены.");
        announce("Генерация отменена.");
      } else {
        setResultBadge("error", "Ошибка");
        elements.resultEmpty.hidden = true;
        elements.resultErrorMessage.textContent = errorText(error) + (state.result ? " Ниже доступна предыдущая запись." : "");
        elements.resultError.hidden = false;
        revealResult();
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
    setIcon(elements.keyVisibilityIcon, "#icon-eye");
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
      setProfile("");
      applyState(next);
      elements.apiDialog.close();
      showToast(state.keySaved ? "API подключён, ключ сохранён в системном хранилище." : "API подключён на текущий сеанс.", "success");
      announce("Fish Audio подключён.");
      refreshModels();
      if (state.library.pendingScope && elements.voiceDialog.open) {
        state.library.scope = state.library.pendingScope;
        state.library.pendingScope = "";
        state.library.sources = [];
        syncLibraryFilters();
        loadLibrary(1, false);
      }
    } catch (error) {
      elements.apiError.textContent = `Не удалось подключиться: ${errorText(error)}`;
      elements.apiError.hidden = false;
      elements.apiKey.focus();
    } finally {
      setPending(elements.connect, false);
    }
  }

  async function saveResult(kind) {
    const format = elements.timingFormat.value;
    const method = kind === "audio" ? "SaveAudio" : format === "json" ? "SaveTimings" : "SaveSubtitles";
    const button = kind === "audio" ? elements.saveAudio : elements.saveTimings;
    if (button.disabled) return;
    button.disabled = true;
    if (kind === "timings") elements.timingFormat.disabled = true;
    try {
      const path = method === "SaveSubtitles" ? await api(method, format) : await api(method);
      if (path) showToast(`Файл сохранён · ${path}`, "success");
    } catch (error) {
      showToast(`Не удалось сохранить: ${errorText(error)}`, "error");
    } finally {
      button.disabled = false;
      if (kind === "timings") elements.timingFormat.disabled = false;
    }
  }

  function updatePlayerFromAudio() {
    const current = elements.audio.currentTime;
    const duration = elements.audio.duration;
    elements.playerCurrent.textContent = formatDuration(current);
    if (Number.isFinite(duration)) {
      elements.playerDuration.textContent = formatDuration(duration);
      const progress = duration > 0 ? Math.min(100, (current / duration) * 100) : 0;
      elements.playerSeek.value = String(Math.round(progress * 10));
      elements.playerSeek.style.setProperty("--seek-progress", `${progress}%`);
    }
    updateActiveTiming();
  }

  function bindEvents() {
    document.addEventListener("pointerdown", () => document.body.classList.add("using-pointer"), true);
    document.addEventListener("keydown", (event) => {
      if (event.key === "Tab") document.body.classList.remove("using-pointer");
    }, true);

    elements.source.addEventListener("input", updateCharacterCount);
    elements.instructions.addEventListener("input", syncInstructions);
    elements.autoplay.checked = readLocal(AUTOPLAY_KEY) !== "off";
    elements.autoplay.addEventListener("change", () => {
      writeLocal(AUTOPLAY_KEY, elements.autoplay.checked ? "" : "off");
    });
    elements.copyVoiceId.addEventListener("click", () => copyText(state.voiceId, "ID голоса скопирован"));
    elements.modelSelect.addEventListener("change", () => {
      if (elements.modelSelect.value === "__manual__") {
        state.manualModel = true;
        elements.manualModelGroup.hidden = false;
        elements.manualModelToggle.setAttribute("aria-expanded", "true");
        elements.manualModelToggle.textContent = "Выбрать из каталога";
        if (!elements.manualModelInput.value) elements.manualModelInput.value = state.model;
        elements.manualModelInput.focus();
      } else {
        state.manualModel = false;
        state.model = elements.modelSelect.value;
        elements.manualModelGroup.hidden = true;
        elements.manualModelToggle.setAttribute("aria-expanded", "false");
        elements.manualModelToggle.textContent = "Ввести ID вручную";
      }
      elements.modelSelect.removeAttribute("aria-invalid");
      elements.modelError.hidden = true;
      schedulePreferencesSave();
    });
    elements.manualModelInput.addEventListener("input", () => {
      state.model = elements.manualModelInput.value.trim();
      elements.modelSelect.removeAttribute("aria-invalid");
      elements.modelError.hidden = true;
      schedulePreferencesSave();
    });
    elements.manualModelToggle.addEventListener("click", () => {
      if (state.manualModel) {
        state.manualModel = false;
        elements.manualModelGroup.hidden = true;
        elements.manualModelToggle.setAttribute("aria-expanded", "false");
        elements.manualModelToggle.textContent = "Ввести ID вручную";
        if (state.models.length && !state.models.some((model) => model.id === state.model)) {
          state.model = state.defaultModel || state.models[0].id;
        }
        renderModelOptions();
        elements.modelSelect.focus();
      } else {
        state.manualModel = true;
        elements.manualModelInput.value = state.model;
        elements.manualModelGroup.hidden = false;
        elements.manualModelToggle.setAttribute("aria-expanded", "true");
        elements.manualModelToggle.textContent = "Выбрать из каталога";
        elements.manualModelInput.focus();
      }
      schedulePreferencesSave();
    });
    elements.refreshModels.addEventListener("click", refreshModels);
    elements.voicePicker.addEventListener("click", () => {
      openVoiceLibrary({ type: "single", index: -1 });
    });
    elements.multiSpeakerToggle.addEventListener("change", () => {
      setMultiSpeaker(elements.multiSpeakerToggle.checked);
    });
    elements.addSpeaker.addEventListener("click", () => {
      if (state.speakers.length >= 6) {
        showToast("Можно добавить не больше шести спикеров.");
        return;
      }
      openVoiceLibrary({ type: "speaker", index: -1 });
    });
    elements.format.addEventListener("change", () => {
      updateFormatHint();
      schedulePreferencesSave();
    });
    elements.wordTiming.addEventListener("change", () => {
      syncTimingOption();
      schedulePreferencesSave();
    });
    elements.speedRange.addEventListener("input", () => {
      updateRange();
      schedulePreferencesSave();
    });
    elements.speedNumber.addEventListener("change", () => {
      const value = Math.min(2, Math.max(0.5, Number(elements.speedNumber.value) || 1));
      elements.speedRange.value = String(value);
      elements.speedNumber.value = elements.speedRange.value;
      updateRange();
      schedulePreferencesSave();
    });
    elements.instructions.addEventListener("change", schedulePreferencesSave);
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
    elements.timingFormat.addEventListener("change", () => {
      elements.saveTimingsLabel.textContent = elements.timingFormat.value === "json" ? "Тайминги" : "Субтитры";
    });
    elements.copyTiming.addEventListener("click", () => {
      const timing = state.selectedTiming;
      if (timing) copyText(JSON.stringify(timing), "Метка скопирована в JSON");
    });
    elements.timingsPanel.addEventListener("toggle", followTimings);

    elements.themeToggle.addEventListener("click", cycleTheme);
    const colorScheme = window.matchMedia("(prefers-color-scheme: dark)");
    colorScheme.addEventListener("change", () => {
      if (state.theme === "system") applyTheme("system");
    });

    elements.openApi.addEventListener("click", openApiDialog);
    elements.closeApi.addEventListener("click", () => elements.apiDialog.close());
    elements.apiForm.addEventListener("submit", connect);
    elements.apiKey.addEventListener("input", () => {
      elements.apiKey.removeAttribute("aria-invalid");
      elements.apiError.hidden = true;
    });
    elements.toggleKey.addEventListener("click", () => {
      const show = elements.apiKey.type === "password";
      elements.apiKey.type = show ? "text" : "password";
      elements.keyVisibilityLabel.textContent = show ? "Скрыть" : "Показать";
      setIcon(elements.keyVisibilityIcon, show ? "#icon-eye-off" : "#icon-eye");
    });
    elements.forgetKey.addEventListener("click", async () => {
      if (!window.confirm("Удалить API-ключ из приложения и системного хранилища?")) return;
      try {
        await api("ForgetAPIKey");
        setProfile("");
        state.hasApiKey = false;
        state.keySaved = false;
        closeVoiceLibrary();
        syncConnection();
        elements.apiDialog.close();
        showToast("API-ключ удалён.");
      } catch (error) {
        elements.apiError.textContent = errorText(error);
        elements.apiError.hidden = false;
      }
    });

    elements.closeVoiceDialog.addEventListener("click", closeVoiceLibrary);
    elements.profileId.addEventListener("input", () => {
      elements.profileId.removeAttribute("aria-invalid");
      updateProfileHint();
    });
    elements.profileForm.addEventListener("submit", (event) => {
      event.preventDefault();
      const profileId = elements.profileId.value.trim();
      if (!profileId) setProfile("");
      else state.library.profileId = profileId;
      loadLibrary(1, false);
    });
    elements.libraryRetry.addEventListener("click", () => loadLibrary(1, false));
    elements.libraryReset.addEventListener("click", () => {
      elements.librarySearch.value = "";
      elements.clearVoiceFilters.click();
      elements.librarySearch.focus();
    });
    elements.librarySearch.addEventListener("input", () => {
      window.clearTimeout(state.searchTimer);
      state.library.hasMore = false;
      state.searchTimer = window.setTimeout(() => loadLibrary(1, false), 350);
    });
    elements.librarySearch.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        event.preventDefault();
        window.clearTimeout(state.searchTimer);
        loadLibrary(1, false);
      }
    });
    elements.libraryRefresh.addEventListener("click", () => loadLibrary(1, false));
    elements.voiceDialogBody.addEventListener("scroll", maybeLoadMoreVoices, { passive: true });
    elements.libraryScopeButtons.forEach((button) => {
      button.addEventListener("click", () => setLibraryScope(button.dataset.libraryScope));
    });
    elements.libraryFilterToggle.addEventListener("click", () => {
      const willOpen = elements.libraryFilters.hidden;
      elements.libraryFilters.hidden = !willOpen;
      elements.libraryFilterToggle.setAttribute("aria-expanded", String(willOpen));
      syncLibraryFilters();
    });
    elements.sourceFilterButtons.forEach((button) => {
      button.addEventListener("click", () => {
        const source = button.dataset.sourceFilter;
        if (state.library.sources.includes(source)) {
          state.library.sources = state.library.sources.filter((item) => item !== source);
        } else {
          state.library.sources.push(source);
        }
        syncLibraryFilters();
        reloadFilteredLibrary();
      });
    });
    elements.filterGender.addEventListener("change", () => {
      state.library.gender = elements.filterGender.value;
      syncLibraryFilters();
      reloadFilteredLibrary();
    });
    elements.filterAge.addEventListener("change", () => {
      state.library.age = elements.filterAge.value;
      syncLibraryFilters();
      reloadFilteredLibrary();
    });
    elements.filterCategory.addEventListener("change", () => {
      state.library.category = elements.filterCategory.value;
      syncLibraryFilters();
      reloadFilteredLibrary();
    });
    elements.clearVoiceFilters.addEventListener("click", () => {
      state.library.selectedLanguages = [];
      state.library.sources = [];
      state.library.gender = "";
      state.library.age = "";
      state.library.category = "";
      syncLibraryFilters();
      reloadFilteredLibrary();
    });
    elements.openCloneDialog.addEventListener("click", openCloneDialog);
    elements.closeCloneDialog.addEventListener("click", closeCloneDialog);
    elements.cancelClone.addEventListener("click", closeCloneDialog);
    elements.chooseCloneSamples.addEventListener("click", chooseCloneSamples);
    elements.cloneForm.addEventListener("submit", submitClone);
    elements.libraryDefault.addEventListener("click", () => {
      setVoice("", "", "");
      pauseVoicePreview();
      state.library.target = null;
      schedulePreferencesSave();
      closeVoiceLibrary();
    });
    elements.previewAudio.addEventListener("playing", () => {
      state.preview.playing = true;
      state.preview.loading = false;
      updatePreviewButtons();
    });
    elements.previewAudio.addEventListener("pause", () => {
      state.preview.playing = false;
      updatePreviewButtons();
    });
    elements.previewAudio.addEventListener("waiting", () => {
      state.preview.loading = true;
      updatePreviewButtons();
    });
    elements.previewAudio.addEventListener("canplay", () => {
      state.preview.loading = false;
      updatePreviewButtons();
    });
    elements.previewAudio.addEventListener("ended", () => {
      state.preview.playing = false;
      state.preview.loading = false;
      updatePreviewButtons();
    });
    elements.previewAudio.addEventListener("error", () => {
      if (!elements.previewAudio.getAttribute("src")) return;
      state.preview.playing = false;
      state.preview.loading = false;
      updatePreviewButtons();
      showToast("Не удалось загрузить готовый пример голоса.", "error");
    });

    elements.audio.addEventListener("play", () => {
      followTimings();
      setIcon(elements.playerToggleIcon, "#icon-pause");
      elements.playerToggle.setAttribute("aria-label", "Поставить аудио на паузу");
    });
    elements.audio.addEventListener("pause", () => {
      window.cancelAnimationFrame(state.timingFrame);
      setIcon(elements.playerToggleIcon, "#icon-play");
      elements.playerToggle.setAttribute("aria-label", "Воспроизвести аудио");
    });
    elements.audio.addEventListener("ended", () => {
      setIcon(elements.playerToggleIcon, "#icon-play");
      elements.playerToggle.setAttribute("aria-label", "Воспроизвести аудио с начала");
      setActiveTiming(-1);
      if (!state.selectedTiming) elements.timingPosition.textContent = "Воспроизведение завершено.";
    });
    elements.audio.addEventListener("waiting", () => {
      elements.playerToggle.setAttribute("aria-busy", "true");
    });
    elements.audio.addEventListener("canplay", () => {
      elements.playerToggle.removeAttribute("aria-busy");
    });
    elements.audio.addEventListener("timeupdate", updatePlayerFromAudio);
    elements.audio.addEventListener("loadedmetadata", () => {
      elements.playerToggle.removeAttribute("aria-busy");
      updatePlayerFromAudio();
      updateResultMeta();
    });
    elements.audio.addEventListener("error", () => {
      if (elements.audio.getAttribute("src")) showToast("Плеер не смог прочитать это аудио. Сохраните файл и попробуйте другой проигрыватель.", "error");
    });

    elements.playerToggle.addEventListener("click", () => {
      if (!elements.audio.getAttribute("src")) return;
      if (elements.audio.paused) {
        elements.audio.play().catch((error) => showToast(`Не удалось запустить воспроизведение: ${errorText(error)}`, "error"));
      } else {
        elements.audio.pause();
      }
    });
    elements.playerMute.addEventListener("click", () => {
      elements.audio.muted = !elements.audio.muted;
      setIcon(elements.playerMuteIcon, elements.audio.muted ? "#icon-volume-off" : "#icon-volume");
      elements.playerMute.setAttribute("aria-label", elements.audio.muted ? "Включить звук" : "Выключить звук");
    });
    elements.playerSeek.addEventListener("input", () => {
      const duration = elements.audio.duration;
      if (!Number.isFinite(duration)) return;
      elements.audio.currentTime = (Number(elements.playerSeek.value) / 1000) * duration;
      elements.playerCurrent.textContent = formatDuration(elements.audio.currentTime);
      elements.playerSeek.style.setProperty("--seek-progress", `${Number(elements.playerSeek.value) / 10}%`);
      updateActiveTiming();
    });

    elements.apiDialog.addEventListener("toggle", () => {
      syncDialogLock();
      if (!elements.apiDialog.open) {
        elements.apiKey.value = "";
        state.library.pendingScope = "";
      }
    });
    elements.voiceDialog.addEventListener("toggle", () => {
      syncDialogLock();
      if (!elements.voiceDialog.open) {
        window.clearTimeout(state.searchTimer);
        state.library.request += 1;
        state.library.loading = false;
        state.library.hasMore = false;
        pauseVoicePreview();
        state.library.target = null;
        if (elements.cloneDialog.open) elements.cloneDialog.close();
      }
    });
    elements.voiceDialog.addEventListener("click", (event) => {
      if (event.target === elements.voiceDialog) closeVoiceLibrary();
    });
    elements.cloneDialog.addEventListener("toggle", () => {
      syncDialogLock();
      if (!elements.cloneDialog.open) {
        state.clone.files = [];
        renderCloneFiles();
      }
    });
    elements.cloneDialog.addEventListener("cancel", (event) => {
      if (state.clone.pending) {
        event.preventDefault();
        return;
      }
      state.clone.files = [];
    });
    elements.cloneDialog.addEventListener("click", (event) => {
      if (event.target === elements.cloneDialog) closeCloneDialog();
    });
    elements.cloneName.addEventListener("input", () => {
      elements.cloneName.removeAttribute("aria-invalid");
      elements.cloneError.hidden = true;
    });

    window.addEventListener("beforeunload", () => {
      window.clearTimeout(state.searchTimer);
      window.clearTimeout(state.spinnerTimer);
      window.clearTimeout(state.preferencesTimer);
      pauseVoicePreview();
      if (state.audioUrl) URL.revokeObjectURL(state.audioUrl);
    });
  }

  function syncDialogLock() {
    const open = elements.apiDialog.open || elements.voiceDialog.open || elements.cloneDialog.open;
    document.documentElement.classList.toggle("dialog-open", open);
    if (elements.toastRegion.closest("dialog:not([open])")) elements.toastRegion.replaceChildren();
  }

  async function init() {
    applyTheme(state.theme);
    document.documentElement.style.removeProperty("background");
    bindEvents();
    updateCharacterCount();
    updateRange();
    updateFormatHint();
    syncSpeakerUI();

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
    } catch (error) {
      elements.bridgeError.hidden = false;
      elements.bridgeError.querySelector("p").textContent = errorText(error);
      showToast(`Не удалось запустить приложение: ${errorText(error)}`, "error");
    }
  }

  init();
})();
