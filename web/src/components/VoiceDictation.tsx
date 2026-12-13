"use client";

import { useEffect, useRef, useState } from "react";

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

function getRecognition(): SpeechRecognitionLike | null {
  if (typeof window === "undefined") return null;
  const w = window as Window & {
    SpeechRecognition?: new () => SpeechRecognitionLike;
    webkitSpeechRecognition?: new () => SpeechRecognitionLike;
  };
  const Ctor = w.SpeechRecognition || w.webkitSpeechRecognition;
  return Ctor ? new Ctor() : null;
}

export function VoiceDictation({
  value,
  onChange,
  placeholder = "尽量描述时间、地点、人物、事件……",
}: Props) {
  const [listening, setListening] = useState(false);
  const [supported, setSupported] = useState(true);
  const [error, setError] = useState("");
  const recognitionRef = useRef<SpeechRecognitionLike | null>(null);
  const committedRef = useRef(value);

  useEffect(() => {
    if (!listening) {
      committedRef.current = value;
    }
  }, [value, listening]);

  useEffect(() => {
    const recognition = getRecognition();
    if (!recognition) {
      setSupported(false);
      return;
    }

    recognition.lang = "zh-CN";
    recognition.continuous = true;
    recognition.interimResults = true;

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
      onChange(`${committedRef.current}${interim}`);
    };

    recognition.onerror = (event) => {
      setError(
        event.error === "not-allowed"
          ? "请允许麦克风权限"
          : "语音识别出错，请改用打字",
      );
      setListening(false);
    };

    recognition.onend = () => {
      setListening(false);
    };

    recognitionRef.current = recognition;
    return () => {
      recognition.onresult = null;
      recognition.onerror = null;
      recognition.onend = null;
      try {
        recognition.stop();
      } catch {
        // ignore
      }
    };
  }, [onChange]);

  function toggle() {
    const recognition = recognitionRef.current;
    if (!recognition) return;
    setError("");
    if (listening) {
      recognition.stop();
      setListening(false);
      return;
    }
    committedRef.current = value;
    try {
      recognition.start();
      setListening(true);
    } catch {
      setError("无法启动语音识别");
      setListening(false);
    }
  }

  return (
    <div className="space-y-3">
      <textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        rows={10}
        placeholder={placeholder}
        className="field min-h-52 resize-y text-base leading-7 sm:min-h-64"
        required
      />
      <div className="flex flex-wrap items-center gap-3">
        <button
          type="button"
          onClick={toggle}
          disabled={!supported}
          className={`btn-secondary w-full sm:w-auto ${listening ? "ring-2 ring-[var(--accent)]" : ""}`}
        >
          {listening ? "停止录音" : "语音口述"}
        </button>
        {!supported && (
          <p className="text-sm text-[var(--muted)]">
            当前浏览器不支持语音识别，请直接打字（推荐 Chrome）。
          </p>
        )}
        {error && <p className="text-sm text-[var(--danger)]">{error}</p>}
        {listening && (
          <p className="text-sm text-[var(--accent)]">
            正在听写中，请用普通话讲述……
          </p>
        )}
      </div>
    </div>
  );
}
