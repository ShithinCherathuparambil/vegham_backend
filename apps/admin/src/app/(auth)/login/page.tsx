"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Eye, EyeOff, ShieldCheck } from "lucide-react";
import { loginSchema } from "@/shared/validation/schemas";
import { ApiError, bffFetch } from "@/shared/lib/bffClient";
import type { UserSummary } from "@/shared/types/api";

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const parsed = loginSchema.safeParse({ email, password });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Invalid credentials");
      return;
    }

    setSubmitting(true);
    try {
      const res = await bffFetch<{ data: { user: UserSummary } }>("/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(parsed.data),
      });
      if (res.data.user.must_change_password) {
        router.push("/change-password");
      } else {
        router.push("/dashboard");
      }
      router.refresh();
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError("Unable to sign in. Please try again.");
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="min-h-screen grid grid-cols-1 lg:grid-cols-2 bg-[#F7F8EF]">
      <section className="hidden lg:flex flex-col justify-between bg-[#06291E] text-[#F7F8EF] p-12">
        <div>
          <span className="inline-flex items-center gap-2 rounded-full bg-[#D4FF32] px-3.5 py-1.5 text-xs font-bold uppercase tracking-wider text-[#101713]">
            <ShieldCheck className="h-4 w-4" />
            Vegham Operations
          </span>
          <h1 className="mt-8 text-4xl font-bold tracking-tight leading-tight">
            Vegham Admin Console
          </h1>
          <p className="mt-4 text-base text-[#F7F8EF]/80 max-w-md">
            Manage shop registrations, verify zone coverage, approve merchants, and monitor catalog availability in real time.
          </p>
        </div>
        <p className="text-xs text-[#F7F8EF]/60">
          Authorized administrators only. All sessions are audited.
        </p>
      </section>

      <section className="flex items-center justify-center p-6 sm:p-10">
        <div className="w-full max-w-md rounded-2xl bg-white p-8 shadow-sm border border-[#101713]/10">
          <div className="lg:hidden mb-6">
            <span className="inline-block rounded-full bg-[#D4FF32] px-3 py-1 text-xs font-bold uppercase tracking-wider text-[#101713]">
              Vegham Admin
            </span>
          </div>
          <h2 className="text-2xl font-bold text-[#101713]">Sign in</h2>
          <p className="mt-1 text-sm text-[#68776D]">Enter your administrator credentials to continue.</p>

          {error && (
            <div role="alert" className="mt-4 rounded-xl border border-[#C73535]/30 bg-[#C73535]/10 px-4 py-3 text-sm text-[#C73535]">
              {error}
            </div>
          )}

          <form onSubmit={onSubmit} className="mt-6 space-y-4" noValidate>
            <div>
              <label htmlFor="email" className="block text-sm font-medium text-[#101713]">
                Email address
              </label>
              <input
                id="email"
                type="email"
                autoComplete="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="mt-1.5 w-full min-h-[44px] rounded-xl border border-[#101713]/20 bg-white px-3.5 py-2 text-sm text-[#101713] focus:border-[#06291E] focus:outline-none focus:ring-2 focus:ring-[#D4FF32]"
                placeholder="admin@example.test"
              />
            </div>

            <div>
              <label htmlFor="password" className="block text-sm font-medium text-[#101713]">
                Password
              </label>
              <div className="relative mt-1.5">
                <input
                  id="password"
                  type={showPassword ? "text" : "password"}
                  autoComplete="current-password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  className="w-full min-h-[44px] rounded-xl border border-[#101713]/20 bg-white px-3.5 py-2 pr-11 text-sm text-[#101713] focus:border-[#06291E] focus:outline-none focus:ring-2 focus:ring-[#D4FF32]"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((v) => !v)}
                  aria-label={showPassword ? "Hide password" : "Show password"}
                  className="absolute right-2 top-1/2 -translate-y-1/2 p-2 text-[#68776D] hover:text-[#101713]"
                >
                  {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                </button>
              </div>
            </div>

            <button
              type="submit"
              disabled={submitting}
              className="w-full min-h-[44px] rounded-xl bg-[#06291E] px-4 py-2.5 text-sm font-semibold text-[#D4FF32] hover:bg-[#06291E]/90 disabled:opacity-60 transition-colors"
            >
              {submitting ? "Signing in..." : "Sign in to Console"}
            </button>
          </form>
        </div>
      </section>
    </main>
  );
}
