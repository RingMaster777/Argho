"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { productKeys } from "@/features/products/hooks";
import {
  createStockMovement,
  listProductStockMovements,
  listStockMovements,
  type CreateStockMovementInput,
} from "./api";

export const movementKeys = {
  all: ["stock-movements"] as const,
  list: (page: number, pageSize: number) =>
    [...movementKeys.all, "list", { page, pageSize }] as const,
  byProduct: (productId: string, page: number, pageSize: number) =>
    [...movementKeys.all, "product", productId, { page, pageSize }] as const,
};

export function useStockMovements(page = 1, pageSize = 10) {
  return useQuery({
    queryKey: movementKeys.list(page, pageSize),
    queryFn: ({ signal }) => listStockMovements(page, pageSize, signal),
    placeholderData: keepPreviousData,
  });
}

export function useProductStockMovements(
  productId: string | null,
  page = 1,
  pageSize = 10
) {
  return useQuery({
    queryKey: movementKeys.byProduct(productId ?? "", page, pageSize),
    queryFn: ({ signal }) =>
      listProductStockMovements(productId!, page, pageSize, signal),
    enabled: Boolean(productId),
    placeholderData: keepPreviousData,
  });
}

export function useCreateStockMovement() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: CreateStockMovementInput) => createStockMovement(input),
    onSuccess: () => {
      // Movements change product quantities server-side, so refresh both.
      queryClient.invalidateQueries({ queryKey: movementKeys.all });
      queryClient.invalidateQueries({ queryKey: productKeys.all });
    },
  });
}
