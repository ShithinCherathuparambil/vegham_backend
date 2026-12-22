"use client";

import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Pencil, Trash2 } from "lucide-react";
import { bffFetch, ApiError } from "@/shared/lib/bffClient";
import { ConfirmDialog } from "@/shared/ui/ConfirmDialog";
import { useToast } from "@/shared/ui/ToastProvider";
import { Skeleton } from "@/shared/ui/Skeleton";
import type { Category } from "@/shared/types/api";

export default function CategoriesPage() {
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [kindFilter, setKindFilter] = useState<"shop" | "product">("shop");
  const [parentFilter, setParentFilter] = useState<string>("");
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Category | null>(null);
  const [deleting, setDeleting] = useState<Category | null>(null);
  const [name, setName] = useState("");
  const [kind, setKind] = useState<"shop" | "product">("shop");
  const [parentId, setParentId] = useState("");
  const [allowAllSubcategories, setAllowAllSubcategories] = useState(false);
  const [busy, setBusy] = useState(false);

  const { data: allCategories, isLoading } = useQuery({
    queryKey: ["admin", "categories", "all"],
    queryFn: () => bffFetch<{ data: Category[] }>("/admin/categories").then((r) => r.data),
  });

  const mainCategories = (allCategories || []).filter((c) => c.kind === "shop");
  const categories = (allCategories || []).filter((c) => {
    if (c.kind !== kindFilter) return false;
    if (kindFilter === "product" && parentFilter && c.parent_id !== parentFilter) return false;
    return true;
  });

  function openCreate() {
    setEditing(null);
    setName("");
    const defaultKind = kindFilter || "shop";
    setKind(defaultKind);
    setParentId(mainCategories[0]?.id || "");
    setAllowAllSubcategories(false);
    setModalOpen(true);
  }

  function openEdit(c: Category) {
    setEditing(c);
    setName(c.name);
    setKind(c.kind);
    setParentId(c.parent_id || mainCategories[0]?.id || "");
    setAllowAllSubcategories(Boolean(c.allow_all_subcategories));
    setModalOpen(true);
  }

  async function handleSave(e: React.FormEvent) {
    e.preventDefault();
    if (!name.trim()) return;
    setBusy(true);
    try {
      if (editing) {
        await bffFetch(`/admin/categories/${editing.id}`, {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            name: name.trim(),
            ...(editing.kind === "product" ? { parent_id: parentId } : { allow_all_subcategories: allowAllSubcategories }),
          }),
        });
        toast("Category updated", "success");
      } else {
        await bffFetch("/admin/categories", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            kind,
            name: name.trim(),
            ...(kind === "product" ? { parent_id: parentId } : { allow_all_subcategories: allowAllSubcategories }),
          }),
        });
        toast("Category created", "success");
      }
      setModalOpen(false);
      await queryClient.invalidateQueries({ queryKey: ["admin", "categories"] });
      await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Failed to save category", "error");
    } finally {
      setBusy(false);
    }
  }

  async function handleDelete() {
    if (!deleting) return;
    setBusy(true);
    try {
      await bffFetch(`/admin/categories/${deleting.id}`, { method: "DELETE" });
      toast(`${deleting.name} deleted`, "success");
      setDeleting(null);
      await queryClient.invalidateQueries({ queryKey: ["admin", "categories"] });
      await queryClient.invalidateQueries({ queryKey: ["catalog"] });
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Cannot delete category", "error");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-[#101713]">Categories & Subcategories</h1>
          <p className="mt-1 text-sm text-[#68776D]">
            Main categories define shop types; subcategories belong to a main category.
          </p>
        </div>
        <button
          type="button"
          onClick={openCreate}
          className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32]"
        >
          <Plus className="h-4 w-4" />
          Add Category
        </button>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        {(["shop", "product"] as const).map((k) => (
          <button
            key={k}
            type="button"
            onClick={() => setKindFilter(k)}
            className={`min-h-[38px] rounded-xl px-4 text-xs font-semibold border ${
              kindFilter === k ? "bg-[#06291E] text-[#D4FF32] border-[#06291E]" : "bg-white text-[#101713] border-[#101713]/15"
            }`}
          >
            {k === "shop" ? "Main Categories" : "Subcategories"}
          </button>
        ))}

        {kindFilter === "product" && (
          <select
            aria-label="Filter by parent category"
            value={parentFilter}
            onChange={(e) => setParentFilter(e.target.value)}
            className="min-h-[38px] rounded-xl border border-[#101713]/15 bg-white px-3 text-xs font-medium text-[#101713]"
          >
            <option value="">All Parent Categories</option>
            {mainCategories.map((mc) => (
              <option key={mc.id} value={mc.id}>{mc.name}</option>
            ))}
          </select>
        )}
      </div>

      <div className="rounded-2xl bg-white border border-[#101713]/10 shadow-sm overflow-hidden">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-[#101713]/10 bg-[#F7F8EF]/60 text-xs uppercase text-[#68776D]">
            <tr>
              <th className="px-4 py-3">Name</th>
              <th className="px-4 py-3">Type</th>
              <th className="px-4 py-3">Parent Category</th>
              <th className="px-4 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[#101713]/10">
            {isLoading ? (
              Array.from({ length: 4 }).map((_, i) => (
                <tr key={i}><td colSpan={4} className="px-4 py-3"><Skeleton className="h-7 w-full" /></td></tr>
              ))
            ) : categories.length === 0 ? (
              <tr><td colSpan={4} className="px-4 py-8 text-center text-[#68776D]">No categories found.</td></tr>
            ) : (
              categories.map((c) => (
                <tr key={c.id} className="hover:bg-[#F7F8EF]/40">
                  <td className="px-4 py-3 font-medium text-[#101713]">
                    <div className="flex items-center gap-2">
                      <span>{c.name}</span>
                      {c.kind === "shop" && c.allow_all_subcategories && (
                        <span className="inline-flex rounded-full bg-[#D4FF32] px-2 py-0.5 text-[11px] font-semibold text-[#101713]">
                          All Subcategories
                        </span>
                      )}
                    </div>
                  </td>
                  <td className="px-4 py-3 text-[#68776D]">
                    {c.kind === "shop" ? "Main Category" : "Subcategory"}
                  </td>
                  <td className="px-4 py-3 text-[#68776D]">
                    {c.parent_name || (c.kind === "shop" ? "—" : "Unassigned")}
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <button
                      type="button"
                      onClick={() => openEdit(c)}
                      className="inline-flex items-center gap-1 rounded-lg border border-[#101713]/15 px-2.5 py-1.5 text-xs font-medium hover:bg-[#F7F8EF]"
                    >
                      <Pencil className="h-3.5 w-3.5" /> Edit
                    </button>
                    <button
                      type="button"
                      onClick={() => setDeleting(c)}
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
            <h2 className="text-lg font-bold text-[#101713]">
              {editing ? "Edit Category" : "Add Category / Subcategory"}
            </h2>
            {!editing && (
              <select
                value={kind}
                onChange={(e) => setKind(e.target.value as "shop" | "product")}
                className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm bg-white"
              >
                <option value="shop">Main Category (Shop)</option>
                <option value="product">Subcategory (Under Main Category)</option>
              </select>
            )}
            {(kind === "product" || editing?.kind === "product") && (
              <div>
                <label className="block text-xs font-medium text-[#68776D] mb-1">Parent Main Category</label>
                <select
                  required
                  value={parentId}
                  onChange={(e) => setParentId(e.target.value)}
                  className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm bg-white"
                >
                  {mainCategories.map((mc) => (
                    <option key={mc.id} value={mc.id}>{mc.name}</option>
                  ))}
                </select>
              </div>
            )}
            <input
              required
              placeholder={kind === "shop" ? "Main Category Name (e.g. Grocery)" : "Subcategory Name (e.g. Fruits)"}
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
            />
            {(kind === "shop" || editing?.kind === "shop") && (
              <label className="flex items-center gap-2 text-sm text-[#101713]">
                <input
                  type="checkbox"
                  checked={allowAllSubcategories}
                  onChange={(e) => setAllowAllSubcategories(e.target.checked)}
                />
                Permit all subcategories (e.g. Supermarket / Hypermarket)
              </label>
            )}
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
        title={`Delete ${deleting?.name || "category"}?`}
        description="Categories referenced by existing shops, products, or subcategories cannot be deleted."
        confirmLabel="Delete"
        confirmVariant="danger"
        busy={busy}
        onConfirm={handleDelete}
        onCancel={() => setDeleting(null)}
      />
    </div>
  );
}
