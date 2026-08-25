import { api } from "@/lib/api-client";
import type { Paginated } from "@/types/api";

export interface Product {
  id: string;
  sku: string;
  name: string;
  description: string;
  category: string;
  price: number;
  cost_price: number;
  quantity: number;
  min_quantity: number;
  max_quantity: number;
  warehouse_id: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateProductInput {
  sku: string;
  name: string;
  description: string;
  category: string;
  price: number;
  cost_price: number;
  min_quantity: number;
  max_quantity: number;
  warehouse_id: string;
}

/** Partial update — only the fields you send are applied. */
export interface UpdateProductInput {
  name?: string;
  description?: string;
  category?: string;
  price?: number;
  cost_price?: number;
  min_quantity?: number;
  max_quantity?: number;
  is_active?: boolean;
}

export function listProducts(page: number, pageSize: number, signal?: AbortSignal) {
  return api.get<Paginated<Product>>(
    `/products?page=${page}&page_size=${pageSize}`,
    signal
  );
}

export function getProduct(id: string, signal?: AbortSignal) {
  return api.get<Product>(`/products/${id}`, signal);
}

export function createProduct(input: CreateProductInput) {
  return api.post<Product>("/products", input);
}

export function updateProduct(id: string, input: UpdateProductInput) {
  return api.put<Product>(`/products/${id}`, input);
}

export function deleteProduct(id: string) {
  return api.del<void>(`/products/${id}`);
}
