import type { AuthResult } from "./types";

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public fields: Record<string, string> = {},
    public requestId?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type Token = { value: string; expiresAt: number; userId: string };
type AuthEvent =
  | { kind: "token"; token: Token }
  | { kind: "logout"; redirect?: string }
  | { kind: "refreshing"; until: number };
let token: Token | null = null;
let refreshPromise: Promise<void> | null = null;
let remoteRefreshUntil = 0;
let channel: BroadcastChannel | null = null;
const listeners = new Set<(event: AuthEvent) => void>();

function emit(event: AuthEvent, broadcast = true) {
  if (event.kind === "token") token = event.token;
  if (event.kind === "logout") token = null;
  if (event.kind === "refreshing") remoteRefreshUntil = event.until;
  for (const listener of listeners) listener(event);
  if (broadcast) channel?.postMessage(event);
}

export function connectAuth(listener: (event: AuthEvent) => void) {
  if (typeof BroadcastChannel !== "undefined" && !channel) {
    channel = new BroadcastChannel("bugtracker-session");
    channel.onmessage = (message: MessageEvent<AuthEvent>) => emit(message.data, false);
  }
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function acceptAuth(auth: AuthResult) {
  emit({
    kind: "token",
    token: {
      value: auth.access_token,
      expiresAt: Date.now() + auth.expires_in * 1000,
      userId: auth.user.id,
    },
  });
}

export function clearAuth(redirect?: string) {
  emit({ kind: "logout", redirect });
}

async function errorFrom(response: Response): Promise<ApiError> {
  let body: {
    code?: string;
    message?: string;
    fields?: Record<string, string>;
    request_id?: string;
  } = {};
  try {
    body = await response.json();
  } catch {}
  return new ApiError(
    response.status,
    body.code ?? "request_failed",
    body.message ?? "Сервис временно недоступен. Попробуйте ещё раз.",
    body.fields,
    body.request_id,
  );
}

async function performRefresh() {
  if (token && token.expiresAt > Date.now() + 15000) return;

  const response = await fetch("/api/v1/auth/refresh", {
    method: "POST",
    credentials: "include",
    cache: "no-store",
    signal: AbortSignal.timeout(15000),
  });
  if (!response.ok) throw await errorFrom(response);
  acceptAuth((await response.json()) as AuthResult);
}

export function refreshAccess(force = false): Promise<void> {
  if (force) token = null;
  if (token && token.expiresAt > Date.now() + 15000) return Promise.resolve();
  if (refreshPromise) return refreshPromise;

  refreshPromise = (async () => {
    if (typeof navigator !== "undefined" && navigator.locks) {
      await navigator.locks.request("bugtracker-refresh", performRefresh);
    } else if (remoteRefreshUntil > Date.now()) {
      await new Promise<void>((resolve, reject) => {
        const timeout = setTimeout(() => {
          listeners.delete(onEvent);
          reject(new ApiError(401, "unauthorized", "Войдите в аккаунт снова"));
        }, 16000);
        const onEvent = (event: AuthEvent) => {
          if (event.kind !== "token" && event.kind !== "logout") return;
          clearTimeout(timeout);
          listeners.delete(onEvent);
          if (event.kind === "token") resolve();
          else reject(new ApiError(401, "unauthorized", "Сеанс завершён"));
        };
        listeners.add(onEvent);
      });
    } else {
      emit({ kind: "refreshing", until: Date.now() + 15000 });
      await performRefresh();
    }
  })()
    .catch((error: unknown) => {
      clearAuth();
      throw error;
    })
    .finally(() => {
      refreshPromise = null;
      remoteRefreshUntil = 0;
    });

  return refreshPromise;
}

export async function apiResponse(
  path: string,
  init: RequestInit = {},
  authenticated = true,
): Promise<Response> {
  if (authenticated) await refreshAccess();

  const send = async () => {
    const headers = new Headers(init.headers);
    if (authenticated && token) headers.set("Authorization", `Bearer ${token.value}`);
    try {
      return await fetch(`/api/v1${path}`, {
        ...init,
        headers,
        credentials: "include",
        cache: "no-store",
      });
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") throw error;
      throw new ApiError(
        0,
        "network_error",
        "Нет соединения с сервером. Проверьте сеть и повторите запрос.",
      );
    }
  };

  let response = await send();
  if (response.status === 401 && authenticated) {
    await refreshAccess(true);
    response = await send();
  }
  if (!response.ok) throw await errorFrom(response);
  return response;
}

export async function request<T>(
  path: string,
  options: {
    method?: string;
    body?: unknown;
    key?: string;
    signal?: AbortSignal;
    authenticated?: boolean;
  } = {},
): Promise<T> {
  const headers = new Headers();
  if (options.body !== undefined) headers.set("Content-Type", "application/json");
  if (options.key) headers.set("Idempotency-Key", options.key);

  const response = await apiResponse(
    path,
    {
      method: options.method,
      headers,
      signal: options.signal,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    },
    options.authenticated ?? true,
  );
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

export function teamPath(teamId: string) {
  return `/teams/${encodeURIComponent(teamId)}`;
}
