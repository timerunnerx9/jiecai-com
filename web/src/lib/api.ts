import type {
  AuthResponse,
  FeatureRequest,
  HelpListResult,
  HelpRequest,
  User,
  Volunteer,
  VolunteerStats,
} from "./types";

// Same-origin by default (Next rewrites /api → Go). Override with NEXT_PUBLIC_API_BASE if needed.
const API_BASE = process.env.NEXT_PUBLIC_API_BASE ?? "/api";

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

/** User-facing copy for proxy 5xx, timeouts, and cold-start wakeups. */
export const WAKING_UP_MESSAGE =
  "服务正在唤醒或暂时不可用，请稍候几秒后重试";

export function isTransientNetworkFailure(err: unknown): boolean {
  if (err instanceof ApiError) {
    // 0 = fetch failed; 5xx includes Next/proxy failures when upstream is asleep
    return err.status === 0 || err.status >= 500;
  }
  if (err instanceof TypeError) return true;
  if (err instanceof DOMException && err.name === "AbortError") return true;
  if (err instanceof Error && /timeout|timed out|network/i.test(err.message)) return true;
  return false;
}

export function friendlyApiError(err: unknown, fallback = "请求失败"): string {
  // ApiError messages from request() already use waking-up copy for bare 5xx/proxy failures
  if (err instanceof ApiError) return err.message || fallback;
  if (isTransientNetworkFailure(err)) return WAKING_UP_MESSAGE;
  if (err instanceof Error && err.message) return err.message;
  return fallback;
}

async function request<T>(
  path: string,
  options: RequestInit = {},
  token?: string | null,
): Promise<T> {
  const headers = new Headers(options.headers);
  headers.set("Content-Type", "application/json");
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  let res: Response;
  try {
    res = await fetch(`${API_BASE}${path}`, {
      ...options,
      headers,
    });
  } catch {
    throw new ApiError(0, WAKING_UP_MESSAGE);
  }

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const fallback = res.status >= 500 ? WAKING_UP_MESSAGE : "请求失败";
    throw new ApiError(res.status, data.error || fallback);
  }
  return data as T;
}

export type HelpListParams = {
  q?: string;
  status?: string;
  state?: string;
  sort?: string;
  page?: number;
  pageSize?: number;
};

export const api = {
  register(body: {
    name: string;
    email?: string;
    phone?: string;
    password: string;
  }) {
    return request<AuthResponse>("/auth/register", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },
  login(body: { email?: string; phone?: string; password: string }) {
    return request<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },
  demoStatus() {
    return request<{ enabled: boolean }>("/auth/demo-status", {
      method: "GET",
    });
  },
  google(body: { name: string; email: string }) {
    return request<AuthResponse>("/auth/google", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },
  me(token: string) {
    return request<{ user: User; volunteerStatus?: string; isAdmin?: boolean }>(
      "/me",
      {},
      token,
    );
  },
  listAdminVolunteers(token: string, status?: string) {
    const qs = status && status !== "all" ? `?status=${encodeURIComponent(status)}` : "";
    return request<{ items: Volunteer[] }>(`/admin/volunteers${qs}`, {}, token);
  },
  approveVolunteer(token: string, id: string) {
    return request<Volunteer>(
      `/admin/volunteers/${id}/approve`,
      { method: "POST", body: "{}" },
      token,
    );
  },
  rejectVolunteer(token: string, id: string) {
    return request<Volunteer>(
      `/admin/volunteers/${id}/reject`,
      { method: "POST", body: "{}" },
      token,
    );
  },
  updateMe(
    token: string,
    body: { name: string; email?: string; phone?: string; locale?: string },
  ) {
    return request<{ user: User }>(
      "/me",
      { method: "PATCH", body: JSON.stringify(body) },
      token,
    );
  },
  changePassword(
    token: string,
    body: { currentPassword: string; newPassword: string },
  ) {
    return request<{ ok: string }>(
      "/me/password",
      { method: "POST", body: JSON.stringify(body) },
      token,
    );
  },
  listMyHelp(token: string, params: { page?: number; pageSize?: number } = {}) {
    const qs = new URLSearchParams();
    if (params.page) qs.set("page", String(params.page));
    if (params.pageSize) qs.set("pageSize", String(params.pageSize));
    const suffix = qs.toString() ? `?${qs}` : "";
    return request<HelpListResult>(`/me/help-requests${suffix}`, {}, token);
  },
  createHelp(
    body: {
      story: string;
      phone: string;
      email?: string;
      contactName?: string;
      state?: string;
      city?: string;
      consentAge: boolean;
      consentContact: boolean;
      consentTruth: boolean;
      submitterRole: "self" | "authorized";
    },
    token?: string | null,
  ) {
    return request<HelpRequest>(
      "/help-requests",
      { method: "POST", body: JSON.stringify(body) },
      token,
    );
  },
  listHelp(token: string, params: HelpListParams = {}) {
    const qs = new URLSearchParams();
    if (params.q) qs.set("q", params.q);
    if (params.status) qs.set("status", params.status);
    if (params.state) qs.set("state", params.state);
    if (params.sort) qs.set("sort", params.sort);
    if (params.page) qs.set("page", String(params.page));
    if (params.pageSize) qs.set("pageSize", String(params.pageSize));
    const suffix = qs.toString() ? `?${qs}` : "";
    return request<HelpListResult>(`/help-requests${suffix}`, {}, token);
  },
  getHelp(token: string, id: string) {
    return request<HelpRequest>(`/help-requests/${id}`, {}, token);
  },
  updateHelp(token: string, id: string, body: { status: string }) {
    return request<HelpRequest>(
      `/help-requests/${id}`,
      { method: "PATCH", body: JSON.stringify(body) },
      token,
    );
  },
  updateHelpStage(
    token: string,
    id: string,
    body: { stage: string; confirmationNote?: string; policeReportNumber?: string },
  ) {
    return request<HelpRequest>(
      `/help-requests/${id}/stage`,
      { method: "PATCH", body: JSON.stringify(body) },
      token,
    );
  },
  addHelpNote(token: string, id: string, body: string) {
    return request<HelpRequest>(
      `/help-requests/${id}/notes`,
      { method: "POST", body: JSON.stringify({ body }) },
      token,
    );
  },
  joinHelp(token: string, id: string) {
    return request<HelpRequest>(
      `/help-requests/${id}/join`,
      { method: "POST", body: "{}" },
      token,
    );
  },
  volunteerStats(token: string) {
    return request<VolunteerStats>("/volunteer/stats", {}, token);
  },
  volunteerSignup(
    token: string,
    body: {
      fullName: string;
      phone: string;
      email?: string;
      state: string;
      city?: string;
      languages?: string;
      volunteerLanguages: string[];
      volunteerDialects?: string[];
      dialectOther?: string;
      bio?: string;
      acceptConfidentiality: boolean;
    },
  ) {
    return request<Volunteer>(
      "/volunteer/signup",
      { method: "POST", body: JSON.stringify(body) },
      token,
    );
  },
  volunteerMe(token: string) {
    return request<Volunteer>("/volunteer/me", {}, token);
  },
  acceptConfidentiality(token: string) {
    return request<Volunteer>(
      "/volunteer/me/confidentiality",
      { method: "POST", body: "{}" },
      token,
    );
  },
  updateVolunteerLanguages(
    token: string,
    body: {
      volunteerLanguages: string[];
      volunteerDialects?: string[];
      dialectOther?: string;
    },
  ) {
    return request<Volunteer>(
      "/volunteer/me",
      { method: "PATCH", body: JSON.stringify(body) },
      token,
    );
  },
  listFeatureRequests() {
    return request<{ items: FeatureRequest[] }>("/feature-requests");
  },
  createFeatureRequest(
    body: { body: string; authorName?: string },
    token?: string | null,
  ) {
    return request<FeatureRequest>(
      "/feature-requests",
      { method: "POST", body: JSON.stringify(body) },
      token,
    );
  },
};
