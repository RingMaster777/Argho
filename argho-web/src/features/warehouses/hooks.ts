"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createWarehouse,
  deleteWarehouse,
  listWarehouses,
  updateWarehouse,
  type CreateWarehouseInput,
  type UpdateWarehouseInput,
} from "./api";

export const warehouseKeys = {
  all: ["warehouses"] as const,
};

export function useWarehouses() {
  return useQuery({
    queryKey: warehouseKeys.all,
    queryFn: ({ signal }) => listWarehouses(signal),
  });
}

export function useCreateWarehouse() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateWarehouseInput) => createWarehouse(input),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: warehouseKeys.all }),
  });
}

export function useUpdateWarehouse() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: UpdateWarehouseInput }) =>
      updateWarehouse(id, input),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: warehouseKeys.all }),
  });
}

export function useDeleteWarehouse() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => deleteWarehouse(id),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: warehouseKeys.all }),
  });
}
