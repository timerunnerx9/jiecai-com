"use client";

import {
  DIALECT_OTHER_MAX,
  toggleCode,
  VOLUNTEER_DIALECT_OPTIONS,
  VOLUNTEER_LANGUAGE_OPTIONS,
} from "@/lib/volunteer-languages";
import { useI18n } from "@/lib/i18n";

type Props = {
  languages: string[];
  dialects: string[];
  dialectOther: string;
  onLanguagesChange: (next: string[]) => void;
  onDialectsChange: (next: string[]) => void;
  onDialectOtherChange: (next: string) => void;
  disabled?: boolean;
};

export function VolunteerLanguagesFields({
  languages,
  dialects,
  dialectOther,
  onLanguagesChange,
  onDialectsChange,
  onDialectOtherChange,
  disabled,
}: Props) {
  const { t } = useI18n();
  const hasChinese = languages.includes("zh");
  const hasOther = dialects.includes("other");

  return (
    <div className="space-y-4">
      <fieldset className="space-y-2">
        <legend className="text-sm font-medium text-[var(--navy)]">
          {t("volLangTitle")} *
        </legend>
        <p className="text-xs text-[var(--muted)]">{t("volLangHint")}</p>
        <div className="flex flex-wrap gap-3">
          {VOLUNTEER_LANGUAGE_OPTIONS.map((opt) => {
            const checked = languages.includes(opt.code);
            return (
              <label
                key={opt.code}
                className="inline-flex min-h-10 items-center gap-2 text-sm text-[var(--navy)]"
              >
                <input
                  type="checkbox"
                  className="h-4 w-4 accent-[var(--accent)]"
                  checked={checked}
                  disabled={disabled}
                  onChange={() => {
                    const next = toggleCode(languages, opt.code);
                    onLanguagesChange(next);
                    if (!next.includes("zh")) {
                      onDialectsChange([]);
                      onDialectOtherChange("");
                    }
                  }}
                />
                <span>{opt.labelZh}</span>
              </label>
            );
          })}
        </div>
      </fieldset>

      {hasChinese && (
        <fieldset className="space-y-2">
          <legend className="text-sm font-medium text-[var(--navy)]">
            {t("volDialectTitle")} *
          </legend>
          <p className="text-xs text-[var(--muted)]">{t("volDialectHint")}</p>
          <div className="flex flex-wrap gap-3">
            {VOLUNTEER_DIALECT_OPTIONS.map((opt) => {
              const checked = dialects.includes(opt.code);
              return (
                <label
                  key={opt.code}
                  className="inline-flex min-h-10 items-center gap-2 text-sm text-[var(--navy)]"
                >
                  <input
                    type="checkbox"
                    className="h-4 w-4 accent-[var(--accent)]"
                    checked={checked}
                    disabled={disabled}
                    onChange={() => {
                      const next = toggleCode(dialects, opt.code);
                      onDialectsChange(next);
                      if (!next.includes("other")) {
                        onDialectOtherChange("");
                      }
                    }}
                  />
                  <span>{opt.labelZh}</span>
                </label>
              );
            })}
          </div>
          {hasOther && (
            <label className="block space-y-2 text-sm">
              <span>{t("volDialectOther")} *</span>
              <input
                className="field"
                value={dialectOther}
                disabled={disabled}
                maxLength={DIALECT_OTHER_MAX}
                onChange={(e) => onDialectOtherChange(e.target.value)}
                placeholder={t("volDialectOtherPlaceholder")}
              />
              <span className="text-xs text-[var(--muted)]">
                {dialectOther.trim().length}/{DIALECT_OTHER_MAX}
              </span>
            </label>
          )}
        </fieldset>
      )}
    </div>
  );
}
