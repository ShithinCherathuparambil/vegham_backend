"use client";

import { useState, useEffect } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Search, RotateCcw, Store } from "lucide-react";
import { bffFetch, ApiError } from "@/shared/lib/bffClient";
import { createShopSchema } from "@/shared/validation/schemas";
import { useToast } from "@/shared/ui/ToastProvider";
import { Skeleton } from "@/shared/ui/Skeleton";
import { LocationPicker } from "@/shared/ui/LocationPicker";
import type { Category, PaginatedResponse, Shop } from "@/shared/types/api";

export default function ShopsPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const queryClient = useQueryClient();
  const { toast } = useToast();

  const [qInput, setQInput] = useState(searchParams.get("q") || "");
  const [debouncedQ, setDebouncedQ] = useState(qInput);
  const categoryId = searchParams.get("category_id") || "";
  const zone = searchParams.get("zone") || "";
  const approvalStatus = searchParams.get("approval_status") || "";
  const isActive = searchParams.get("is_active") || "";
  const page = Number(searchParams.get("page") || "1");

  const [createOpen, setCreateOpen] = useState(false);

  useEffect(() => {
    const t = setTimeout(() => setDebouncedQ(qInput), 300);
    return () => clearTimeout(t);
  }, [qInput]);

  function updateParam(key: string, value: string) {
    const params = new URLSearchParams(searchParams.toString());
    if (value) params.set(key, value);
    else params.delete(key);
    if (key !== "page") params.set("page", "1");
    router.push(`/shops?${params.toString()}`);
  }

  function resetFilters() {
    setQInput("");
    setDebouncedQ("");
    router.push("/shops");
  }

  const { data: categories } = useQuery({
    queryKey: ["catalog", "shop"],
    queryFn: () => bffFetch<{ data: Category[] }>("/catalog?kind=shop").then((r) => r.data),
  });

  const { data: zones } = useQuery({
    queryKey: ["admin", "zones"],
    queryFn: () => bffFetch<{ data: { id: string; number: number; name: string; is_active: boolean }[] }>("/admin/zones").then((r) => r.data),
  });

  const queryStr = new URLSearchParams({
    ...(debouncedQ ? { q: debouncedQ } : {}),
    ...(categoryId ? { category_id: categoryId } : {}),
    ...(zone ? { zone } : {}),
    ...(approvalStatus ? { approval_status: approvalStatus } : {}),
    ...(isActive ? { is_active: isActive } : {}),
    page: String(page),
    page_size: "20",
  }).toString();

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ["admin", "shops", queryStr],
    queryFn: ({ signal }) => bffFetch<PaginatedResponse<Shop>>(`/admin/shops?${queryStr}`, { signal }),
  });

  const shops = data?.data || [];
  const meta = data?.meta || { page: 1, page_size: 20, total: 0 };
  const totalPages = Math.max(1, Math.ceil(meta.total / meta.page_size));

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[#101713]">Shops</h1>
          <p className="mt-1 text-sm text-[#68776D]">
            {meta.total} registered {meta.total === 1 ? "shop" : "shops"}
          </p>
        </div>
        <button
          type="button"
          onClick={() => setCreateOpen(true)}
          className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-[#06291E] px-4 py-2.5 text-sm font-semibold text-[#D4FF32] hover:bg-[#06291E]/90"
        >
          <Plus className="h-4 w-4" />
          Add Shop
        </button>
      </div>

      {/* Filters */}
      <div className="rounded-2xl bg-white p-4 border border-[#101713]/10 shadow-sm grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-6 gap-3">
        <div className="relative lg:col-span-2">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-[#68776D]" />
          <input
            type="search"
            value={qInput}
            onChange={(e) => setQInput(e.target.value)}
            placeholder="Search shop, owner, email..."
            aria-label="Search shops"
            className="w-full min-h-[44px] rounded-xl border border-[#101713]/15 pl-9 pr-3 text-sm"
          />
        </div>

        <select
          aria-label="Filter by category"
          value={categoryId}
          onChange={(e) => updateParam("category_id", e.target.value)}
          className="min-h-[44px] rounded-xl border border-[#101713]/15 px-3 text-sm bg-white"
        >
          <option value="">All Categories</option>
          {categories?.map((c) => (
            <option key={c.id} value={c.id}>{c.name}</option>
          ))}
        </select>

        <select
          aria-label="Filter by zone"
          value={zone}
          onChange={(e) => updateParam("zone", e.target.value)}
          className="min-h-[44px] rounded-xl border border-[#101713]/15 px-3 text-sm bg-white"
        >
          <option value="">All Zones</option>
          {(zones && zones.length > 0
            ? zones.map((z) => (
                <option key={z.id} value={String(z.number)}>
                  {z.name}
                </option>
              ))
            : [1, 2, 3, 4, 5, 6].map((z) => (
                <option key={z} value={String(z)}>
                  Zone {z}
                </option>
              )))}
        </select>

        <select
          aria-label="Filter by approval status"
          value={approvalStatus}
          onChange={(e) => updateParam("approval_status", e.target.value)}
          className="min-h-[44px] rounded-xl border border-[#101713]/15 px-3 text-sm bg-white"
        >
          <option value="">All Statuses</option>
          <option value="pending">Pending</option>
          <option value="approved">Approved</option>
          <option value="rejected">Rejected</option>
        </select>

        <div className="flex gap-2">
          <select
            aria-label="Filter by active state"
            value={isActive}
            onChange={(e) => updateParam("is_active", e.target.value)}
            className="flex-1 min-h-[44px] rounded-xl border border-[#101713]/15 px-3 text-sm bg-white"
          >
            <option value="">Active: All</option>
            <option value="true">Active</option>
            <option value="false">Inactive</option>
          </select>
          <button
            type="button"
            onClick={resetFilters}
            aria-label="Reset filters"
            className="min-h-[44px] min-w-[44px] flex items-center justify-center rounded-xl border border-[#101713]/15 hover:bg-[#F7F8EF]"
          >
            <RotateCcw className="h-4 w-4" />
          </button>
        </div>
      </div>

      {isError && (
        <div role="alert" className="rounded-xl border border-[#C73535]/30 bg-[#C73535]/10 p-4 text-sm text-[#C73535] flex justify-between">
          <span>Failed to load shops.</span>
          <button type="button" onClick={() => refetch()} className="font-semibold underline">Retry</button>
        </div>
      )}

      {/* Desktop Table */}
      <div className="hidden md:block overflow-x-auto rounded-2xl bg-white border border-[#101713]/10 shadow-sm">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-[#101713]/10 bg-[#F7F8EF]/60 text-xs uppercase text-[#68776D]">
            <tr>
              <th className="px-4 py-3">Shop</th>
              <th className="px-4 py-3">Owner</th>
              <th className="px-4 py-3">Category</th>
              <th className="px-4 py-3">Zone</th>
              <th className="px-4 py-3">Approval</th>
              <th className="px-4 py-3">Active</th>
              <th className="px-4 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[#101713]/10">
            {isLoading ? (
              Array.from({ length: 4 }).map((_, i) => (
                <tr key={i}>
                  <td colSpan={7} className="px-4 py-3"><Skeleton className="h-8 w-full" /></td>
                </tr>
              ))
            ) : shops.length === 0 ? (
              <tr><td colSpan={7} className="px-4 py-8 text-center text-[#68776D]">No shops match your filters.</td></tr>
            ) : (
              shops.map((s) => (
                <tr key={s.id} className="hover:bg-[#F7F8EF]/40">
                  <td className="px-4 py-3 font-medium text-[#101713]">
                    <div className="flex items-center gap-3">
                      <div className="h-9 w-9 rounded-lg bg-[#06291E]/10 flex items-center justify-center overflow-hidden shrink-0">
                        {s.photo_id ? (
                          <img src={`/api/bff/media/${s.photo_id}`} alt={s.name} className="h-full w-full object-cover" />
                        ) : (
                          <Store className="h-4 w-4 text-[#06291E]" />
                        )}
                      </div>
                      <span>{s.name}</span>
                    </div>
                  </td>
                  <td className="px-4 py-3">
                    <div className="text-[#101713]">{s.owner.name}</div>
                    <div className="text-xs text-[#68776D]">{s.owner.email}</div>
                  </td>
                  <td className="px-4 py-3 text-[#68776D]">{s.category.name}</td>
                  <td className="px-4 py-3">{s.zone_name || `Zone ${s.zone}`}</td>
                  <td className="px-4 py-3">
                    <StatusBadge status={s.approval_status} />
                  </td>
                  <td className="px-4 py-3">
                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium ${s.is_active ? "bg-[#16834A]/15 text-[#16834A]" : "bg-[#68776D]/15 text-[#68776D]"}`}>
                      {s.is_active ? "Active" : "Inactive"}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-right">
                    <Link
                      href={`/shops/${s.id}`}
                      className="inline-flex min-h-[36px] items-center rounded-lg border border-[#101713]/15 px-3 py-1 text-xs font-semibold text-[#101713] hover:bg-[#F7F8EF]"
                    >
                      Manage
                    </Link>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Mobile Cards */}
      <div className="md:hidden space-y-3">
        {shops.map((s) => (
          <Link
            key={s.id}
            href={`/shops/${s.id}`}
            className="block rounded-2xl bg-white p-4 border border-[#101713]/10 shadow-sm space-y-2"
          >
            <div className="flex items-center justify-between">
              <span className="font-semibold text-[#101713]">{s.name}</span>
              <StatusBadge status={s.approval_status} />
            </div>
            <p className="text-xs text-[#68776D]">{s.owner.name} · {s.owner.email}</p>
            <div className="flex items-center justify-between text-xs pt-1">
              <span>{s.category.name} · {s.zone_name || `Zone ${s.zone}`}</span>
              <span className={s.is_active ? "text-[#16834A] font-medium" : "text-[#68776D]"}>
                {s.is_active ? "Active" : "Inactive"}
              </span>
            </div>
          </Link>
        ))}
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex items-center justify-between">
          <button
            type="button"
            disabled={page <= 1}
            onClick={() => updateParam("page", String(page - 1))}
            className="min-h-[44px] rounded-xl border border-[#101713]/15 bg-white px-4 text-sm disabled:opacity-50"
          >
            Previous
          </button>
          <span className="text-sm text-[#68776D]">Page {page} of {totalPages}</span>
          <button
            type="button"
            disabled={page >= totalPages}
            onClick={() => updateParam("page", String(page + 1))}
            className="min-h-[44px] rounded-xl border border-[#101713]/15 bg-white px-4 text-sm disabled:opacity-50"
          >
            Next
          </button>
        </div>
      )}

      {createOpen && (
        <CreateShopModal
          categories={categories || []}
          zones={zones || []}
          onClose={() => setCreateOpen(false)}
          onCreated={() => {
            setCreateOpen(false);
            toast("Shop created in pending status", "success");
            queryClient.invalidateQueries({ queryKey: ["admin", "shops"] });
            queryClient.invalidateQueries({ queryKey: ["admin", "dashboard"] });
          }}
        />
      )}
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  const styles =
    status === "approved"
      ? "bg-[#16834A]/15 text-[#16834A]"
      : status === "rejected"
      ? "bg-[#C73535]/15 text-[#C73535]"
      : "bg-[#B7791F]/15 text-[#B7791F]";
  return (
    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium capitalize ${styles}`}>
      {status}
    </span>
  );
}

function CreateShopModal({
  categories,
  zones,
  onClose,
  onCreated,
}: {
  categories: Category[];
  zones: { id: string; number: number; name: string; is_active: boolean }[];
  onClose: () => void;
  onCreated: () => void;
}) {
  const [form, setForm] = useState({
    owner_name: "",
    shop_name: "",
    mobile: "",
    email: "",
    password: "",
    category_id: categories[0]?.id || "",
    address: "",
    zone: "1",
    latitude: "11.145",
    longitude: "75.964",
  });
  const [photoFile, setPhotoFile] = useState<File | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);

    let photoId: string | null = null;
    setSubmitting(true);
    try {
      if (photoFile) {
        const fd = new FormData();
        fd.append("file", photoFile);
        const up = await bffFetch<{ data: { id: string } }>("/media", {
          method: "POST",
          body: fd,
        });
        photoId = up.data.id;
      }

      const parsed = createShopSchema.safeParse({
        ...form,
        photo_id: photoId,
      });
      if (!parsed.success) {
        setError(parsed.error.issues[0]?.message || "Invalid shop fields");
        setSubmitting(false);
        return;
      }

      await bffFetch("/admin/shops", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(parsed.data),
      });
      onCreated();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Failed to create shop");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 overflow-y-auto">
      <div className="w-full max-w-lg rounded-2xl bg-white p-6 shadow-xl">
        <h2 className="text-xl font-bold text-[#101713]">Create Shop & Owner</h2>
        <p className="mt-1 text-xs text-[#68776D]">
          New shops start as Pending. Owner will be required to change temporary password on first login.
        </p>

        {error && (
          <div role="alert" className="mt-3 rounded-xl bg-[#C73535]/10 p-3 text-sm text-[#C73535]">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="mt-4 space-y-3">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <input
              placeholder="Owner Name"
              required
              value={form.owner_name}
              onChange={(e) => setForm({ ...form, owner_name: e.target.value })}
              className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
            <input
              placeholder="Mobile (10 digits)"
              required
              inputMode="numeric"
              maxLength={10}
              pattern="[6-9][0-9]{9}"
              value={form.mobile}
              onChange={(e) => setForm({ ...form, mobile: e.target.value.replace(/\D/g, "").slice(0, 10) })}
              className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <input
              type="email"
              placeholder="Owner Email"
              required
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
            <input
              type="password"
              placeholder="Temp Password (8+ chars)"
              required
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
          </div>
          <input
            placeholder="Shop Name"
            required
            value={form.shop_name}
            onChange={(e) => setForm({ ...form, shop_name: e.target.value })}
            className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
          />
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <select
              value={form.category_id}
              onChange={(e) => setForm({ ...form, category_id: e.target.value })}
              className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm bg-white"
            >
              {categories.map((c) => (
                <option key={c.id} value={c.id}>{c.name}</option>
              ))}
            </select>
            <select
              value={form.zone}
              onChange={(e) => setForm({ ...form, zone: e.target.value })}
              className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm bg-white"
            >
              {zones.length > 0
                ? zones.map((z) => (
                    <option key={z.id} value={String(z.number)}>
                      {z.name}
                    </option>
                  ))
                : [1, 2, 3, 4, 5, 6].map((z) => (
                    <option key={z} value={String(z)}>
                      Zone {z}
                    </option>
                  ))}
            </select>
          </div>
          <input
            placeholder="Address"
            required
            value={form.address}
            onChange={(e) => setForm({ ...form, address: e.target.value })}
            className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
          />
          <LocationPicker
            latitude={form.latitude}
            longitude={form.longitude}
            onChange={(lat, lng) => setForm({ ...form, latitude: lat, longitude: lng })}
          />
          <div>
            <label className="block text-xs font-medium text-[#68776D] mb-1.5">Shop Photo (JPEG/PNG/WebP, max 5MB)</label>
            <div className="flex items-center gap-3">
              <label className="inline-flex min-h-[40px] cursor-pointer items-center gap-2 rounded-xl border border-[#101713]/20 bg-white px-4 text-xs font-semibold text-[#101713] hover:bg-[#F7F8EF]">
                Choose Photo
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  onChange={(e) => setPhotoFile(e.target.files?.[0] || null)}
                  className="sr-only"
                />
              </label>
              <span className="text-xs text-[#68776D] truncate max-w-[200px]">
                {photoFile ? photoFile.name : "No file chosen"}
              </span>
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-2">
            <button type="button" onClick={onClose} className="min-h-[44px] rounded-xl border border-[#101713]/15 px-4 text-sm">
              Cancel
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="min-h-[44px] rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32] disabled:opacity-60"
            >
              {submitting ? "Creating..." : "Create Shop"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
