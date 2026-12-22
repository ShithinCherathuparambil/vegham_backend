import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().trim().email("Enter a valid email address"),
  password: z.string().min(1, "Password is required"),
});

export const changePasswordSchema = z.object({
  current_password: z.string().min(1, "Current password is required"),
  new_password: z
    .string()
    .min(8, "New password must be at least 8 characters")
    .max(128, "New password must not exceed 128 bytes"),
});

export const createShopSchema = z.object({
  owner_name: z.string().trim().min(1, "Owner name is required"),
  shop_name: z.string().trim().min(1, "Shop name is required"),
  mobile: z
    .string()
    .trim()
    .regex(/^[6-9]\d{9}$/, "Enter a valid 10-digit Indian mobile number"),
  email: z.string().trim().email("Valid email is required"),
  password: z.string().min(8, "Temporary password must be at least 8 characters"),
  category_id: z.string().uuid("Select a valid category"),
  address: z.string().trim().min(1, "Address is required"),
  zone: z.coerce.number().int().min(1).max(6),
  latitude: z.coerce.number().min(-90).max(90),
  longitude: z.coerce.number().min(-180).max(180),
  photo_id: z.string().uuid().nullable().optional(),
});

export const patchShopSchema = z.object({
  name: z.string().trim().min(1, "Shop name is required"),
  category_id: z.string().uuid("Select a valid category"),
  address: z.string().trim().min(1, "Address is required"),
  zone: z.coerce.number().int().min(1).max(6),
  latitude: z.coerce.number().min(-90).max(90),
  longitude: z.coerce.number().min(-180).max(180),
  photo_id: z.string().uuid().nullable().optional(),
  version: z.number().int().min(1),
});

/**
 * Formats integer paise as INR without floating-point arithmetic.
 */
export function formatPaiseToINR(paise: number): string {
  const negative = paise < 0;
  const abs = Math.abs(Math.trunc(paise));
  const rupees = Math.floor(abs / 100);
  const rem = abs % 100;
  const formattedRupees = rupees.toLocaleString("en-IN");
  return `${negative ? "-" : ""}₹${formattedRupees}.${String(rem).padStart(2, "0")}`;
}
