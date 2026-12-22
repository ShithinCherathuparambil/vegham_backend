"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { RefreshCw, AlertTriangle } from "lucide-react";
import { bffFetch } from "@/shared/lib/bffClient";
import { Skeleton } from "@/shared/ui/Skeleton";
import type { DashboardMetrics } from "@/shared/types/api";

export default function DashboardPage() {
  const { data, isLoading, isError, dataUpdatedAt, refetch, isFetching } = useQuery({
    queryKey: ["admin", "dashboard"],
    queryFn: () => bffFetch<{ data: DashboardMetrics }>("/admin/dashboard").then((r) => r.data),
    refetchInterval: 5000,
    refetchIntervalInBackground: false,
  });

  const cards = [
    {
      label: "Total Registered Shops",
      value: data?.total_shops,
      href: "/shops",
      accent: "border-[#101713]/15",
    },
    {
      label: "Active Shops",
      value: data?.active_shops,
      href: "/shops?approval_status=approved&is_active=true",
      accent: "border-[#16834A]/40",
    },
    {
      label: "Pending Approvals",
      value: data?.pending_shops,
      href: "/shops?approval_status=pending",
      accent: "border-[#B7791F]/40",
    },
    {
      label: "Rejected Shops",
      value: data?.rejected_shops,
      href: "/shops?approval_status=rejected",
      accent: "border-[#C73535]/40",
    },
    {
      label: "Total Products",
      value: data?.total_products,
      href: "/shops",
      accent: "border-[#06291E]/30",
    },
  ];

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[#101713]">Dashboard</h1>
          <p className="mt-1 text-sm text-[#68776D] flex items-center gap-2">
            <span className="inline-block h-2 w-2 rounded-full bg-[#16834A] animate-pulse" aria-hidden="true" />
            Live operational overview · Polls every 5s while visible
          </p>
        </div>

        <div className="flex items-center gap-3">
          {dataUpdatedAt > 0 && (
            <span className="text-xs text-[#68776D]">
              Updated {new Date(dataUpdatedAt).toLocaleTimeString()}
            </span>
          )}
          <button
            type="button"
            onClick={() => refetch()}
            className="inline-flex min-h-[44px] items-center gap-2 rounded-xl border border-[#101713]/15 bg-white px-3.5 py-2 text-sm font-medium text-[#101713] hover:bg-[#F7F8EF]"
          >
            <RefreshCw className={`h-4 w-4 ${isFetching ? "animate-spin" : ""}`} />
            Refresh
          </button>
        </div>
      </div>

      {isError && (
        <div role="alert" className="flex items-center justify-between gap-4 rounded-xl border border-[#C73535]/30 bg-[#C73535]/10 px-4 py-3 text-sm text-[#C73535]">
          <div className="flex items-center gap-2">
            <AlertTriangle className="h-4 w-4 shrink-0" />
            <span>Failed to refresh dashboard metrics. Showing last known values if available.</span>
          </div>
          <button type="button" onClick={() => refetch()} className="font-semibold underline">
            Retry
          </button>
        </div>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 gap-4">
        {cards.map((c) => (
          <Link
            key={c.label}
            href={c.href}
            className={`rounded-2xl bg-white p-5 border ${c.accent} shadow-sm hover:shadow-md transition-shadow`}
          >
            <p className="text-sm font-medium text-[#68776D]">{c.label}</p>
            {isLoading ? (
              <Skeleton className="mt-3 h-9 w-16" />
            ) : (
              <p className="mt-3 text-3xl font-bold text-[#101713]">{c.value ?? 0}</p>
            )}
          </Link>
        ))}
      </div>
    </div>
  );
}
