import { api } from "@/lib/api-client";
import type { Paginated } from "@/types/api";

export const MOVEMENT_TYPES = ["IN", "OUT", "ADJUST", "RETURN"] as const;
export type StockMovementType = (typeof MOVEMENT_TYPES)[number];

export interface StockMovement {
  id: string;
  product_id: string;
  warehouse_id: string;
  type: StockMovementType;
  quantity: number;
  reference: string;
  notes: string;
  created_by: string;
  created_at: string;
}

export interface CreateStockMovementInput {
  product_id: string;
  warehouse_id: string;
  type: StockMovementType;
  quantity: number;
  reference?: string;
  notes?: string;
}

export function listStockMovements(
  page: number,
  pageSize: number,
  signal?: AbortSignal
) {
  return api.get<Paginated<StockMovement>>(
    `/stock-movements?page=${page}&page_size=${pageSize}`,
    signal
  );
}

export function listProductStockMovements(
  productId: string,
  page: number,
  pageSize: number,
  signal?: AbortSignal
) {
  return api.get<Paginated<StockMovement>>(
    `/stock-movements/product/${productId}?page=${page}&page_size=${pageSize}`,
    signal
  );
}

export function createStockMovement(input: CreateStockMovementInput) {
  return api.post<StockMovement>("/stock-movements", input);
}
