import type { AuthResponse, HelpRequest, User, Volunteer } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE ?? "http://localhost:8080/api";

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
  wechat(body: { name: string; openId: string }) {
    return request<AuthResponse>("/auth/wechat", {
      method: "POST",
      body: JSON.stringify(body),
    });
  },
  me(token: string) {
    return request<{ user: User }>("/me", {}, token);
  },
  createHelp(
    body: {
      story: string;
      phone: string;
      email?: string;
      contactName?: string;
    },
    token?: string | null,
  ) {
    return request<HelpRequest>(
      "/help-requests",
      { method: "POST", body: JSON.stringify(body) },
      token,
    );
  },
  listHelp(token: string) {
    return request<{ items: HelpRequest[] }>("/help-requests", {}, token);
  },
  getHelp(token: string, id: string) {
    return request<HelpRequest>(`/help-requests/${id}`, {}, token);
  },
  updateHelp(
    token: string,
    id: string,
    body: { status: string; notes?: string },
  ) {
    return request<HelpRequest>(
      `/help-requests/${id}`,
      { method: "PATCH", body: JSON.stringify(body) },
      token,
    );
  },
  volunteerSignup(
    token: string,
    body: {
      fullName: string;
      phone: string;
      email?: string;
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
};
