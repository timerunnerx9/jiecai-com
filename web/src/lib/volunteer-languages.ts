export const VOLUNTEER_LANGUAGE_OPTIONS = [
  { code: "zh", labelZh: "中文/Chinese", labelEn: "中文/Chinese" },
  { code: "en", labelZh: "英语/English", labelEn: "英语/English" },
] as const;

export const VOLUNTEER_DIALECT_OPTIONS = [
  { code: "mandarin", labelZh: "普通话 Mandarin", labelEn: "普通话 Mandarin" },
  { code: "cantonese", labelZh: "粤语 Cantonese", labelEn: "粤语 Cantonese" },
  { code: "taishanese", labelZh: "台山话 Taishanese", labelEn: "台山话 Taishanese" },
  { code: "hokkien", labelZh: "闽南语 Hokkien/Minnan", labelEn: "闽南语 Hokkien/Minnan" },
  {
    code: "shanghainese",
    labelZh: "上海话 Shanghainese",
    labelEn: "上海话 Shanghainese",
  },
  { code: "hakka", labelZh: "客家话 Hakka", labelEn: "客家话 Hakka" },
  { code: "teochew", labelZh: "潮汕话 Teochew", labelEn: "潮汕话 Teochew" },
  { code: "other", labelZh: "其他 Other", labelEn: "其他 Other" },
] as const;

export const DIALECT_OTHER_MAX = 40;

export type VolunteerLanguageCode = (typeof VOLUNTEER_LANGUAGE_OPTIONS)[number]["code"];
export type VolunteerDialectCode = (typeof VOLUNTEER_DIALECT_OPTIONS)[number]["code"];

export function toggleCode<T extends string>(list: T[], code: T): T[] {
  return list.includes(code) ? list.filter((c) => c !== code) : [...list, code];
}

export function formatVolunteerLanguages(input: {
  volunteerLanguages?: string[];
  volunteerDialects?: string[];
  dialectOther?: string;
  languages?: string;
}): string {
  const langs = input.volunteerLanguages || [];
  if (langs.length === 0) {
    return input.languages?.trim() || "";
  }
  const parts: string[] = [];
  for (const code of langs) {
    const opt = VOLUNTEER_LANGUAGE_OPTIONS.find((o) => o.code === code);
    let label = opt?.labelZh || code;
    if (code === "zh") {
      const dias = input.volunteerDialects || [];
      if (dias.length > 0) {
        const diaLabels = dias.map((d) => {
          const dOpt = VOLUNTEER_DIALECT_OPTIONS.find((o) => o.code === d);
          if (d === "other" && input.dialectOther?.trim()) {
            return `${dOpt?.labelZh || d}: ${input.dialectOther.trim()}`;
          }
          return dOpt?.labelZh || d;
        });
        label = `${label} (${diaLabels.join(", ")})`;
      }
    }
    parts.push(label);
  }
  return parts.join("; ");
}
