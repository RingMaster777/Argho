import { api } from "@/lib/api-client";

export interface Warehouse {
  id: string;
  name: string;
  location: string;
  address: string;
  city: string;
  country: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateWarehouseInput {
  name: string;
  location: string;
  address: string;
  city: string;
  country: string;
}

export interface UpdateWarehouseInput {
  name?: string;
  location?: string;
  address?: string;
  city?: string;
  country?: string;
  is_active?: boolean;
}

interface WarehouseListResponse {
  data: Warehouse[];
}

export function listWarehouses(signal?: AbortSignal) {
  return api.get<WarehouseListResponse>("/warehouses", signal);
}

export function getWarehouse(id: string, signal?: AbortSignal) {
  return api.get<Warehouse>(`/warehouses/${id}`, signal);
}

export function createWarehouse(input: CreateWarehouseInput) {
  return api.post<Warehouse>("/warehouses", input);
}

export function updateWarehouse(id: string, input: UpdateWarehouseInput) {
  return api.put<Warehouse>(`/warehouses/${id}`, input);
}

export function deleteWarehouse(id: string) {
  return api.del<void>(`/warehouses/${id}`);
}
