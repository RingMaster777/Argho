"use client";

import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import {
  ArrowLeftRight,
  Package,
  Pencil,
  Plus,
  Search,
  Trash2,
} from "lucide-react";
import { Badge, type BadgeTone } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { EmptyState } from "@/components/ui/empty-state";
import { Input, Select } from "@/components/ui/form-controls";
import { useToast } from "@/components/ui/toaster";
import { ErrorState } from "@/components/shared/error-state";
import { PageHeader } from "@/components/shared/page-header";
import { Pagination } from "@/components/shared/pagination";
import { ProductFormModal } from "@/features/products/components/product-form-modal";
import {
  useDeleteProduct,
  useProducts,
} from "@/features/products/hooks";
import type { Product } from "@/features/products/api";
import { useWarehouses } from "@/features/warehouses/hooks";
import { ApiError } from "@/lib/api-client";
import { cn, formatCurrency, formatNumber } from "@/lib/utils";

const PAGE_SIZE = 10;

function stockBadge(product: Product): { tone: BadgeTone; label: string } {
  if (product.quantity === 0) return { tone: "red", label: "Out of stock" };
  if (product.min_quantity > 0 && product.quantity <= product.min_quantity)
    return { tone: "amber", label: "Low stock" };
  return { tone: "green", label: "In stock" };
}

export default function ProductsPage() {
  const router = useRouter();
  const toast = useToast();

  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [warehouseFilter, setWarehouseFilter] = useState("");

  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Product | null>(null);
  const [deleting, setDeleting] = useState<Product | null>(null);

  const products = useProducts(page, PAGE_SIZE);
  const { data: warehouses } = useWarehouses();
  const deleteMutation = useDeleteProduct();

  const warehouseName = (id: string) =>
    warehouses?.data.find((w) => w.id === id)?.name ?? "—";

  // Client-side search + warehouse filter over the current page.
  const rows = useMemo(() => {
    let list = products.data?.data ?? [];
    const q = search.trim().toLowerCase();
    if (q) {
      list = list.filter(
        (p) =>
          p.name.toLowerCase().includes(q) ||
          p.sku.toLowerCase().includes(q) ||
          p.category.toLowerCase().includes(q)
      );
    }
    if (warehouseFilter) {
      list = list.filter((p) => p.warehouse_id === warehouseFilter);
    }
    return list;
  }, [products.data, search, warehouseFilter]);

  async function handleDelete() {
    if (!deleting) return;
    try {
      await deleteMutation.mutateAsync(deleting.id);
      toast.success("Product deleted", deleting.name);
      setDeleting(null);
    } catch (err) {
      toast.error(
        "Delete failed",
        err instanceof ApiError ? err.message : "Please try again."
      );
    }
  }

  return (
    <>
      <PageHeader
        title="Products"
        description="Manage your product catalog across all warehouses."
        actions={
          <Button
            onClick={() => {
              setEditing(null);
              setFormOpen(true);
            }}
          >
            <Plus className="size-4" />
            Add product
          </Button>
        }
      />

      {/* Filters */}
      <div className="flex flex-col gap-3 sm:flex-row">
        <div className="relative flex-1">
          <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-slate-400" />
          <Input
            className="pl-9"
            placeholder="Search by name, SKU, or category…"
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
          />
        </div>
        <div className="sm:w-64">
          <Select
            value={warehouseFilter}
            onChange={(e) => {
              setWarehouseFilter(e.target.value);
              setPage(1);
            }}
          >
            <option value="">All warehouses</option>
            {warehouses?.data.map((w) => (
              <option key={w.id} value={w.id}>
                {w.name}
              </option>
            ))}
          </Select>
        </div>
      </div>

      {/* Table */}
      <Card>
        {products.isLoading ? (
          <div className="space-y-3 p-5">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="h-10 animate-pulse rounded bg-slate-200" />
            ))}
          </div>
        ) : products.isError ? (
          <ErrorState error={products.error} onRetry={() => products.refetch()} />
        ) : rows.length === 0 ? (
          <EmptyState
            icon={Package}
            title={search || warehouseFilter ? "No matching products" : "No products yet"}
            description={
              search || warehouseFilter
                ? "Try adjusting your search or filters."
                : "Create your first product to start tracking inventory."
            }
            action={
              !search && !warehouseFilter ? (
                <Button
                  onClick={() => {
                    setEditing(null);
                    setFormOpen(true);
                  }}
                >
                  <Plus className="size-4" />
                  Add product
                </Button>
              ) : undefined
            }
          />
        ) : (
          <>
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-slate-100 text-left text-xs tracking-wide text-slate-500 uppercase">
                    <th className="px-5 py-3 font-medium">Product</th>
                    <th className="px-5 py-3 font-medium">Category</th>
                    <th className="px-5 py-3 font-medium">Warehouse</th>
                    <th className="px-5 py-3 text-right font-medium">Price</th>
                    <th className="px-5 py-3 text-right font-medium">Stock</th>
                    <th className="px-5 py-3 text-right font-medium">Actions</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {rows.map((p) => {
                    const stock = stockBadge(p);
                    return (
                      <tr key={p.id} className="hover:bg-slate-50/60">
                        <td className="px-5 py-3.5">
                          <div className="flex items-center gap-3">
                            {!p.is_active && (
                              <span className="size-1.5 shrink-0 rounded-full bg-slate-300" title="Inactive" />
                            )}
                            <div>
                              <p className="font-medium text-slate-900">{p.name}</p>
                              <p className="text-xs text-slate-500">{p.sku}</p>
                            </div>
                          </div>
                        </td>
                        <td className="px-5 py-3.5">
                          <Badge tone="gray">{p.category}</Badge>
                        </td>
                        <td className="px-5 py-3.5 text-slate-600">
                          {warehouseName(p.warehouse_id)}
                        </td>
                        <td className="px-5 py-3.5 text-right font-medium text-slate-900">
                          {formatCurrency(p.price)}
                        </td>
                        <td className="px-5 py-3.5 text-right">
                          <span className="mr-2 font-semibold text-slate-900">
                            {formatNumber(p.quantity)}
                          </span>
                          <Badge tone={stock.tone}>{stock.label}</Badge>
                        </td>
                        <td className="px-5 py-3.5">
                          <div className="flex justify-end gap-1">
                            <Button
                              variant="ghost"
                              size="icon"
                              title="Movement history"
                              onClick={() =>
                                router.push(`/stock-movements?product_id=${p.id}`)
                              }
                            >
                              <ArrowLeftRight className="size-4" />
                            </Button>
                            <Button
                              variant="ghost"
                              size="icon"
                              title="Edit"
                              onClick={() => {
                                setEditing(p);
                                setFormOpen(true);
                              }}
                            >
                              <Pencil className="size-4" />
                            </Button>
                            <Button
                              variant="ghost"
                              size="icon"
                              title="Delete"
                              className="hover:bg-rose-50 hover:text-rose-600"
                              onClick={() => setDeleting(p)}
                            >
                              <Trash2 className="size-4" />
                            </Button>
                          </div>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
            <Pagination
              pagination={products.data?.pagination}
              onPageChange={setPage}
              disabled={products.isFetching}
            />
          </>
        )}
      </Card>

      <ProductFormModal
        open={formOpen}
        onClose={() => setFormOpen(false)}
        product={editing}
      />

      <ConfirmDialog
        open={Boolean(deleting)}
        onClose={() => setDeleting(null)}
        onConfirm={handleDelete}
        loading={deleteMutation.isPending}
        title="Delete product"
        message={`Are you sure you want to delete “${deleting?.name}”? This removes it from the catalog. Its movement history is kept.`}
      />
    </>
  );
}
