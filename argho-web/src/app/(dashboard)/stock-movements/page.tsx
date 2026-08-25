"use client";

import { Suspense, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ArrowLeftRight, Plus, X } from "lucide-react";
import { Badge, type BadgeTone } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { EmptyState } from "@/components/ui/empty-state";
import { Spinner } from "@/components/ui/spinner";
import { ErrorState } from "@/components/shared/error-state";
import { PageHeader } from "@/components/shared/page-header";
import { Pagination } from "@/components/shared/pagination";
import { MovementFormModal } from "@/features/stock-movements/components/movement-form-modal";
import {
  useProductStockMovements,
  useStockMovements,
} from "@/features/stock-movements/hooks";
import type { StockMovementType } from "@/features/stock-movements/api";
import { useProducts } from "@/features/products/hooks";
import { useWarehouses } from "@/features/warehouses/hooks";
import { formatDateTime, formatNumber, shortId } from "@/lib/utils";

const PAGE_SIZE = 10;

const MOVEMENT_TONES: Record<StockMovementType, BadgeTone> = {
  IN: "green",
  OUT: "red",
  ADJUST: "amber",
  RETURN: "blue",
};

function MovementsView() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const productFilter = searchParams.get("product_id");

  const [page, setPage] = useState(1);
  const [formOpen, setFormOpen] = useState(false);

  const { data: products } = useProducts(1, 100);
  const { data: warehouses } = useWarehouses();

  const allMovements = useStockMovements(page, PAGE_SIZE);
  const productMovements = useProductStockMovements(
    productFilter,
    page,
    PAGE_SIZE
  );
  const movements = productFilter ? productMovements : allMovements;

  const productName = (id: string) => {
    const p = products?.data.find((p) => p.id === id);
    return p ? `${p.sku} — ${p.name}` : shortId(id);
  };
  const warehouseName = (id: string) =>
    warehouses?.data.find((w) => w.id === id)?.name ?? "—";

  return (
    <>
      <PageHeader
        title="Stock Movements"
        description="Complete audit trail of every inventory change."
        actions={
          <Button onClick={() => setFormOpen(true)}>
            <Plus className="size-4" />
            Record movement
          </Button>
        }
      />

      {productFilter && (
        <div className="flex items-center gap-2">
          <span className="inline-flex items-center gap-2 rounded-full bg-indigo-50 py-1 pr-1 pl-3 text-sm text-indigo-700">
            Filtered by: {productName(productFilter)}
            <button
              type="button"
              onClick={() => router.replace("/stock-movements")}
              className="rounded-full p-1 hover:bg-indigo-100"
              aria-label="Clear product filter"
            >
              <X className="size-3.5" />
            </button>
          </span>
        </div>
      )}

      <Card>
        {movements.isLoading ? (
          <div className="space-y-3 p-5">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="h-10 animate-pulse rounded bg-slate-200" />
            ))}
          </div>
        ) : movements.isError ? (
          <ErrorState
            error={movements.error}
            onRetry={() => movements.refetch()}
          />
        ) : (movements.data?.data.length ?? 0) === 0 ? (
          <EmptyState
            icon={ArrowLeftRight}
            title="No stock movements"
            description={
              productFilter
                ? "This product has no movement history yet."
                : "Record your first stock movement to build the audit trail."
            }
            action={
              <Button onClick={() => setFormOpen(true)}>
                <Plus className="size-4" />
                Record movement
              </Button>
            }
          />
        ) : (
          <>
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-slate-100 text-left text-xs tracking-wide text-slate-500 uppercase">
                    <th className="px-5 py-3 font-medium">Date</th>
                    <th className="px-5 py-3 font-medium">Type</th>
                    <th className="px-5 py-3 font-medium">Product</th>
                    <th className="px-5 py-3 font-medium">Warehouse</th>
                    <th className="px-5 py-3 text-right font-medium">Quantity</th>
                    <th className="px-5 py-3 font-medium">Reference</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {movements.data!.data.map((m) => (
                    <tr key={m.id} className="hover:bg-slate-50/60">
                      <td className="px-5 py-3.5 whitespace-nowrap text-slate-500">
                        {formatDateTime(m.created_at)}
                      </td>
                      <td className="px-5 py-3.5">
                        <Badge
                          tone={MOVEMENT_TONES[m.type]}
                          className="w-16 justify-center"
                        >
                          {m.type}
                        </Badge>
                      </td>
                      <td className="px-5 py-3.5 font-medium text-slate-900">
                        {productName(m.product_id)}
                      </td>
                      <td className="px-5 py-3.5 text-slate-600">
                        {warehouseName(m.warehouse_id)}
                      </td>
                      <td className="px-5 py-3.5 text-right font-semibold text-slate-900">
                        {m.type === "OUT" ? "−" : m.type === "ADJUST" ? "=" : "+"}
                        {formatNumber(m.quantity)}
                      </td>
                      <td className="max-w-40 truncate px-5 py-3.5 text-slate-500">
                        {m.reference || "—"}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination
              pagination={movements.data?.pagination}
              onPageChange={setPage}
              disabled={movements.isFetching}
            />
          </>
        )}
      </Card>

      <MovementFormModal
        open={formOpen}
        onClose={() => setFormOpen(false)}
        productId={productFilter}
      />
    </>
  );
}

export default function StockMovementsPage() {
  return (
    <Suspense
      fallback={
        <div className="flex justify-center py-24">
          <Spinner className="size-8 text-indigo-500" />
        </div>
      }
    >
      <MovementsView />
    </Suspense>
  );
}
