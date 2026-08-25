"use client";

import { useState } from "react";
import { MapPin, Pencil, Plus, Trash2, Warehouse as WarehouseIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { ConfirmDialog } from "@/components/ui/confirm-dialog";
import { EmptyState } from "@/components/ui/empty-state";
import { useToast } from "@/components/ui/toaster";
import { ErrorState } from "@/components/shared/error-state";
import { PageHeader } from "@/components/shared/page-header";
import { WarehouseFormModal } from "@/features/warehouses/components/warehouse-form-modal";
import {
  useDeleteWarehouse,
  useWarehouses,
} from "@/features/warehouses/hooks";
import type { Warehouse } from "@/features/warehouses/api";
import { ApiError } from "@/lib/api-client";
import { formatDateTime } from "@/lib/utils";

export default function WarehousesPage() {
  const toast = useToast();
  const warehouses = useWarehouses();
  const deleteMutation = useDeleteWarehouse();

  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Warehouse | null>(null);
  const [deleting, setDeleting] = useState<Warehouse | null>(null);

  async function handleDelete() {
    if (!deleting) return;
    try {
      await deleteMutation.mutateAsync(deleting.id);
      toast.success("Warehouse deleted", deleting.name);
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
        title="Warehouses"
        description="Physical locations where your inventory is stored."
        actions={
          <Button
            onClick={() => {
              setEditing(null);
              setFormOpen(true);
            }}
          >
            <Plus className="size-4" />
            Add warehouse
          </Button>
        }
      />

      <Card>
        {warehouses.isLoading ? (
          <div className="grid grid-cols-1 gap-4 p-5 md:grid-cols-2 xl:grid-cols-3">
            {Array.from({ length: 3 }).map((_, i) => (
              <div
                key={i}
                className="h-40 animate-pulse rounded-xl border border-slate-200 bg-slate-100"
              />
            ))}
          </div>
        ) : warehouses.isError ? (
          <ErrorState
            error={warehouses.error}
            onRetry={() => warehouses.refetch()}
          />
        ) : (warehouses.data?.data.length ?? 0) === 0 ? (
          <EmptyState
            icon={WarehouseIcon}
            title="No warehouses yet"
            description="Add your first warehouse to start placing products in it."
            action={
              <Button
                onClick={() => {
                  setEditing(null);
                  setFormOpen(true);
                }}
              >
                <Plus className="size-4" />
                Add warehouse
              </Button>
            }
          />
        ) : (
          <div className="grid grid-cols-1 gap-4 p-5 md:grid-cols-2 xl:grid-cols-3">
            {warehouses.data!.data.map((w) => (
              <div
                key={w.id}
                className="flex flex-col rounded-xl border border-slate-200 p-5 transition-colors hover:border-indigo-200"
              >
                <div className="flex items-start justify-between gap-3">
                  <div className="flex size-10 items-center justify-center rounded-lg bg-indigo-50">
                    <WarehouseIcon className="size-5 text-indigo-600" />
                  </div>
                  <Badge tone={w.is_active ? "green" : "gray"}>
                    {w.is_active ? "Active" : "Inactive"}
                  </Badge>
                </div>

                <h3 className="mt-4 font-semibold text-slate-900">{w.name}</h3>
                <p className="mt-0.5 flex items-center gap-1 text-sm text-slate-500">
                  <MapPin className="size-3.5" />
                  {w.location}, {w.city}, {w.country}
                </p>
                <p className="mt-1 text-xs text-slate-400">{w.address}</p>
                <p className="mt-2 text-xs text-slate-400">
                  Added {formatDateTime(w.created_at)}
                </p>

                <div className="mt-4 flex justify-end gap-1 border-t border-slate-100 pt-3">
                  <Button
                    variant="ghost"
                    size="icon"
                    title="Edit"
                    onClick={() => {
                      setEditing(w);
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
                    onClick={() => setDeleting(w)}
                  >
                    <Trash2 className="size-4" />
                  </Button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>

      <WarehouseFormModal
        open={formOpen}
        onClose={() => setFormOpen(false)}
        warehouse={editing}
      />

      <ConfirmDialog
        open={Boolean(deleting)}
        onClose={() => setDeleting(null)}
        onConfirm={handleDelete}
        loading={deleteMutation.isPending}
        title="Delete warehouse"
        message={`Are you sure you want to delete “${deleting?.name}”? Make sure no products still reference it.`}
      />
    </>
  );
}
