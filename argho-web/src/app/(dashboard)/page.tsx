"use client";

import Link from "next/link";
import {
  AlertTriangle,
  ArrowLeftRight,
  DollarSign,
  Package,
  Warehouse as WarehouseIcon,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { Badge, type BadgeTone } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { EmptyState } from "@/components/ui/empty-state";
import { ErrorState } from "@/components/shared/error-state";
import { PageHeader } from "@/components/shared/page-header";
import { useProducts } from "@/features/products/hooks";
import { useWarehouses } from "@/features/warehouses/hooks";
import { useStockMovements } from "@/features/stock-movements/hooks";
import type { StockMovementType } from "@/features/stock-movements/api";
import { useAuth } from "@/features/auth/auth-provider";
import {
  cn,
  formatCurrency,
  formatDateTime,
  formatNumber,
} from "@/lib/utils";

const MOVEMENT_TONES: Record<StockMovementType, BadgeTone> = {
  IN: "green",
  OUT: "red",
  ADJUST: "amber",
  RETURN: "blue",
};

function StatCard({
  icon: Icon,
  label,
  value,
  tone,
  loading,
}: {
  icon: LucideIcon;
  label: string;
  value: string;
  tone: BadgeTone;
  loading: boolean;
}) {
  const iconTones: Record<BadgeTone, string> = {
    gray: "bg-slate-100 text-slate-600",
    green: "bg-emerald-50 text-emerald-600",
    red: "bg-rose-50 text-rose-600",
    amber: "bg-amber-50 text-amber-600",
    blue: "bg-sky-50 text-sky-600",
    indigo: "bg-indigo-50 text-indigo-600",
  };

  return (
    <Card className="p-5">
      <div className="flex items-center gap-4">
        <div
          className={cn(
            "flex size-11 shrink-0 items-center justify-center rounded-lg",
            iconTones[tone]
          )}
        >
          <Icon className="size-5" />
        </div>
        <div className="min-w-0">
          <p className="truncate text-sm text-slate-500">{label}</p>
          {loading ? (
            <div className="mt-1 h-7 w-20 animate-pulse rounded bg-slate-200" />
          ) : (
            <p className="text-2xl font-semibold tracking-tight text-slate-900">
              {value}
            </p>
          )}
        </div>
      </div>
    </Card>
  );
}

function SkeletonRows({ rows = 4, className }: { rows?: number; className?: string }) {
  return (
    <div className={cn("space-y-3 p-5", className)}>
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-4 animate-pulse rounded bg-slate-200" />
      ))}
    </div>
  );
}

export default function DashboardPage() {
  const { user } = useAuth();
  // The API has no aggregate endpoint, so stats are computed client-side
  // from the first 100 records of each collection.
  const products = useProducts(1, 100);
  const warehouses = useWarehouses();
  const movements = useStockMovements(1, 5);

  const items = products.data?.data ?? [];
  const totalProducts = products.data?.pagination.total ?? 0;
  const totalWarehouses = warehouses.data?.data.length ?? 0;
  const lowStock = items.filter(
    (p) => p.min_quantity > 0 && p.quantity <= p.min_quantity
  );
  const inventoryValue = items.reduce(
    (sum, p) => sum + p.quantity * p.cost_price,
    0
  );
  const warehouseName = (id: string) =>
    warehouses.data?.data.find((w) => w.id === id)?.name;
  const productName = (id: string) => {
    const p = items.find((p) => p.id === id);
    return p ? `${p.sku} — ${p.name}` : null;
  };

  const statsLoading = products.isLoading || warehouses.isLoading;

  return (
    <>
      <PageHeader
        title={`Welcome back, ${user?.first_name ?? "there"}`}
        description="Overview of your inventory across all warehouses."
      />

      {/* Stats */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <StatCard
          icon={Package}
          label="Total Products"
          value={formatNumber(totalProducts)}
          tone="indigo"
          loading={statsLoading}
        />
        <StatCard
          icon={WarehouseIcon}
          label="Warehouses"
          value={formatNumber(totalWarehouses)}
          tone="blue"
          loading={statsLoading}
        />
        <StatCard
          icon={AlertTriangle}
          label="Low Stock Items"
          value={formatNumber(lowStock.length)}
          tone="amber"
          loading={statsLoading}
        />
        <StatCard
          icon={DollarSign}
          label="Inventory Value (cost)"
          value={formatCurrency(inventoryValue)}
          tone="green"
          loading={statsLoading}
        />
      </div>

      {/* Low stock */}
      <Card>
        <CardHeader>
          <CardTitle>Low stock</CardTitle>
          <Link
            href="/products"
            className="text-xs font-medium text-indigo-600 hover:text-indigo-700"
          >
            View all products →
          </Link>
        </CardHeader>
        {products.isLoading ? (
          <SkeletonRows />
        ) : products.isError ? (
          <ErrorState
            error={products.error}
            onRetry={() => products.refetch()}
          />
        ) : lowStock.length === 0 ? (
          <EmptyState
            icon={Package}
            title="No low stock items"
            description="Products appear here when their quantity falls to or below the minimum threshold."
          />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-slate-100 text-left text-xs tracking-wide text-slate-500 uppercase">
                  <th className="px-5 py-3 font-medium">Product</th>
                  <th className="px-5 py-3 font-medium">Warehouse</th>
                  <th className="px-5 py-3 text-right font-medium">Quantity</th>
                  <th className="px-5 py-3 text-right font-medium">Minimum</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {lowStock.slice(0, 6).map((p) => (
                  <tr key={p.id} className="hover:bg-slate-50/60">
                    <td className="px-5 py-3">
                      <p className="font-medium text-slate-900">{p.name}</p>
                      <p className="text-xs text-slate-500">{p.sku}</p>
                    </td>
                    <td className="px-5 py-3 text-slate-600">
                      {warehouseName(p.warehouse_id) ?? "—"}
                    </td>
                    <td className="px-5 py-3 text-right">
                      <Badge tone={p.quantity === 0 ? "red" : "amber"}>
                        {formatNumber(p.quantity)}
                      </Badge>
                    </td>
                    <td className="px-5 py-3 text-right text-slate-600">
                      {formatNumber(p.min_quantity)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {/* Recent movements */}
      <Card>
        <CardHeader>
          <CardTitle>Recent stock movements</CardTitle>
          <Link
            href="/stock-movements"
            className="text-xs font-medium text-indigo-600 hover:text-indigo-700"
          >
            View all movements →
          </Link>
        </CardHeader>
        {movements.isLoading ? (
          <SkeletonRows />
        ) : movements.isError ? (
          <ErrorState
            error={movements.error}
            onRetry={() => movements.refetch()}
          />
        ) : (movements.data?.data.length ?? 0) === 0 ? (
          <EmptyState
            icon={ArrowLeftRight}
            title="No stock movements yet"
            description="Record incoming, outgoing, or adjustment movements to see them here."
          />
        ) : (
          <ul className="divide-y divide-slate-100">
            {movements.data!.data.map((m) => (
              <li
                key={m.id}
                className="flex items-center gap-4 px-5 py-3 hover:bg-slate-50/60"
              >
                <Badge tone={MOVEMENT_TONES[m.type]} className="w-16 justify-center">
                  {m.type}
                </Badge>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium text-slate-900">
                    {productName(m.product_id) ?? m.product_id}
                  </p>
                  <p className="text-xs text-slate-500">
                    {formatDateTime(m.created_at)}
                    {m.reference && ` · Ref: ${m.reference}`}
                  </p>
                </div>
                <p className="text-sm font-semibold text-slate-900">
                  {formatNumber(m.quantity)} units
                </p>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </>
  );
}
