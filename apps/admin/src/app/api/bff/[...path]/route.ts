import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import {
  ACCESS_COOKIE,
  REFRESH_COOKIE,
  clearAuthCookies,
  getApiBaseUrl,
  isAllowedBffRoute,
  refreshSessionSingleFlight,
  setAuthCookies,
  verifyOrigin,
} from "@/server/security/bff";

async function handle(req: NextRequest, context: { params: Promise<{ path: string[] }> }) {
  const { path } = await context.params;
  const method = req.method.toUpperCase();

  if (!isAllowedBffRoute(method, path)) {
    return NextResponse.json({ error: { code: "forbidden_route", message: "Route not allowed" } }, { status: 403 });
  }

  if (method !== "GET" && method !== "HEAD" && !verifyOrigin(req)) {
    return NextResponse.json({ error: { code: "csrf_origin_mismatch", message: "Invalid origin" } }, { status: 403 });
  }

  const targetPath = "/" + path.join("/");
  const url = new URL(`${getApiBaseUrl()}${targetPath}`);
  req.nextUrl.searchParams.forEach((v, k) => url.searchParams.append(k, v));

  const store = await cookies();
  let accessToken = store.get(ACCESS_COOKIE)?.value;
  const refreshToken = store.get(REFRESH_COOKIE)?.value;

  // Special handling for login: reject owner accounts, store tokens in HttpOnly cookies only
  if (targetPath === "/auth/login" && method === "POST") {
    const bodyText = await req.text();
    const upstream = await fetch(url.toString(), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: bodyText,
      redirect: "error",
    });
    const data = await upstream.json().catch(() => ({}));
    if (!upstream.ok) {
      return NextResponse.json(data, { status: upstream.status, headers: { "Cache-Control": "private, no-store" } });
    }
    const user = data?.data?.user;
    if (user?.role !== "admin") {
      return NextResponse.json(
        { error: { code: "forbidden", message: "Admin access only. Owner accounts cannot sign in here." } },
        { status: 403, headers: { "Cache-Control": "private, no-store" } }
      );
    }
    await setAuthCookies(data.data.access_token, data.data.refresh_token);
    return NextResponse.json(
      { data: { user } },
      { status: 200, headers: { "Cache-Control": "private, no-store" } }
    );
  }

  // Special handling for logout: revoke backend session + clear cookies
  if (targetPath === "/auth/logout" && method === "POST") {
    if (refreshToken) {
      await fetch(url.toString(), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ refresh_token: refreshToken }),
        redirect: "error",
      }).catch(() => null);
    }
    await clearAuthCookies();
    return new NextResponse(null, { status: 204, headers: { "Cache-Control": "private, no-store" } });
  }

  const contentType = req.headers.get("content-type");
  const rawBody = method !== "GET" && method !== "HEAD" ? await req.arrayBuffer() : undefined;

  const forward = async (token?: string) => {
    const headers = new Headers();
    if (token) headers.set("Authorization", `Bearer ${token}`);
    if (contentType) headers.set("Content-Type", contentType);
    return fetch(url.toString(), {
      method,
      headers,
      body: rawBody ? Buffer.from(rawBody) : undefined,
      redirect: "error",
    });
  };

  let upstream = await forward(accessToken);

  if (upstream.status === 401 && refreshToken) {
    const rotated = await refreshSessionSingleFlight(refreshToken);
    if (rotated) {
      await setAuthCookies(rotated.access_token, rotated.refresh_token);
      accessToken = rotated.access_token;
      upstream = await forward(accessToken);
    } else {
      await clearAuthCookies();
    }
  }

  if (upstream.status === 204) {
    return new NextResponse(null, { status: 204, headers: { "Cache-Control": "private, no-store" } });
  }

  const resHeaders = new Headers();
  resHeaders.set("Cache-Control", "private, no-store");
  const upType = upstream.headers.get("content-type");
  if (upType) resHeaders.set("Content-Type", upType);

  const resBody = await upstream.arrayBuffer();
  return new NextResponse(resBody, { status: upstream.status, headers: resHeaders });
}

export const GET = handle;
export const POST = handle;
export const PATCH = handle;
export const DELETE = handle;
