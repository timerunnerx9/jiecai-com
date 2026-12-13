"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

export type Locale = "zh" | "en";

const messages = {
  zh: {
    brand: "杰财网",
    brandLatin: "Jiecai",
    betaBadge: "内测 Closed Beta",
    betaBadgeShort: "内测",
    partnerTagline: "让我们的声音被听见",
    headline: "用中文说清楚，志愿者协助你报警",
    subhead:
      "本平台旨在帮助在美华人用中文说明遭遇，由志愿者协助完成正式报警和求助。我们力求简单、易用，让语言不再成为障碍。",
    volunteer: "我是志愿者",
    volunteerHint: "我想提供帮助，一起传递善意",
    volunteerCta: "加入志愿者",
    joinHelpCta: "我可以帮忙",
    volunteersApplyCta: "我可以帮忙",
    needHelp: "我需要帮助",
    needHelpHint: "我想寻求帮助，我们在这里",
    needHelpCta: "请求帮助",
    emergencyNote: "紧急情况请直接拨打 911",
    memorial: "纪念梁杰财",
    language: "语言",
    login: "登录",
    logout: "退出",
    back: "返回",
    comingSoon: "即将支持",
    navHome: "首页",
    navAbout: "关于我们",
    navVolunteer: "志愿者招募",
    navMyHelp: "我的求助",
    navFaq: "常见问题",
    navPrivacy: "安全与隐私",
    contact: "联系我们",
    profile: "个人资料",
    profileTitle: "个人资料",
    profileHint: "查看并更新你的账号信息",
    profileName: "姓名",
    profileEmail: "邮箱",
    profilePhone: "电话",
    profileLanguage: "界面语言",
    profileRole: "角色",
    profileRoleUser: "普通用户",
    profileRoleVolunteer: "志愿者",
    profileAuthProvider: "登录方式",
    profileSave: "保存更改",
    profileSaved: "已保存",
    profilePassword: "修改密码",
    profileCurrentPassword: "当前密码",
    profileNewPassword: "新密码",
    profileConfirmPassword: "确认新密码",
    profilePasswordSave: "更新密码",
    profilePasswordSaved: "密码已更新",
    profilePasswordMismatch: "两次输入的新密码不一致",
    profilePasswordOAuth: "当前登录方式不支持在此修改密码",
    footerCopy: "© 2026 Jiecai 杰财",
    privacy: "隐私政策",
    terms: "服务条款",
    safety: "安全承诺",
    disclaimer:
      "免责声明：本平台由志愿者提供协助，帮助您用中文整理情况并联系正规报警流程。我们不保证一定能成功立案或获得警方受理，也不替代当地紧急救援与官方执法部门。",
    profileVolunteerLanguages: "志愿者语言能力",
    profileVolunteerLanguagesHint: "选择你可协助的语言与方言，方便按语言匹配求助。",
    profileNotVolunteer: "完成志愿者注册后，可在此编辑语言能力。",
    profileBecomeVolunteer: "前往志愿者注册",
    volLangTitle: "语言能力",
    volLangHint: "至少选择一种：中文/Chinese 或 英语/English",
    volDialectTitle: "中文方言",
    volDialectHint: "选择中文时请勾选你能协助的方言（可多选）",
    volDialectOther: "其他方言说明",
    volDialectOtherPlaceholder: "请简要填写（最多 40 字）",
    volLangRequired: "请至少选择一种语言",
    volDialectRequired: "选择中文时请至少选择一种方言",
    volDialectOtherRequired: "请填写其他方言说明",
    workspaceLanguages: "我的语言",
    workspaceEditLanguages: "编辑语言能力",
    adminVolunteersTitle: "志愿者语言一览",
    adminVolunteersHint: "查看志愿者语言与方言，便于匹配协助。",
    adminLanguages: "语言",
    adminRefresh: "刷新",
    adminEmpty: "暂无记录",
    adminNav: "志愿者审核",
    stageProgress: "求助进度",
    stageReceived: "收到请求",
    stageCallbackConfirm: "回拨确认",
    stageGatheringInfo: "收集信息",
    stageFiledPolice: "提交警局",
    stageUnderInvestigation: "案件调查",
    stageFollowUp: "后续跟进",
    statusResolved: "已完成",
    statusClosed: "已结案",
    statusCancelled: "已取消",
    stageAdvance: "推进一步",
    stageStepBack: "回退一步",
    stageJoinToUpdate: "加入协作后可更新进度",
  },
  en: {
    brand: "Jiecai",
    brandLatin: "Jiecai",
    betaBadge: "Closed Beta",
    betaBadgeShort: "Beta",
    partnerTagline: "Let our voices be heard",
    headline: "Explain clearly in Chinese — volunteers help you report to police",
    subhead:
      "This platform aims to help Chinese speakers in the U.S. describe what they have experienced in Chinese, with volunteers assisting them in completing formal police reports and seeking help. We strive to keep it simple and easy to use, so that language is no longer a barrier.",
    volunteer: "I am a volunteer",
    volunteerHint: "I want to help and pass on kindness",
    volunteerCta: "Join as a volunteer",
    joinHelpCta: "I can help",
    volunteersApplyCta: "I can help",
    needHelp: "I need help",
    needHelpHint: "I want to ask for help — we are here",
    needHelpCta: "Request help",
    emergencyNote: "In an emergency, call 911",
    memorial: "In memory of Jacky Liang",
    language: "Language",
    login: "Log in",
    logout: "Log out",
    back: "Back",
    comingSoon: "Coming soon",
    navHome: "Home",
    navAbout: "About",
    navVolunteer: "Volunteers",
    navMyHelp: "My requests",
    navFaq: "FAQ",
    navPrivacy: "Safety & privacy",
    contact: "Contact",
    profile: "Profile",
    profileTitle: "Profile",
    profileHint: "View and update your account",
    profileName: "Name",
    profileEmail: "Email",
    profilePhone: "Phone",
    profileLanguage: "Language",
    profileRole: "Role",
    profileRoleUser: "Member",
    profileRoleVolunteer: "Volunteer",
    profileAuthProvider: "Sign-in method",
    profileSave: "Save changes",
    profileSaved: "Saved",
    profilePassword: "Change password",
    profileCurrentPassword: "Current password",
    profileNewPassword: "New password",
    profileConfirmPassword: "Confirm new password",
    profilePasswordSave: "Update password",
    profilePasswordSaved: "Password updated",
    profilePasswordMismatch: "New passwords do not match",
    profilePasswordOAuth: "Password change is not available for this sign-in method",
    footerCopy: "© 2026 Jiecai",
    privacy: "Privacy",
    terms: "Terms",
    safety: "Safety promise",
    disclaimer:
      "Disclaimer: This platform is volunteer-assisted. We help you describe the situation in Chinese and connect to formal police reporting. We do not guarantee a case will be filed or accepted, and we do not replace emergency services or official law enforcement.",
    profileVolunteerLanguages: "Volunteer languages",
    profileVolunteerLanguagesHint:
      "Select languages and dialects you can assist with for matching help requests.",
    profileNotVolunteer: "Complete volunteer signup to edit language skills here.",
    profileBecomeVolunteer: "Go to volunteer signup",
    volLangTitle: "Languages",
    volLangHint: "Select at least one: 中文/Chinese or 英语/English",
    volDialectTitle: "Chinese dialects",
    volDialectHint: "When Chinese is selected, choose dialects you can assist with",
    volDialectOther: "Other dialect details",
    volDialectOtherPlaceholder: "Short description (max 40 characters)",
    volLangRequired: "Select at least one language",
    volDialectRequired: "Select at least one dialect when Chinese is selected",
    volDialectOtherRequired: "Please describe the other dialect",
    workspaceLanguages: "My languages",
    workspaceEditLanguages: "Edit languages",
    adminVolunteersTitle: "Volunteer languages",
    adminVolunteersHint: "Review volunteer languages and dialects for matching.",
    adminLanguages: "Languages",
    adminRefresh: "Refresh",
    adminEmpty: "No records",
    adminNav: "Volunteer review",
    stageProgress: "Request progress",
    stageReceived: "Received",
    stageCallbackConfirm: "Callback & confirm",
    stageGatheringInfo: "Gathering info",
    stageFiledPolice: "Filed with police",
    stageUnderInvestigation: "Under investigation",
    stageFollowUp: "Follow-up",
    statusResolved: "Resolved",
    statusClosed: "Closed",
    statusCancelled: "Cancelled",
    stageAdvance: "Advance stage",
    stageStepBack: "Step back",
    stageJoinToUpdate: "Join the case to update progress",
  },
} as const;

export type MessageKey = keyof typeof messages.zh;

type I18nValue = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: MessageKey) => string;
  availableLocales: { code: Locale; label: string; enabled: boolean }[];
};

const I18nContext = createContext<I18nValue | null>(null);
const STORAGE_KEY = "jiecai_locale";

export function I18nProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>("zh");

  useEffect(() => {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved === "zh" || saved === "en") setLocaleState(saved);
    } catch {
      // ignore
    }
  }, []);

  const setLocale = useCallback((next: Locale) => {
    if (next !== "zh" && next !== "en") return;
    setLocaleState(next);
    try {
      localStorage.setItem(STORAGE_KEY, next);
    } catch {
      // ignore
    }
  }, []);

  const t = useCallback(
    (key: MessageKey) => messages[locale][key] ?? messages.zh[key],
    [locale],
  );

  const value = useMemo<I18nValue>(
    () => ({
      locale,
      setLocale,
      t,
      availableLocales: [
        { code: "zh", label: "中文", enabled: true },
        { code: "en", label: "English", enabled: true },
      ],
    }),
    [locale, setLocale, t],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const ctx = useContext(I18nContext);
  if (!ctx) {
    throw new Error("useI18n must be used within I18nProvider");
  }
  return ctx;
}
