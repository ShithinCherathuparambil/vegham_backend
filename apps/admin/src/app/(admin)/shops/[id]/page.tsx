"use client";

import { use, useState } from "react";
import Link from "next/link";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, CheckCircle2, XCircle, Power, Package, Plus, Pencil, Trash2 } from "lucide-react";
import { bffFetch, ApiError } from "@/shared/lib/bffClient";
import { formatPaiseToINR, patchShopSchema } from "@/shared/validation/schemas";
import { ConfirmDialog } from "@/shared/ui/ConfirmDialog";
import { useToast } from "@/shared/ui/ToastProvider";
import { LocationPicker } from "@/shared/ui/LocationPicker";
import type { Category, PaginatedResponse, Product, Shop } from "@/shared/types/api";

export default function ShopDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const queryClient = useQueryClient();
  const { toast } = useToast();

  const [tab, setTab] = useState<"details" | "products">("details");
  const [editing, setEditing] = useState(false);
  const [approveConfirmOpen, setApproveConfirmOpen] = useState(false);
  const [toggleConfirmOpen, setToggleConfirmOpen] = useState(false);
  const [rejectOpen, setRejectOpen] = useState(false);
  const [rejectReason, setRejectReason] = useState("");
  const [productModalOpen, setProductModalOpen] = useState(false);
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [deletingProduct, setDeletingProduct] = useState<Product | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const { data: shop, isLoading, isError, refetch } = useQuery({
    queryKey: ["admin", "shop", id],
    queryFn: () => bffFetch<{ data: Shop }>(`/admin/shops/${id}`).then((r) => r.data),
  });

  const { data: categories } = useQuery({
    queryKey: ["catalog", "shop"],
    queryFn: () => bffFetch<{ data: Category[] }>("/catalog?kind=shop").then((r) => r.data),
  });

  const { data: productCategories } = useQuery({
    queryKey: ["catalog", "product", shop?.category.id],
    queryFn: () =>
      bffFetch<{ data: Category[] }>(`/catalog?kind=product&parent_id=${shop!.category.id}`).then((r) => r.data),
    enabled: tab === "products" && Boolean(shop?.category.id),
  });

  const { data: productsData, isLoading: productsLoading } = useQuery({
    queryKey: ["admin", "shop", id, "products"],
    queryFn: () => bffFetch<PaginatedResponse<Product>>(`/admin/shops/${id}/products?page=1&page_size=50`),
    enabled: tab === "products",
  });

  async function handleApprove() {
    if (!shop) return;
    setActionError(null);
    setBusy(true);
    try {
      await bffFetch(`/admin/shops/${shop.id}/approval`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ decision: "approved", version: shop.version }),
      });
      setApproveConfirmOpen(false);
      toast(`${shop.name} approved and activated`, "success");
      await invalidateAll();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Approval failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleReject(e: React.FormEvent) {
    e.preventDefault();
    if (!shop || !rejectReason.trim()) return;
    setActionError(null);
    setBusy(true);
    try {
      await bffFetch(`/admin/shops/${shop.id}/approval`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ decision: "rejected", reason: rejectReason.trim(), version: shop.version }),
      });
      setRejectOpen(false);
      setRejectReason("");
      toast(`${shop.name} rejected`, "warning");
      await invalidateAll();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Rejection failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleToggleActive() {
    if (!shop) return;
    setActionError(null);
    setBusy(true);
    try {
      await bffFetch(`/admin/shops/${shop.id}/activation`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ is_active: !shop.is_active, version: shop.version }),
      });
      setToggleConfirmOpen(false);
      toast(`${shop.name} ${shop.is_active ? "deactivated" : "activated"}`, "success");
      await invalidateAll();
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Activation update failed");
    } finally {
      setBusy(false);
    }
  }

  async function handleDeleteProduct() {
    if (!shop || !deletingProduct) return;
    setBusy(true);
    try {
      await bffFetch(`/admin/shops/${shop.id}/products/${deletingProduct.id}`, { method: "DELETE" });
      setDeletingProduct(null);
      toast(`${deletingProduct.name} deleted`, "success");
      await queryClient.invalidateQueries({ queryKey: ["admin", "shop", id, "products"] });
      await queryClient.invalidateQueries({ queryKey: ["admin", "dashboard"] });
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Delete failed", "error");
    } finally {
      setBusy(false);
    }
  }

  async function invalidateAll() {
    await queryClient.invalidateQueries({ queryKey: ["admin", "shop", id] });
    await queryClient.invalidateQueries({ queryKey: ["admin", "shops"] });
    await queryClient.invalidateQueries({ queryKey: ["admin", "dashboard"] });
  }

  if (isLoading) return <div className="p-8 text-sm text-[#68776D]">Loading shop details...</div>;
  if (isError || !shop) {
    return (
      <div className="p-8 space-y-3">
        <p className="text-sm text-[#C73535]">Failed to load shop.</p>
        <button type="button" onClick={() => refetch()} className="underline text-sm">Retry</button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div className="flex items-center gap-3">
          <Link href="/shops" className="min-h-[44px] min-w-[44px] flex items-center justify-center rounded-xl border border-[#101713]/15 bg-white">
            <ArrowLeft className="h-4 w-4" />
          </Link>
          <div>
            <h1 className="text-2xl font-bold text-[#101713]">{shop.name}</h1>
            <p className="text-xs text-[#68776D]">
              {shop.category.name} · {shop.zone_name || `Zone ${shop.zone}`} · v{shop.version}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap gap-2">
          {shop.approval_status !== "approved" && (
            <button
              type="button"
              disabled={busy}
              onClick={() => setApproveConfirmOpen(true)}
              className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-[#16834A] px-4 text-sm font-semibold text-white disabled:opacity-60"
            >
              <CheckCircle2 className="h-4 w-4" />
              Approve
            </button>
          )}
          {shop.approval_status !== "rejected" && (
            <button
              type="button"
              disabled={busy}
              onClick={() => setRejectOpen(true)}
              className="inline-flex min-h-[44px] items-center gap-2 rounded-xl bg-[#C73535] px-4 text-sm font-semibold text-white disabled:opacity-60"
            >
              <XCircle className="h-4 w-4" />
              Reject
            </button>
          )}
          {shop.approval_status === "approved" && (
            <button
              type="button"
              disabled={busy}
              onClick={() => setToggleConfirmOpen(true)}
              className="inline-flex min-h-[44px] items-center gap-2 rounded-xl border border-[#101713]/20 bg-white px-4 text-sm font-semibold text-[#101713] disabled:opacity-60"
            >
              <Power className="h-4 w-4" />
              {shop.is_active ? "Deactivate" : "Activate"}
            </button>
          )}
        </div>
      </div>

      {actionError && (
        <div role="alert" className="rounded-xl border border-[#C73535]/30 bg-[#C73535]/10 p-3 text-sm text-[#C73535] flex justify-between">
          <span>{actionError}</span>
          <button type="button" onClick={() => refetch()} className="underline font-semibold">Reload</button>
        </div>
      )}

      <div className="flex gap-2 border-b border-[#101713]/10">
        <button
          type="button"
          onClick={() => setTab("details")}
          className={`min-h-[44px] px-4 text-sm font-semibold border-b-2 ${tab === "details" ? "border-[#06291E] text-[#06291E]" : "border-transparent text-[#68776D]"}`}
        >
          Details
        </button>
        <button
          type="button"
          onClick={() => setTab("products")}
          className={`min-h-[44px] px-4 text-sm font-semibold border-b-2 ${tab === "products" ? "border-[#06291E] text-[#06291E]" : "border-transparent text-[#68776D]"}`}
        >
          Products
        </button>
      </div>

      {tab === "details" ? (
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 rounded-2xl bg-white p-6 border border-[#101713]/10 space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold">Shop Information</h2>
              <button
                type="button"
                onClick={() => setEditing((v) => !v)}
                className="text-sm font-semibold text-[#06291E] underline"
              >
                {editing ? "Cancel Edit" : "Edit Details"}
              </button>
            </div>

            {editing ? (
              <EditShopForm
                shop={shop}
                categories={categories || []}
                onSaved={async () => {
                  setEditing(false);
                  await invalidateAll();
                }}
              />
            ) : (
              <dl className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
                <div><dt className="text-[#68776D]">Owner</dt><dd className="font-medium">{shop.owner.name}</dd></div>
                <div><dt className="text-[#68776D]">Email</dt><dd className="font-medium">{shop.owner.email}</dd></div>
                <div><dt className="text-[#68776D]">Mobile</dt><dd className="font-medium">{shop.owner.mobile}</dd></div>
                <div><dt className="text-[#68776D]">Approval Status</dt><dd className="font-medium capitalize">{shop.approval_status}</dd></div>
                <div><dt className="text-[#68776D]">Active</dt><dd className="font-medium">{shop.is_active ? "Yes" : "No"}</dd></div>
                <div><dt className="text-[#68776D]">Coordinates</dt><dd className="font-medium">{shop.latitude}, {shop.longitude}</dd></div>
                <div className="sm:col-span-2"><dt className="text-[#68776D]">Address</dt><dd className="font-medium">{shop.address}</dd></div>
                {shop.rejection_reason && (
                  <div className="sm:col-span-2 rounded-xl bg-[#C73535]/10 p-3 text-[#C73535]">
                    <strong>Rejection Reason:</strong> {shop.rejection_reason}
                  </div>
                )}
              </dl>
            )}
          </div>

          <div className="rounded-2xl bg-white p-6 border border-[#101713]/10">
            <h2 className="text-lg font-bold mb-3">Shop Photo</h2>
            {shop.photo_id ? (
              <img src={`/api/bff/media/${shop.photo_id}`} alt={shop.name} className="w-full h-56 object-cover rounded-xl" />
            ) : (
              <div className="w-full h-56 rounded-xl bg-[#F7F8EF] flex items-center justify-center text-sm text-[#68776D]">
                No photo uploaded
              </div>
            )}
          </div>
        </div>
      ) : (
        <div className="rounded-2xl bg-white border border-[#101713]/10 overflow-hidden">
          <div className="flex items-center justify-between px-4 py-3 border-b border-[#101713]/10">
            <h2 className="text-sm font-bold text-[#101713]">Shop Products</h2>
            <button
              type="button"
              onClick={() => {
                setEditingProduct(null);
                setProductModalOpen(true);
              }}
              className="inline-flex min-h-[38px] items-center gap-1.5 rounded-xl bg-[#06291E] px-3.5 text-xs font-semibold text-[#D4FF32]"
            >
              <Plus className="h-3.5 w-3.5" />
              Add Product
            </button>
          </div>
          {productsLoading ? (
            <div className="p-8 text-center text-sm text-[#68776D]">Loading products...</div>
          ) : (productsData?.data || []).length === 0 ? (
            <div className="p-8 text-center text-sm text-[#68776D]">No products listed for this shop.</div>
          ) : (
            <div className="divide-y divide-[#101713]/10">
              {productsData?.data.map((p) => (
                <div key={p.id} className="p-4 flex items-center justify-between gap-4">
                  <div className="flex items-center gap-3">
                    <div className="h-12 w-12 rounded-xl bg-[#F7F8EF] flex items-center justify-center overflow-hidden shrink-0">
                      {p.image_id ? (
                        <img src={`/api/bff/media/${p.image_id}`} alt={p.name} className="h-full w-full object-cover" />
                      ) : (
                        <Package className="h-5 w-5 text-[#68776D]" />
                      )}
                    </div>
                    <div>
                      <p className="font-semibold text-sm text-[#101713]">{p.name}</p>
                      <p className="text-xs text-[#68776D]">
                        {p.category_name} · {p.quantity} {p.unit}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-4">
                    <div className="text-right">
                      <p className="text-sm font-bold text-[#101713]">
                        {formatPaiseToINR(p.offer_price_minor ?? p.selling_price_minor)}
                      </p>
                      <p className={`text-xs ${p.available ? "text-[#16834A]" : "text-[#C73535]"}`}>
                        {p.available ? "Available" : "Unavailable"}
                      </p>
                    </div>
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        aria-label={`Edit ${p.name}`}
                        onClick={() => {
                          setEditingProduct(p);
                          setProductModalOpen(true);
                        }}
                        className="p-2 rounded-lg border border-[#101713]/15 hover:bg-[#F7F8EF]"
                      >
                        <Pencil className="h-3.5 w-3.5" />
                      </button>
                      <button
                        type="button"
                        aria-label={`Delete ${p.name}`}
                        onClick={() => setDeletingProduct(p)}
                        className="p-2 rounded-lg border border-[#C73535]/30 text-[#C73535] hover:bg-[#C73535]/10"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      <ConfirmDialog
        open={approveConfirmOpen}
        title={`Approve ${shop.name}?`}
        description="Approving this shop will immediately activate it so the owner can manage products."
        confirmLabel="Approve Shop"
        busy={busy}
        onConfirm={handleApprove}
        onCancel={() => setApproveConfirmOpen(false)}
      />

      <ConfirmDialog
        open={toggleConfirmOpen}
        title={`${shop.is_active ? "Deactivate" : "Activate"} ${shop.name}?`}
        description={
          shop.is_active
            ? "Deactivating will block the owner from mutating products until reactivated."
            : "Activating will allow the owner to manage products again."
        }
        confirmLabel={shop.is_active ? "Deactivate" : "Activate"}
        confirmVariant={shop.is_active ? "danger" : "primary"}
        busy={busy}
        onConfirm={handleToggleActive}
        onCancel={() => setToggleConfirmOpen(false)}
      />

      <ConfirmDialog
        open={Boolean(deletingProduct)}
        title={`Delete ${deletingProduct?.name || "product"}?`}
        description="This will soft-delete the product from the shop catalog."
        confirmLabel="Delete Product"
        confirmVariant="danger"
        busy={busy}
        onConfirm={handleDeleteProduct}
        onCancel={() => setDeletingProduct(null)}
      />

      {productModalOpen && (
        <ProductFormModal
          shopId={shop.id}
          product={editingProduct}
          categories={productCategories || []}
          onClose={() => setProductModalOpen(false)}
          onSaved={async () => {
            setProductModalOpen(false);
            toast(editingProduct ? "Product updated" : "Product added", "success");
            await queryClient.invalidateQueries({ queryKey: ["admin", "shop", id, "products"] });
            await queryClient.invalidateQueries({ queryKey: ["admin", "dashboard"] });
          }}
        />
      )}

      {rejectOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
          <form onSubmit={handleReject} className="w-full max-w-md rounded-2xl bg-white p-6 space-y-4">
            <h2 className="text-lg font-bold">Reject {shop.name}</h2>
            <textarea
              required
              rows={3}
              placeholder="Enter rejection reason..."
              value={rejectReason}
              onChange={(e) => setRejectReason(e.target.value)}
              className="w-full rounded-xl border border-[#101713]/20 p-3 text-sm"
            />
            <div className="flex justify-end gap-2">
              <button type="button" onClick={() => setRejectOpen(false)} className="min-h-[44px] rounded-xl border px-4 text-sm">
                Cancel
              </button>
              <button type="submit" disabled={busy} className="min-h-[44px] rounded-xl bg-[#C73535] px-4 text-sm font-semibold text-white">
                Confirm Reject
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}

function EditShopForm({
  shop,
  categories,
  onSaved,
}: {
  shop: Shop;
  categories: Category[];
  onSaved: () => void;
}) {
  const [form, setForm] = useState({
    name: shop.name,
    category_id: shop.category.id,
    address: shop.address,
    zone: String(shop.zone),
    latitude: String(shop.latitude),
    longitude: String(shop.longitude),
  });
  const [photoFile, setPhotoFile] = useState<File | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      let photoId = shop.photo_id;
      if (photoFile) {
        const fd = new FormData();
        fd.append("file", photoFile);
        const up = await bffFetch<{ data: { id: string } }>("/media", {
          method: "POST",
          body: fd,
        });
        photoId = up.data.id;
      }

      const parsed = patchShopSchema.safeParse({
        ...form,
        photo_id: photoId,
        version: shop.version,
      });
      if (!parsed.success) {
        setError(parsed.error.issues[0]?.message || "Invalid fields");
        setSaving(false);
        return;
      }

      await bffFetch(`/admin/shops/${shop.id}`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(parsed.data),
      });
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Failed to save");
    } finally {
      setSaving(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="space-y-3">
      {error && <div className="rounded-xl bg-[#C73535]/10 p-3 text-sm text-[#C73535]">{error}</div>}
      <input
        value={form.name}
        onChange={(e) => setForm({ ...form, name: e.target.value })}
        className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
      />
      <div className="grid grid-cols-2 gap-3">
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
          {[1, 2, 3, 4, 5, 6].map((z) => (
            <option key={z} value={String(z)}>Zone {z}</option>
          ))}
        </select>
      </div>
      <input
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
        <label className="block text-xs font-medium text-[#68776D] mb-1.5">Replace Shop Photo</label>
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
      <button
        type="submit"
        disabled={saving}
        className="min-h-[44px] rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32]"
      >
        {saving ? "Saving..." : "Save Changes"}
      </button>
    </form>
  );
}

function ProductFormModal({
  shopId,
  product,
  categories,
  onClose,
  onSaved,
}: {
  shopId: string;
  product: Product | null;
  categories: Category[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [name, setName] = useState(product?.name || "");
  const [categoryId, setCategoryId] = useState(product?.category_id || categories[0]?.id || "");
  const [sellingPrice, setSellingPrice] = useState(product ? String(product.selling_price_minor / 100) : "");
  const [offerPrice, setOfferPrice] = useState(product?.offer_price_minor != null ? String(product.offer_price_minor / 100) : "");
  const [unit, setUnit] = useState<Product["unit"]>(product?.unit || "kg");
  const [quantity, setQuantity] = useState(product?.quantity || "1");
  const [description, setDescription] = useState(product?.description || "");
  const [manualAvailable, setManualAvailable] = useState(product?.manual_available ?? true);
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSaving(true);
    try {
      let imageId = product?.image_id ?? null;
      if (imageFile) {
        const fd = new FormData();
        fd.append("file", imageFile);
        const up = await bffFetch<{ data: { id: string } }>("/media", { method: "POST", body: fd });
        imageId = up.data.id;
      }

      const payload = {
        name: name.trim(),
        category_id: categoryId || categories[0]?.id,
        image_id: imageId,
        selling_price_minor: Math.round(Number(sellingPrice) * 100),
        offer_price_minor: offerPrice.trim() ? Math.round(Number(offerPrice) * 100) : null,
        unit,
        quantity: String(quantity),
        description: description.trim(),
        manual_available: manualAvailable,
      };

      if (product) {
        await bffFetch(`/admin/shops/${shopId}/products/${product.id}`, {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        });
      } else {
        await bffFetch(`/admin/shops/${shopId}/products`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        });
      }
      onSaved();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Failed to save product");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4 overflow-y-auto">
      <form onSubmit={handleSubmit} className="w-full max-w-lg rounded-2xl bg-white p-6 space-y-3 shadow-xl">
        <h2 className="text-lg font-bold text-[#101713]">{product ? "Edit Product" : "Add Product"}</h2>
        {error && <div className="rounded-xl bg-[#C73535]/10 p-3 text-sm text-[#C73535]">{error}</div>}
        <input
          required
          placeholder="Product Name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
        />
        <div className="grid grid-cols-2 gap-3">
          <select
            value={categoryId || categories[0]?.id || ""}
            onChange={(e) => setCategoryId(e.target.value)}
            className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm bg-white"
          >
            {categories.map((c) => (
              <option key={c.id} value={c.id}>{c.name}</option>
            ))}
          </select>
          <select
            value={unit}
            onChange={(e) => setUnit(e.target.value as Product["unit"])}
            className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm bg-white"
          >
            <option value="kg">kg</option>
            <option value="gram">gram</option>
            <option value="litre">litre</option>
            <option value="ml">ml</option>
            <option value="piece">piece</option>
          </select>
        </div>
        <div className="grid grid-cols-3 gap-3">
          <input
            required
            type="number"
            step="0.01"
            placeholder="Price (INR)"
            value={sellingPrice}
            onChange={(e) => setSellingPrice(e.target.value)}
            className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
          />
          <input
            type="number"
            step="0.01"
            placeholder="Offer (INR)"
            value={offerPrice}
            onChange={(e) => setOfferPrice(e.target.value)}
            className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
          />
          <input
            required
            type="number"
            step="any"
            placeholder="Qty"
            value={quantity}
            onChange={(e) => setQuantity(e.target.value)}
            className="min-h-[44px] rounded-xl border border-[#101713]/20 px-3 text-sm"
          />
        </div>
        <textarea
          rows={2}
          placeholder="Description"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          className="w-full rounded-xl border border-[#101713]/20 p-3 text-sm"
        />
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={manualAvailable}
            onChange={(e) => setManualAvailable(e.target.checked)}
          />
          Available for sale
        </label>
        <div>
          <label className="block text-xs font-medium text-[#68776D] mb-1.5">Product Image (JPEG/PNG/WebP)</label>
          <div className="flex items-center gap-3">
            <label className="inline-flex min-h-[40px] cursor-pointer items-center gap-2 rounded-xl border border-[#101713]/20 bg-white px-4 text-xs font-semibold text-[#101713] hover:bg-[#F7F8EF]">
              Choose Image
              <input
                type="file"
                accept="image/jpeg,image/png,image/webp"
                onChange={(e) => setImageFile(e.target.files?.[0] || null)}
                className="sr-only"
              />
            </label>
            <span className="text-xs text-[#68776D] truncate max-w-[200px]">
              {imageFile ? imageFile.name : "No file chosen"}
            </span>
          </div>
        </div>
        <div className="flex justify-end gap-2 pt-2">
          <button type="button" onClick={onClose} className="min-h-[44px] rounded-xl border px-4 text-sm">
            Cancel
          </button>
          <button
            type="submit"
            disabled={saving}
            className="min-h-[44px] rounded-xl bg-[#06291E] px-4 text-sm font-semibold text-[#D4FF32] disabled:opacity-60"
          >
            {saving ? "Saving..." : "Save Product"}
          </button>
        </div>
      </form>
    </div>
  );
}
