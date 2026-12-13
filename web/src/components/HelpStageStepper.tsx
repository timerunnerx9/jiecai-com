"use client";

import { useI18n, type MessageKey } from "@/lib/i18n";
import {
  HELP_STAGE_ORDER,
  TERMINAL_STATUSES,
  type HelpStage,
  type StageEvent,
} from "@/lib/types";

const STAGE_LABEL_KEY: Record<HelpStage, MessageKey> = {
  received: "stageReceived",
  callback_confirm: "stageCallbackConfirm",
  gathering_info: "stageGatheringInfo",
  filed_police: "stageFiledPolice",
  under_investigation: "stageUnderInvestigation",
  follow_up: "stageFollowUp",
};

const TERMINAL_LABEL_KEY: Record<string, MessageKey> = {
  resolved: "statusResolved",
  closed: "statusClosed",
  cancelled: "statusCancelled",
};

function stageReachedAt(
  stage: HelpStage,
  events: StageEvent[] | undefined,
  fallbackCreatedAt?: string,
): string | null {
  if (!events || events.length === 0) {
    if (stage === "received" && fallbackCreatedAt) return fallbackCreatedAt;
    return null;
  }
  const hit = events.find((e) => e.toStage === stage);
  return hit?.createdAt ?? (stage === "received" ? fallbackCreatedAt || null : null);
}

function formatWhen(iso: string, locale: string) {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(locale === "en" ? "en-US" : "zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

type Props = {
  stage?: string;
  status?: string;
  stageEvents?: StageEvent[];
  createdAt?: string;
  className?: string;
};

export function HelpStageStepper({
  stage,
  status,
  stageEvents,
  createdAt,
  className = "",
}: Props) {
  const { t, locale } = useI18n();
  const current = (HELP_STAGE_ORDER.includes(stage as HelpStage)
    ? stage
    : "received") as HelpStage;
  const currentIdx = HELP_STAGE_ORDER.indexOf(current);
  const terminal =
    status && TERMINAL_STATUSES.has(status) ? status : null;

  return (
    <div className={`stage-stepper ${className}`.trim()}>
      <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm font-medium text-[var(--navy)]">{t("stageProgress")}</p>
        {terminal && (
          <span className="status-pill stage-terminal">
            {t(TERMINAL_LABEL_KEY[terminal] || "statusResolved")}
          </span>
        )}
      </div>
      <ol className="stage-track">
        {HELP_STAGE_ORDER.map((s, idx) => {
          const done = idx < currentIdx;
          const active = idx === currentIdx;
          const reached = done || active ? stageReachedAt(s, stageEvents, createdAt) : null;
          return (
            <li
              key={s}
              className={`stage-step ${done ? "is-done" : ""} ${active ? "is-current" : ""}`}
            >
              <span className="stage-dot" aria-hidden />
              <div className="stage-copy">
                <span className="stage-label">{t(STAGE_LABEL_KEY[s])}</span>
                {reached && (
                  <span className="stage-time">{formatWhen(reached, locale)}</span>
                )}
              </div>
            </li>
          );
        })}
      </ol>
    </div>
  );
}

export function adjacentStage(stage: string, delta: -1 | 1): HelpStage | null {
  const idx = HELP_STAGE_ORDER.indexOf(stage as HelpStage);
  if (idx < 0) return null;
  const next = idx + delta;
  if (next < 0 || next >= HELP_STAGE_ORDER.length) return null;
  return HELP_STAGE_ORDER[next];
}
