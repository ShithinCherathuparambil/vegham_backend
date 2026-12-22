import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { ACCESS_COOKIE, REFRESH_COOKIE, getApiBaseUrl, refreshSessionSingleFlight } from "@/server/security/bff";
import type { UserSummary } from "@/shared/types/api";

export async function requireAdminSession(allowMustChange = false): Promise<UserSummary> {
  const store = await cookies();
  let at = store.get(ACCESS_COOKIE)?.value;
  const rt = store.get(REFRESH_COOKIE)?.value;

  if (!at && !rt) {
    redirect("/login");
  }

  const fetchMe = async (token?: string) => {
    if (!token) return null;
    const res = await fetch(`${getApiBaseUrl()}/auth/me`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    }).catch(() => null);
    if (!res || !res.ok) return null;
    const json = await res.json().catch(() => null);
    return (json?.data as UserSummary) || null;
  };

  let user = await fetchMe(at);
  if (!user && rt) {
    const rotated = await refreshSessionSingleFlight(rt);
    if (rotated) {
      user = await fetchMe(rotated.access_token);
    }
  }

  if (!user || user.role !== "admin") {
    redirect("/login");
  }

  if (user.must_change_password && !allowMustChange) {
    redirect("/change-password");
  }

  return user;
}
