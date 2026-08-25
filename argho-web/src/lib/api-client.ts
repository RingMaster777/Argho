import type { ErrorResponse } from "@/types/api";

const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

export const TOKEN_KEY = "argho_token";
export const USER_KEY = "argho_user";

/** Error thrown for any non-2xx API response. */
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public details?: string
  ) {
    super(message);
    this.name = "ApiError";
  }
}

interface RequestOptions {
  method?: string;
  body?: unknown;
  signal?: AbortSignal;
}

export async function apiRequest<T>(
  path: string,
  options: RequestOptions = {}
): Promise<T> {
  const token =
    typeof window === "undefined" ? null : localStorage.getItem(TOKEN_KEY);

  const res = await fetch(`${API_URL}${path}`, {
    method: options.method ?? "GET",
    headers: {
      ...(options.body !== undefined && { "Content-Type": "application/json" }),
      ...(token && { Authorization: `Bearer ${token}` }),
    },
    body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
    signal: options.signal,
  });

  // Token expired or invalid — clear the session and bounce to login.
  // Login itself also returns 401 on bad credentials, so it is exempt.
  if (res.status === 401 && !path.startsWith("/auth/login")) {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
    window.location.assign("/login");
    throw new ApiError(401, "UNAUTHORIZED", "Session expired. Please sign in again.");
  }

  if (res.status === 204) {
    return undefined as T;
  }

  if (!res.ok) {
    let payload: ErrorResponse | null = null;
    try {
      payload = (await res.json()) as ErrorResponse;
    } catch {
      // Non-JSON error body — fall through to a generic message.
    }
    throw new ApiError(
      res.status,
      payload?.code ?? "UNKNOWN",
      payload?.message ?? `Request failed with status ${res.status}`,
      payload?.details
    );
  }

  return (await res.json()) as T;
}

export const api = {
  get: <T>(path: string, signal?: AbortSignal) =>
    apiRequest<T>(path, { signal }),
  post: <T>(path: string, body?: unknown) =>
    apiRequest<T>(path, { method: "POST", body }),
  put: <T>(path: string, body?: unknown) =>
    apiRequest<T>(path, { method: "PUT", body }),
  del: <T>(path: string) => apiRequest<T>(path, { method: "DELETE" }),
};
