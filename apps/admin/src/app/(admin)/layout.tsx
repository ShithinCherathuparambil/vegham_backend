import { requireAdminSession } from "@/server/auth/session";
import { AdminShell } from "@/shared/ui/AdminShell";

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  const user = await requireAdminSession(false);
  return <AdminShell user={user}>{children}</AdminShell>;
}
