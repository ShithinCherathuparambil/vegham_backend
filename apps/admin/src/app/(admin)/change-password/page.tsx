"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { changePasswordSchema } from "@/shared/validation/schemas";
import { ApiError, bffFetch } from "@/shared/lib/bffClient";

export default function ChangePasswordPage() {
  const router = useRouter();
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const parsed = changePasswordSchema.safeParse({
      current_password: currentPassword,
      new_password: newPassword,
    });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Invalid input");
      return;
    }

    setSubmitting(true);
    try {
      await bffFetch("/auth/change-password", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(parsed.data),
      });
      await bffFetch("/auth/logout", { method: "POST" }).catch(() => null);
      router.push("/login");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Failed to change password");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="min-h-screen flex items-center justify-center bg-[#F7F8EF] p-6">
      <div className="w-full max-w-md rounded-2xl bg-white p-8 shadow-sm border border-[#101713]/10">
        <h1 className="text-2xl font-bold text-[#101713]">Change Temporary Password</h1>
        <p className="mt-1 text-sm text-[#68776D]">
          You must set a new password (at least 12 characters) before continuing.
        </p>

        {error && (
          <div role="alert" className="mt-4 rounded-xl border border-[#C73535]/30 bg-[#C73535]/10 px-4 py-3 text-sm text-[#C73535]">
            {error}
          </div>
        )}

        <form onSubmit={onSubmit} className="mt-6 space-y-4">
          <div>
            <label htmlFor="cur" className="block text-sm font-medium text-[#101713]">
              Current Password
            </label>
            <input
              id="cur"
              type="password"
              required
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
              className="mt-1.5 w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3.5 py-2 text-sm"
            />
          </div>
          <div>
            <label htmlFor="new" className="block text-sm font-medium text-[#101713]">
              New Password
            </label>
            <input
              id="new"
              type="password"
              required
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              className="mt-1.5 w-full min-h-[44px] rounded-xl border border-[#101713]/20 px-3.5 py-2 text-sm"
            />
          </div>
          <button
            type="submit"
            disabled={submitting}
            className="w-full min-h-[44px] rounded-xl bg-[#06291E] px-4 py-2.5 text-sm font-semibold text-[#D4FF32] disabled:opacity-60"
          >
            {submitting ? "Updating..." : "Update Password"}
          </button>
        </form>
      </div>
    </main>
  );
}
