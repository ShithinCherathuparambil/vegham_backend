import { describe, expect, it } from "vitest";
import { formatPaiseToINR, loginSchema } from "./schemas";

describe("formatPaiseToINR", () => {
  it("formats integer paise without floating point drift", () => {
    expect(formatPaiseToINR(18000)).toBe("₹180.00");
    expect(formatPaiseToINR(5250)).toBe("₹52.50");
    expect(formatPaiseToINR(0)).toBe("₹0.00");
  });
});

describe("loginSchema", () => {
  it("validates email and password", () => {
    expect(loginSchema.safeParse({ email: "admin@example.test", password: "secret" }).success).toBe(true);
    expect(loginSchema.safeParse({ email: "bad-email", password: "secret" }).success).toBe(false);
  });
});
