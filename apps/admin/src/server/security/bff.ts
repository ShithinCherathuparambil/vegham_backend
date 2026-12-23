import { cookies } from "next/headers";
import crypto from "node:crypto";

export const ACCESS_COOKIE = "vegham_at";
export const REFRESH_COOKIE = "vegham_rt";
export const CSRF_COOKIE = "vegham_csrf";

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function getApiBaseUrl(): string {
  return (process.env.API_BASE_URL || "http://127.0.0.1:8080/api/v1").replace(/\/+$/, "");
}

export function isCookieSecure(): boolean {
  return process.env.COOKIE_SECURE === "true";
}

export function isAllowedBffRoute(method: string, segments: string[]): boolean {
  const path = "/" + segments.join("/");
  if (method === "GET" && path === "/catalog") return true;
  if (method === "POST" && path === "/auth/login") return true;
  if (method === "POST" && path === "/auth/logout") return true;
  if (method === "GET" && path === "/auth/me") return true;
  if (method === "POST" && path === "/auth/change-password") return true;
  if (method === "GET" && path === "/admin/dashboard") return true;
  if ((method === "GET" || method === "POST") && path === "/admin/shops") return true;
  if ((method === "GET" || method === "POST") && (path === "/admin/categories" || path === "/admin/zones")) return true;
  if (
    segments.length === 3 &&
    segments[0] === "admin" &&
    (segments[1] === "categories" || segments[1] === "zones") &&
    UUID_RE.test(segments[2])
  ) {
    return method === "PATCH" || method === "DELETE";
  }
  if (method === "POST" && path === "/media") return true;

  if (segments.length === 2 && segments[0] === "media" && UUID_RE.test(segments[1]) && method === "GET") {
    return true;
  }
  if (segments.length === 3 && segments[0] === "admin" && segments[1] === "shops" && UUID_RE.test(segments[2])) {
    return method === "GET" || method === "PATCH";
  }
  if (
    segments.length === 4 &&
    segments[0] === "admin" &&
    segments[1] === "shops" &&
    UUID_RE.test(segments[2]) &&
    (segments[3] === "approval" || segments[3] === "activation")
  ) {
    return method === "POST";
  }
  if (
    segments.length === 4 &&
    segments[0] === "admin" &&
    segments[1] === "shops" &&
    UUID_RE.test(segments[2]) &&
    segments[3] === "products"
  ) {
    return method === "GET" || method === "POST";
  }
  if (
    segments.length === 5 &&
    segments[0] === "admin" &&
    segments[1] === "shops" &&
    UUID_RE.test(segments[2]) &&
    segments[3] === "products" &&
    UUID_RE.test(segments[4])
  ) {
    return method === "PATCH" || method === "DELETE";
  }
  return false;
}

export function verifyOrigin(req: Request): boolean {
  const origin = req.headers.get("origin");
  if (!origin) return true; // Same-origin non-fetch or server-side
  const allowed = process.env.NEXT_PUBLIC_APP_URL || "http://localhost:3000";
  try {
    const reqUrl = new URL(origin);
    const allowedUrl = new URL(allowed);
    if (reqUrl.origin === allowedUrl.origin) return true;
    const forwardedHost = req.headers.get("x-forwarded-host") || req.headers.get("host");
    if (forwardedHost && reqUrl.host === forwardedHost) return true;
    const isLocalHost = (h: string) => h === "localhost" || h === "127.0.0.1";
    return isLocalHost(reqUrl.hostname) && isLocalHost(allowedUrl.hostname) && reqUrl.port === allowedUrl.port;
  } catch {
    return false;
  }
}

// Single-flight refresh coordination per session (single-process local constraint;
// in a multi-instance deployment, coordinate via Redis/distributed lock).
const inflightRefreshes = new Map<string, Promise<{ access_token: string; refresh_token: string } | null>>();

export async function refreshSessionSingleFlight(refreshToken: string): Promise<{ access_token: string; refresh_token: string } | null> {
  const key = crypto.createHash("sha256").update(refreshToken).digest("hex");
  const existing = inflightRefreshes.get(key);
  if (existing) return existing;

  const promise = (async () => {
    try {
      const res = await fetch(`${getApiBaseUrl()}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
        redirect: "error",
      });
      if (!res.ok) return null;
      const json = await res.json();
      const data = json?.data;
      if (!data?.access_token || !data?.refresh_token) return null;
      return { access_token: data.access_token, refresh_token: data.refresh_token };
    } catch {
      return null;
    } finally {
      inflightRefreshes.delete(key);
    }
  })();

  inflightRefreshes.set(key, promise);
  return promise;
}

export async function setAuthCookies(accessToken: string, refreshToken: string) {
  const store = await cookies();
  const secure = isCookieSecure();
  store.set(ACCESS_COOKIE, accessToken, {
    httpOnly: true,
    sameSite: "lax",
    secure,
    path: "/",
    maxAge: 60 * 15,
  });
  store.set(REFRESH_COOKIE, refreshToken, {
    httpOnly: true,
    sameSite: "lax",
    secure,
    path: "/",
    maxAge: 60 * 60 * 24 * 7,
  });
}

export async function clearAuthCookies() {
  const store = await cookies();
  store.delete(ACCESS_COOKIE);
  store.delete(REFRESH_COOKIE);
}
