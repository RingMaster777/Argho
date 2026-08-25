"use client";

import { useEffect, useState, type FormEvent } from "react";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input, Select, Textarea } from "@/components/ui/form-controls";
import { Modal } from "@/components/ui/modal";
import { useToast } from "@/components/ui/toaster";
import { useWarehouses } from "@/features/warehouses/hooks";
import { ApiError } from "@/lib/api-client";
import { useCreateProduct, useUpdateProduct } from "../hooks";
import type { Product } from "../api";

interface FormState {
  sku: string;
  name: string;
  description: string;
  category: string;
  price: string;
  cost_price: string;
  min_quantity: string;
  max_quantity: string;
  warehouse_id: string;
  is_active: boolean;
}

const EMPTY_FORM: FormState = {
  sku: "",
  name: "",
  description: "",
  category: "",
  price: "",
  cost_price: "",
  min_quantity: "0",
  max_quantity: "0",
  warehouse_id: "",
  is_active: true,
};

const baseSchema = {
  name: z.string().min(2, "Must be at least 2 characters"),
  description: z.string().max(500, "Must be at most 500 characters"),
  category: z.string().min(1, "Category is required"),
  price: z.coerce.number().positive("Must be greater than 0"),
  cost_price: z.coerce.number().positive("Must be greater than 0"),
  min_quantity: z.coerce.number().int().min(0, "Must be 0 or more"),
  max_quantity: z.coerce.number().int().positive("Must be greater than 0"),
};

const createSchema = z.object({
  ...baseSchema,
  sku: z.string().min(3, "Must be at least 3 characters").max(50),
  warehouse_id: z.string().uuid("Select a warehouse"),
});

const updateSchema = z.object(baseSchema);

interface ProductFormModalProps {
  open: boolean;
  onClose: () => void;
  /** Pass a product to edit it; omit (or pass null) to create. */
  product: Product | null;
}

export function ProductFormModal({ open, onClose, product }: ProductFormModalProps) {
  const isEdit = Boolean(product);
  const toast = useToast();
  const { data: warehouses } = useWarehouses();
  const createMutation = useCreateProduct();
  const updateMutation = useUpdateProduct();

  const [form, setForm] = useState<FormState>(EMPTY_FORM);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  // Reset the form whenever the modal opens for a different product.
  useEffect(() => {
    if (!open) return;
    setFieldErrors({});
    setFormError(null);
    setForm(
      product
        ? {
            sku: product.sku,
            name: product.name,
            description: product.description,
            category: product.category,
            price: String(product.price),
            cost_price: String(product.cost_price),
            min_quantity: String(product.min_quantity),
            max_quantity: String(product.max_quantity),
            warehouse_id: product.warehouse_id,
            is_active: product.is_active,
          }
        : EMPTY_FORM
    );
  }, [open, product]);

  function setField<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const parsed = isEdit
      ? updateSchema.safeParse(form)
      : createSchema.safeParse(form);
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

    const data = parsed.data;
    try {
      if (isEdit && product) {
        await updateMutation.mutateAsync({
          id: product.id,
          input: {
            name: data.name,
            description: data.description,
            category: data.category,
            price: data.price,
            cost_price: data.cost_price,
            min_quantity: data.min_quantity,
            max_quantity: data.max_quantity,
            is_active: form.is_active,
          },
        });
        toast.success("Product updated", data.name);
      } else {
        await createMutation.mutateAsync({
          name: data.name,
          description: data.description,
          category: data.category,
          price: data.price,
          cost_price: data.cost_price,
          min_quantity: data.min_quantity,
          max_quantity: data.max_quantity,
          warehouse_id: (parsed.data as z.infer<typeof createSchema>).warehouse_id,
          sku: (parsed.data as z.infer<typeof createSchema>).sku,
        });
        toast.success("Product created", data.name);
      }
      onClose();
    } catch (err) {
      setFormError(
        err instanceof ApiError
          ? err.message
          : "Could not save the product. Please try again."
      );
    }
  }

  const saving = createMutation.isPending || updateMutation.isPending;

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={isEdit ? "Edit product" : "Add product"}
      description={
        isEdit
          ? "SKU and warehouse cannot be changed after creation."
          : "Products live in a warehouse and track stock levels automatically."
      }
      size="lg"
    >
      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        {formError && (
          <div className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700">
            {formError}
          </div>
        )}

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Input
            label="SKU"
            placeholder="PROD-001"
            required
            disabled={isEdit}
            value={form.sku}
            onChange={(e) => setField("sku", e.target.value)}
            error={fieldErrors.sku}
          />
          <Input
            label="Category"
            placeholder="Electronics"
            required
            value={form.category}
            onChange={(e) => setField("category", e.target.value)}
            error={fieldErrors.category}
          />
        </div>

        <Input
          label="Name"
          placeholder="Widget A"
          required
          value={form.name}
          onChange={(e) => setField("name", e.target.value)}
          error={fieldErrors.name}
        />

        <Textarea
          label="Description"
          placeholder="Optional details about this product"
          value={form.description}
          onChange={(e) => setField("description", e.target.value)}
          error={fieldErrors.description}
        />

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Input
            label="Price"
            type="number"
            step="0.01"
            min="0"
            placeholder="99.99"
            required
            value={form.price}
            onChange={(e) => setField("price", e.target.value)}
            error={fieldErrors.price}
          />
          <Input
            label="Cost price"
            type="number"
            step="0.01"
            min="0"
            placeholder="50.00"
            required
            value={form.cost_price}
            onChange={(e) => setField("cost_price", e.target.value)}
            error={fieldErrors.cost_price}
          />
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <Input
            label="Min quantity"
            type="number"
            min="0"
            hint="Reorder point"
            required
            value={form.min_quantity}
            onChange={(e) => setField("min_quantity", e.target.value)}
            error={fieldErrors.min_quantity}
          />
          <Input
            label="Max quantity"
            type="number"
            min="0"
            hint="Stock ceiling"
            required
            value={form.max_quantity}
            onChange={(e) => setField("max_quantity", e.target.value)}
            error={fieldErrors.max_quantity}
          />
          {isEdit ? (
            <div className="flex items-end pb-1.5">
              <label className="flex cursor-pointer items-center gap-2 text-sm text-slate-700">
                <input
                  type="checkbox"
                  className="size-4 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500"
                  checked={form.is_active}
                  onChange={(e) => setField("is_active", e.target.checked)}
                />
                Active
              </label>
            </div>
          ) : (
            <Select
              label="Warehouse"
              required
              value={form.warehouse_id}
              onChange={(e) => setField("warehouse_id", e.target.value)}
              error={fieldErrors.warehouse_id}
            >
              <option value="">Select a warehouse…</option>
              {warehouses?.data.map((w) => (
                <option key={w.id} value={w.id}>
                  {w.name} — {w.location}
                </option>
              ))}
            </Select>
          )}
        </div>

        {isEdit && (
          <p className="text-xs text-slate-500">
            Warehouse: {warehouses?.data.find((w) => w.id === form.warehouse_id)?.name ?? "—"}
          </p>
        )}

        <div className="flex justify-end gap-3 pt-2">
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancel
          </Button>
          <Button type="submit" loading={saving}>
            {isEdit ? "Save changes" : "Create product"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
