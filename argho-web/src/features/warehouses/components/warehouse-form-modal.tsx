"use client";

import { useEffect, useState, type FormEvent } from "react";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/form-controls";
import { Modal } from "@/components/ui/modal";
import { useToast } from "@/components/ui/toaster";
import { ApiError } from "@/lib/api-client";
import { useCreateWarehouse, useUpdateWarehouse } from "../hooks";
import type { Warehouse } from "../api";

interface FormState {
  name: string;
  location: string;
  address: string;
  city: string;
  country: string;
  is_active: boolean;
}

const EMPTY_FORM: FormState = {
  name: "",
  location: "",
  address: "",
  city: "",
  country: "",
  is_active: true,
};

const baseSchema = {
  name: z.string().min(2, "Must be at least 2 characters"),
  location: z.string().min(2, "Must be at least 2 characters"),
  address: z.string().min(5, "Must be at least 5 characters"),
  city: z.string().min(2, "Must be at least 2 characters"),
  country: z.string().min(2, "Must be at least 2 characters"),
};

const createSchema = z.object(baseSchema);
const updateSchema = z.object(baseSchema);

interface WarehouseFormModalProps {
  open: boolean;
  onClose: () => void;
  /** Pass a warehouse to edit it; omit (or pass null) to create. */
  warehouse: Warehouse | null;
}

export function WarehouseFormModal({
  open,
  onClose,
  warehouse,
}: WarehouseFormModalProps) {
  const isEdit = Boolean(warehouse);
  const toast = useToast();
  const createMutation = useCreateWarehouse();
  const updateMutation = useUpdateWarehouse();

  const [form, setForm] = useState<FormState>(EMPTY_FORM);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setFieldErrors({});
    setFormError(null);
    setForm(
      warehouse
        ? {
            name: warehouse.name,
            location: warehouse.location,
            address: warehouse.address,
            city: warehouse.city,
            country: warehouse.country,
            is_active: warehouse.is_active,
          }
        : EMPTY_FORM
    );
  }, [open, warehouse]);

  function setField<K extends keyof FormState>(key: K, value: FormState[K]) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const parsed = (isEdit ? updateSchema : createSchema).safeParse(form);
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
      if (isEdit && warehouse) {
        await updateMutation.mutateAsync({
          id: warehouse.id,
          input: { ...data, is_active: form.is_active },
        });
        toast.success("Warehouse updated", data.name);
      } else {
        await createMutation.mutateAsync(data);
        toast.success("Warehouse created", data.name);
      }
      onClose();
    } catch (err) {
      setFormError(
        err instanceof ApiError
          ? err.message
          : "Could not save the warehouse. Please try again."
      );
    }
  }

  const saving = createMutation.isPending || updateMutation.isPending;

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={isEdit ? "Edit warehouse" : "Add warehouse"}
      description="Each warehouse needs a unique name and location combination."
    >
      <form onSubmit={handleSubmit} className="space-y-4" noValidate>
        {formError && (
          <div className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700">
            {formError}
          </div>
        )}

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Input
            label="Name"
            placeholder="Main Warehouse"
            required
            value={form.name}
            onChange={(e) => setField("name", e.target.value)}
            error={fieldErrors.name}
          />
          <Input
            label="Location"
            placeholder="New York"
            required
            value={form.location}
            onChange={(e) => setField("location", e.target.value)}
            error={fieldErrors.location}
          />
        </div>

        <Input
          label="Address"
          placeholder="123 Industrial Ave"
          required
          value={form.address}
          onChange={(e) => setField("address", e.target.value)}
          error={fieldErrors.address}
        />

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Input
            label="City"
            placeholder="New York"
            required
            value={form.city}
            onChange={(e) => setField("city", e.target.value)}
            error={fieldErrors.city}
          />
          <Input
            label="Country"
            placeholder="USA"
            required
            value={form.country}
            onChange={(e) => setField("country", e.target.value)}
            error={fieldErrors.country}
          />
        </div>

        {isEdit && (
          <label className="flex cursor-pointer items-center gap-2 text-sm text-slate-700">
            <input
              type="checkbox"
              className="size-4 rounded border-slate-300 text-indigo-600 focus:ring-indigo-500"
              checked={form.is_active}
              onChange={(e) => setField("is_active", e.target.checked)}
            />
            Active
          </label>
        )}

        <div className="flex justify-end gap-3 pt-2">
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Cancel
          </Button>
          <Button type="submit" loading={saving}>
            {isEdit ? "Save changes" : "Create warehouse"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
