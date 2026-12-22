"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { LayoutDashboard, Store, Tags, MapPin, LogOut, Menu, X } from "lucide-react";
import { useState } from "react";
import { bffFetch } from "@/shared/lib/bffClient";
import type { UserSummary } from "@/shared/types/api";

export function AdminShell({ user, children }: { user: UserSummary; children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const queryClient = useQueryClient();
  const [mobileOpen, setMobileOpen] = useState(false);

  async function handleLogout() {
    await bffFetch("/auth/logout", { method: "POST" }).catch(() => null);
    queryClient.clear();
    router.push("/login");
    router.refresh();
  }

  const navItems = [
    { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
    { href: "/shops", label: "Shops", icon: Store },
    { href: "/categories", label: "Categories", icon: Tags },
    { href: "/zones", label: "Zones", icon: MapPin },
  ];

  const NavContent = () => (
    <div className="flex h-full flex-col justify-between bg-[#06291E] text-[#F7F8EF] p-5">
      <div>
        <div className="flex items-center justify-between">
          <span className="inline-flex items-center gap-2 rounded-full bg-[#D4FF32] px-3 py-1 text-xs font-bold uppercase tracking-wider text-[#101713]">
            Vegham
          </span>
          <button
            type="button"
            onClick={() => setMobileOpen(false)}
            className="lg:hidden p-2 text-[#F7F8EF]"
            aria-label="Close navigation"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <nav className="mt-8 space-y-1.5" aria-label="Main navigation">
          {navItems.map((item) => {
            const active = pathname.startsWith(item.href);
            const Icon = item.icon;
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={() => setMobileOpen(false)}
                className={`flex min-h-[44px] items-center gap-3 rounded-xl px-3.5 py-2.5 text-sm font-medium transition-colors ${
                  active
                    ? "bg-[#D4FF32] text-[#101713]"
                    : "text-[#F7F8EF]/80 hover:bg-white/10 hover:text-white"
                }`}
              >
                <Icon className="h-4 w-4" />
                {item.label}
              </Link>
            );
          })}
        </nav>
      </div>

      <div className="border-t border-white/15 pt-4">
        <div className="mb-3 px-1">
          <p className="text-sm font-medium truncate">{user.name || "Admin"}</p>
          <p className="text-xs text-[#F7F8EF]/60 truncate">{user.email}</p>
        </div>
        <button
          type="button"
          onClick={handleLogout}
          className="flex w-full min-h-[44px] items-center gap-3 rounded-xl px-3.5 py-2.5 text-sm font-medium text-[#F7F8EF]/80 hover:bg-white/10 hover:text-white transition-colors"
        >
          <LogOut className="h-4 w-4" />
          Sign out
        </button>
      </div>
    </div>
  );

  return (
    <div className="min-h-screen flex flex-col lg:flex-row bg-[#F7F8EF]">
      <aside className="hidden lg:block lg:w-64 lg:shrink-0">
        <div className="sticky top-0 h-screen">
          <NavContent />
        </div>
      </aside>

      <header className="lg:hidden flex items-center justify-between bg-[#06291E] text-[#F7F8EF] px-4 py-3">
        <span className="rounded-full bg-[#D4FF32] px-3 py-1 text-xs font-bold uppercase tracking-wider text-[#101713]">
          Vegham
        </span>
        <button
          type="button"
          onClick={() => setMobileOpen(true)}
          aria-label="Open navigation"
          className="min-h-[44px] min-w-[44px] flex items-center justify-center rounded-xl hover:bg-white/10"
        >
          <Menu className="h-5 w-5" />
        </button>
      </header>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 lg:hidden flex">
          <div className="w-64 h-full">
            <NavContent />
          </div>
          <div className="flex-1 bg-black/40" onClick={() => setMobileOpen(false)} />
        </div>
      )}

      <main className="flex-1 min-w-0 p-4 sm:p-6 lg:p-8">{children}</main>
    </div>
  );
}
