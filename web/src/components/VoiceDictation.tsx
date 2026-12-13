"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";

type Props = {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
};

type SpeechRecognitionLike = {
  lang: string;
  continuous: boolean;
  interimResults: boolean;
  start: () => void;
  stop: () => void;
  onresult: ((event: SpeechRecognitionEventLike) => void) | null;
  onerror: ((event: { error: string }) => void) | null;
  onend: (() => void) | null;
};

type SpeechRecognitionEventLike = {
  resultIndex: number;
  results: {
    length: number;
    [index: number]: {
      isFinal: boolean;
      [index: number]: { transcript: string };
    };
  };
};

type LangId = "zh-CN" | "zh-HK" | "en-US";

const LANG_OPTIONS: { id: LangId; label: string; listeningHint: string }[] = [
  { id: "zh-CN", label: "普通话", listeningHint: "正在听写中，请用普通话讲述……" },
  { id: "zh-HK", label: "粤语", listeningHint: "正在听写中，请用粤语讲述……" },
  { id: "en-US", label: "English", listeningHint: "Listening… please speak in English." },
];

const UNSUPPORTED_HINT =
  "可以点手机键盘上的 🎤 麦克风按钮用语音输入（支持普通话和粤语）";

function getRecognitionCtor(): (new () => SpeechRecognitionLike) | null {
  if (typeof window === "undefined") return null;
  const w = window as Window & {
    SpeechRecognition?: new () => SpeechRecognitionLike;
    webkitSpeechRecognition?: new () => SpeechRecognitionLike;
  };
  return w.SpeechRecognition || w.webkitSpeechRecognition || null;
}

function isIOSDevice(): boolean {
  if (typeof navigator === "undefined") return false;
  const ua = navigator.userAgent || "";
  if (/iPad|iPhone|iPod/.test(ua)) return true;
  // iPadOS desktop UA
  return navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1;
}

function speechErrorMessage(error: string, ios: boolean): string {
  switch (error) {
    case "not-allowed":
      return "请允许麦克风权限";
    case "service-not-allowed":
      return ios
        ? "请在设置中开启 Siri与听写 / 键盘听写"
        : "语音识别服务不可用，请检查系统听写设置";
    case "no-speech":
      return "没有检测到语音，请靠近麦克风再试";
    case "aborted":
      return "语音识别已中断";
    case "audio-capture":
      return "无法使用麦克风，请检查设备与权限";
    default:
      return "语音识别出错，请改用打字或系统键盘语音输入";
  }
}

function subscribeNoop() {
  return () => {};
}

function useSpeechSupported(): boolean {
  return useSyncExternalStore(
    subscribeNoop,
    () => !!getRecognitionCtor(),
    () => true,
  );
}

function useIsIOS(): boolean {
  return useSyncExternalStore(subscribeNoop, isIOSDevice, () => false);
}

export function VoiceDictation({
  value,
  onChange,
  placeholder = "尽量描述时间、地点、人物、事件……",
}: Props) {
  const [listening, setListening] = useState(false);
  const [error, setError] = useState("");
  const [lang, setLang] = useState<LangId>("zh-CN");
  const supported = useSpeechSupported();
  const ios = useIsIOS();

  const recognitionRef = useRef<SpeechRecognitionLike | null>(null);
  const committedRef = useRef(value);
  const wantListenRef = useRef(false);
  const restartTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const textareaRef = useRef<HTMLTextAreaElement | null>(null);
  const onChangeRef = useRef(onChange);
  const langRef = useRef(lang);

  useEffect(() => {
    onChangeRef.current = onChange;
  }, [onChange]);

  useEffect(() => {
    langRef.current = lang;
  }, [lang]);

  useEffect(() => {
    if (!listening) {
      committedRef.current = value;
    }
  }, [value, listening]);

  useEffect(() => {
    const Ctor = getRecognitionCtor();
    if (!Ctor) {
      return;
    }

    const recognition = new Ctor();
    // iOS Safari often ignores or breaks with continuous=true; use false + restart.
    recognition.continuous = !isIOSDevice();
    recognition.interimResults = true;
    recognition.lang = langRef.current;

    recognition.onresult = (event) => {
      let interim = "";
      let finals = "";
      for (let i = event.resultIndex; i < event.results.length; i += 1) {
        const transcript = event.results[i][0].transcript;
        if (event.results[i].isFinal) {
          finals += transcript;
        } else {
          interim += transcript;
        }
      }
      if (finals) {
        committedRef.current = `${committedRef.current}${finals}`;
      }
      onChangeRef.current(`${committedRef.current}${interim}`);
    };

    recognition.onerror = (event) => {
      const code = event.error;
      // User-initiated stop: ignore aborted noise.
      if (code === "aborted" && !wantListenRef.current) {
        return;
      }

      const soft =
        code === "no-speech" || (code === "aborted" && wantListenRef.current);
      setError(speechErrorMessage(code, isIOSDevice()));

      if (soft) {
        // Keep wantListenRef so onend can auto-restart after silence / brief abort.
        return;
      }

      wantListenRef.current = false;
      setListening(false);
    };

    recognition.onend = () => {
      if (!wantListenRef.current) {
        setListening(false);
        return;
      }
      // Preserve committed text; restart recognition (iOS + Android silence stops).
      recognition.lang = langRef.current;
      if (restartTimerRef.current) {
        clearTimeout(restartTimerRef.current);
      }
      restartTimerRef.current = setTimeout(() => {
        if (!wantListenRef.current) {
          setListening(false);
          return;
        }
        try {
          recognition.start();
          setListening(true);
        } catch {
          // Another start may already be in flight; retry once shortly.
          restartTimerRef.current = setTimeout(() => {
            if (!wantListenRef.current) {
              setListening(false);
              return;
            }
            try {
              recognition.start();
              setListening(true);
            } catch {
              wantListenRef.current = false;
              setListening(false);
              setError("无法继续语音识别，请再点一次「语音口述」");
            }
          }, 250);
        }
      }, 120);
    };

    recognitionRef.current = recognition;

    return () => {
      wantListenRef.current = false;
      if (restartTimerRef.current) {
        clearTimeout(restartTimerRef.current);
        restartTimerRef.current = null;
      }
      recognition.onresult = null;
      recognition.onerror = null;
      recognition.onend = null;
      try {
        recognition.stop();
      } catch {
        // ignore
      }
      recognitionRef.current = null;
    };
  }, []);

  useEffect(() => {
    const recognition = recognitionRef.current;
    if (recognition) {
      recognition.lang = lang;
    }
  }, [lang]);

  function focusTextarea() {
    const el = textareaRef.current;
    if (!el) return;
    el.focus();
    const len = el.value.length;
    try {
      el.setSelectionRange(len, len);
    } catch {
      // ignore
    }
  }

  function toggle() {
    setError("");

    if (!supported || !recognitionRef.current) {
      setError(UNSUPPORTED_HINT);
      focusTextarea();
      return;
    }

    const recognition = recognitionRef.current;
    if (listening || wantListenRef.current) {
      wantListenRef.current = false;
      if (restartTimerRef.current) {
        clearTimeout(restartTimerRef.current);
        restartTimerRef.current = null;
      }
      try {
        recognition.stop();
      } catch {
        // ignore
      }
      setListening(false);
      return;
    }

    committedRef.current = value;
    recognition.lang = lang;
    recognition.continuous = !ios;
    wantListenRef.current = true;
    try {
      recognition.start();
      setListening(true);
    } catch {
      wantListenRef.current = false;
      setListening(false);
      setError("无法启动语音识别");
    }
  }

  const listeningHint =
    LANG_OPTIONS.find((o) => o.id === lang)?.listeningHint ??
    LANG_OPTIONS[0].listeningHint;

  return (
    <div className="space-y-3">
      <textarea
        ref={textareaRef}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        rows={10}
        placeholder={placeholder}
        className="field min-h-52 resize-y text-base leading-7 sm:min-h-64"
        required
      />
      <div className="flex flex-wrap items-center gap-2">
        <span className="text-sm text-[var(--muted)]">听写语言</span>
        {LANG_OPTIONS.map((opt) => (
          <button
            key={opt.id}
            type="button"
            onClick={() => setLang(opt.id)}
            disabled={listening}
            className={`rounded-md border px-2.5 py-1 text-sm transition ${
              lang === opt.id
                ? "border-[var(--accent)] bg-[var(--accent)]/10 text-[var(--fg)]"
                : "border-[var(--line)] text-[var(--muted)]"
            }`}
          >
            {opt.label}
          </button>
        ))}
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <button
          type="button"
          onClick={toggle}
          className={`btn-secondary w-full sm:w-auto ${listening ? "ring-2 ring-[var(--accent)]" : ""}`}
        >
          {listening ? "停止录音" : "语音口述"}
        </button>
        {!supported && (
          <p className="text-sm text-[var(--muted)]">{UNSUPPORTED_HINT}</p>
        )}
        {error && (
          <p
            className={`text-sm ${
              error === UNSUPPORTED_HINT ? "text-[var(--muted)]" : "text-[var(--danger)]"
            }`}
          >
            {error}
          </p>
        )}
        {listening && (
          <p className="text-sm text-[var(--accent)]">{listeningHint}</p>
        )}
      </div>
    </div>
  );
}
