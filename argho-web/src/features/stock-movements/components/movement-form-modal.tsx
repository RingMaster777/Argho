"use client";

import { useEffect, useMemo, useState, type FormEvent } from "react";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input, Select, Textarea } from "@/components/ui/form-controls";
import { Modal } from "@/components/ui/modal";
import { useToast } from "@/components/ui/toaster";
import { useProducts } from "@/features/products/hooks";
import { ApiError } from "@/lib/api-client";
import { formatNumber } from "@/lib/utils";
import { useCreateStockMovement } from "../hooks";
import { MOVEMENT_TYPES, type StockMovementType } from "../api";

interface FormState {
  product_id: string;
  type: StockMovementType | "";
  quantity: string;
  reference: string;
  notes: string;
}

const EMPTY_FORM: FormState = {
  product_id: "",
  type: "",
  quantity: "",
  reference: "",
  notes: "",
};

const movementSchema = z.object({
  product_id: z.string().uuid("Select a product"),
  type: z.enum(["IN", "OUT", "ADJUST", "RETURN"], {
    message: "Select a movement type",
  }),
  quantity: z.coerce.number().int().positive("Must be a whole number greater than 0"),
  reference: z.string().max(100, "Must be at most 100 characters"),
  notes: z.string().max(500, "Must be at most 500 characters"),
});

const TYPE_HINTS: Record<StockMovementType, string> = {
  IN: "Adds the quantity to the product's stock.",
  OUT: "Subtracts the quantity from the product's stock.",
  ADJUST: "Sets the product's stock to exactly this quantity.",
  RETURN: "Adds a returned quantity back to stock.",
};

export function MovementFormModal({
  open,
  onClose,
  productId,
}: {
  open: boolean;
  onClose: () => void;
  /** Pre-select this product when opening from a product row. */
  productId?: string | null;
}) {
  const toast = useToast();
  const { data: products } = useProducts(1, 100);
  const createMutation = useCreateStockMovement();

  const [form, setForm] = useState<FormState>(EMPTY_FORM);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setFieldErrors({});
    setFormError(null);
    setForm({ ...EMPTY_FORM, product_id: productId ?? "" });
  }, [open, productId]);

  const selectedProduct = useMemo(
    () => products?.data.find((p) => p.id === form.product_id),
    [products, form.product_id]
  );

  function setField<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const parsed = movementSchema.safeParse(form);
    if (!parsed.success) {
      const errors: Record<string, string> = {};
      for (const issue of parsed.error.issues) {
        const key = String(issue.path[0]);
        if (!errors[key]) errors[key] = issue.message;
      }
      setFieldErrors(errors);
      return;
    }
    setFieldErrors({});

    try {
      const { product_id, type, quantity, reference, notes } = parsed.data;
      await createMutation.mutateAsync({
        product_id,
        warehouse_id: selectedProduct!.warehouse_id,
        type,
        quantity,
        ...(reference && { reference }),
        ...(notes && { notes }),
      });
      toast.success(
        "Movement recorded",
        `${type} · ${formatNumber(quantity)} units`
      );
      onClose();
    } catch (err) {
      setFormError(
        err instanceof ApiError
          ? err.message
          : "Could not record the movement. Please try again."
      );
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Record stock movement"
      description="Movements update the product's quantity automatically."
    >
      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        {formError && (
          <div className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700">
            {formError}
          </div>
        )}

        <Select
          label="Product"
          required
          value={form.product_id}
          onChange={(e) => setField("product_id", e.target.value)}
          error={fieldErrors.product_id}
        >
          <option value="">Select a product…</option>
          {products?.data.map((p) => (
            <option key={p.id} value={p.id}>
              {p.sku} — {p.name} (stock: {p.quantity})
            </option>
          ))}
        </Select>

        {selectedProduct && (
          <p className="text-xs text-slate-500">
            Current stock:{" "}
            <span className="font-medium text-slate-700">
              {formatNumber(selectedProduct.quantity)}
            </span>{" "}
            · Warehouse is taken from the product.
          </p>
        )}

        <div className="grid grid-cols-2 gap-4">
          <Select
            label="Type"
            required
            value={form.type}
            onChange={(e) =>
              setField("type", e.target.value as StockMovementType | "")
            }
            error={fieldErrors.type}
          >
            <option value="">Select…</option>
            {MOVEMENT_TYPES.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </Select>
          <Input
            label="Quantity"
            type="number"
            min="1"
            step="1"
            placeholder="50"
            required
            value={form.quantity}
            onChange={(e) => setField("quantity", e.target.value)}
            error={fieldErrors.quantity}
          />
        </div>

        {form.type && (
          <p className="text-xs text-slate-500">{TYPE_HINTS[form.type]}</p>
        )}

        <Input
          label="Reference"
          placeholder="PO-12345 (optional)"
          value={form.reference}
          onChange={(e) => setField("reference", e.target.value)}
          error={fieldErrors.reference}
        />

        <Textarea
          label="Notes"
          placeholder="Why was this movement made? (optional)"
          value={form.notes}
          onChange={(e) => setField("notes", e.target.value)}
          error={fieldErrors.notes}
        />

        <div className="flex justify-end gap-3 pt-2">
          <Button variant="secondary" onClick={onClose} disabled={createMutation.isPending}>
            Cancel
          </Button>
          <Button type="submit" loading={createMutation.isPending}>
            Record movement
          </Button>
        </div>
      </form>
    </Modal>
  );
}
