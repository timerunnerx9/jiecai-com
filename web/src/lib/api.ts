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

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new ApiError(res.status, data.error || "请求失败");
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
      bio?: string;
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
