export type UserRole = "admin" | "owner";

export interface UserSummary {
  id: string;
  role: UserRole;
  must_change_password: boolean;
  name?: string;
  email?: string;
}

export interface Category {
  id: string;
  kind: "shop" | "product";
  name: string;
  parent_id?: string | null;
  parent_name?: string | null;
  allow_all_subcategories?: boolean;
}

export interface DashboardMetrics {
  total_shops: number;
  active_shops: number;
  pending_shops: number;
  rejected_shops: number;
  total_products: number;
}

export type ApprovalStatus = "pending" | "approved" | "rejected";

export interface Shop {
  id: string;
  owner: {
    id: string;
    name: string;
    email: string;
    mobile: string;
  };
  name: string;
  category: {
    id: string;
    name: string;
  };
  address: string;
  zone: number;
  zone_name?: string;
  photo_id: string | null;
  latitude: number;
  longitude: number;
  approval_status: ApprovalStatus;
  is_active: boolean;
  rejection_reason: string | null;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface Product {
  id: string;
  shop_id: string;
  category_id: string;
  category_name: string;
  name: string;
  image_id: string | null;
  selling_price_minor: number;
  offer_price_minor: number | null;
  unit: "kg" | "gram" | "litre" | "ml" | "piece";
  quantity: string;
  description: string;
  manual_available: boolean;
  available: boolean;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface PaginationMeta {
  page: number;
  page_size: number;
  total: number;
}

export interface PaginatedResponse<T> {
  data: T[];
  meta: PaginationMeta;
}
