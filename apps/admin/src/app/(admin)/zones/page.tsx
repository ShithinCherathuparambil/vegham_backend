"use client";

import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Pencil, Trash2 } from "lucide-react";
import { bffFetch, ApiError } from "@/shared/lib/bffClient";
import { ConfirmDialog } from "@/shared/ui/ConfirmDialog";
import { useToast } from "@/shared/ui/ToastProvider";
import { Skeleton } from "@/shared/ui/Skeleton";

interface ZoneItem {
  id: string;
  number: number;
  name: string;
  is_active: boolean;
}

export default function ZonesPage() {
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ZoneItem | null>(null);
  const [deleting, setDeleting] = useState<ZoneItem | null>(null);
  const [number, setNumber] = useState("1");
  const [name, setName] = useState("");
  const [isActive, setIsActive] = useState(true);
  const [busy, setBusy] = useState(false);

  const { data: zones, isLoading } = useQuery({
    queryKey: ["admin", "zones"],
    queryFn: () => bffFetch<{ data: ZoneItem[] }>("/admin/zones").then((r) => r.data),
  });

  function openCreate() {
    setEditing(null);
    setNumber(String((zones?.length || 0) + 1));
    setName("");
    setIsActive(true);
    setModalOpen(true);
  }

  function openEdit(z: ZoneItem) {
    setEditing(z);
    setNumber(String(z.number));
    setName(z.name);
    setIsActive(z.is_active);
    setModalOpen(true);
  }

  async function handleSave(e: React.FormEvent) {
    e.preventDefault();
    if (!name.trim()) return;
    setBusy(true);
    try {
      if (editing) {
        await bffFetch(`/admin/zones/${editing.id}`, {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ number: Number(number), name: name.trim(), is_active: isActive }),
        });
        toast("Zone updated", "success");
      } else {
        await bffFetch("/admin/zones", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ number: Number(number), name: name.trim(), is_active: isActive }),
        });
        toast("Zone created", "success");
      }
      setModalOpen(false);
      await queryClient.invalidateQueries({ queryKey: ["admin", "zones"] });
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Failed to save zone", "error");
    } finally {
      setBusy(false);
    }
  }

  async function handleDelete() {
    if (!deleting) return;
    setBusy(true);
    try {
      await bffFetch(`/admin/zones/${deleting.id}`, { method: "DELETE" });
      toast(`${deleting.name} deleted`, "success");
      setDeleting(null);
      await queryClient.invalidateQueries({ queryKey: ["admin", "zones"] });
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Failed to delete zone", "error");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[#101713]">Delivery Zones</h1>
          <p className="mt-1 text-sm text-[#68776D]">Manage delivery zones and availability</p>
        </div>
        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32]"
        >
          <Plus className="h-4 w-4" />
          Add Zone
        </button>
      </div>

      <div className="rounded-2xl bg-white border border-[#101713]/10 shadow-sm overflow-hidden">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-[#101713]/10 bg-[#F7F8EF]/60 text-xs uppercase text-[#68776D]">
            <tr>
              <th className="px-4 py-3">Zone #</th>
              <th className="px-4 py-3">Name</th>
              <th className="px-4 py-3">Status</th>
              <th className="px-4 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[#101713]/10">
            {isLoading ? (
              Array.from({ length: 4 }).map((_, i) => (
                <tr key={i}><td colSpan={4} className="px-4 py-3"><Skeleton className="h-7 w-full" /></td></tr>
              ))
            ) : (zones || []).length === 0 ? (
              <tr><td colSpan={4} className="px-4 py-8 text-center text-[#68776D]">No zones found.</td></tr>
            ) : (
              zones?.map((z) => (
                <tr key={z.id} className="hover:bg-[#F7F8EF]/40">
                  <td className="px-4 py-3 font-medium text-[#101713]">Zone {z.number}</td>
                  <td className="px-4 py-3 text-[#101713]">{z.name}</td>
                  <td className="px-4 py-3">
                    <span className={`inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium ${z.is_active ? "bg-[#16834A]/15 text-[#16834A]" : "bg-[#68776D]/15 text-[#68776D]"}`}>
                      {z.is_active ? "Active" : "Inactive"}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <button
                      type="button"
                      onClick={() => openEdit(z)}
                      className="inline-flex items-center gap-1 rounded-lg border border-[#101713]/15 px-2.5 py-1.5 text-xs font-medium hover:bg-[#F7F8EF]"
                    >
                      <Pencil className="h-3.5 w-3.5" /> Edit
                    </button>
                    <button
                      type="button"
                      onClick={() => setDeleting(z)}
                      className="inline-flex items-center gap-1 rounded-lg border border-[#C73535]/30 px-2.5 py-1.5 text-xs font-medium text-[#C73535] hover:bg-[#C73535]/10"
                    >
                      <Trash2 className="h-3.5 w-3.5" /> Delete
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {modalOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
          <form onSubmit={handleSave} className="w-full max-w-md rounded-2xl bg-white p-6 space-y-4 shadow-xl">
            <h2 className="text-lg font-bold text-[#101713]">{editing ? "Edit Zone" : "Add Zone"}</h2>
            <input
              required
              type="number"
              min={1}
              placeholder="Zone Number"
              value={number}
              onChange={(e) => setNumber(e.target.value)}
              className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
            <input
              required
              placeholder="Zone Name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={isActive} onChange={(e) => setIsActive(e.target.checked)} />
              Active
            </label>
            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => setModalOpen(false)} className="min-h-[44px] rounded-xl border px-4 text-sm">
                Cancel
              </button>
              <button type="submit" disabled={busy} className="min-h-[44px] rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32]">
                {busy ? "Saving..." : "Save"}
              </button>
            </div>
          </form>
        </div>
      )}

      <ConfirmDialog
        open={Boolean(deleting)}
        title={`Delete ${deleting?.name || "zone"}?`}
        description="This will remove the zone from the zones catalog."
        confirmLabel="Delete"
        confirmVariant="danger"
        busy={busy}
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />
    </div>
  );
}
