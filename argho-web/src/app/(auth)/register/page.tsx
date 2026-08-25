"use client";

import { useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/form-controls";
import { Card, CardContent } from "@/components/ui/card";
import { useToast } from "@/components/ui/toaster";
import { useAuth } from "@/features/auth/auth-provider";
import { ApiError } from "@/lib/api-client";

const registerSchema = z.object({
  first_name: z.string().min(2, "Must be at least 2 characters"),
  last_name: z.string().min(2, "Must be at least 2 characters"),
  email: z.string().email("Enter a valid email address"),
  password: z.string().min(8, "Must be at least 8 characters"),
});

export default function RegisterPage() {
  const router = useRouter();
  const { register } = useAuth();
  const toast = useToast();

  const [form, setForm] = useState({
    first_name: "",
    last_name: "",
    email: "",
    password: "",
  });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  function setField(key: keyof typeof form, value: string) {
    setForm((prev) => ({ ...prev, [key]: value }));
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setFormError(null);

    const parsed = registerSchema.safeParse(form);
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

    setSubmitting(true);
    try {
      const user = await register(parsed.data);
      toast.success(
        "Account created",
        `Welcome, ${user.first_name}. You can now sign in.`
      );
      router.push("/login");
    } catch (err) {
      setFormError(
        err instanceof ApiError ? err.message : "Registration failed. Please try again."
      );
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Card>
      <CardContent className="p-6">
        <h2 className="text-lg font-semibold text-slate-900">Create account</h2>
        <p className="mt-1 text-sm text-slate-500">
          New accounts start with the STAFF role.
        </p>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4" noValidate>
          {formError && (
            <div className="rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-sm text-rose-700">
              {formError}
            </div>
          )}

          <div className="grid grid-cols-2 gap-4">
            <Input
              label="First name"
              placeholder="John"
              autoComplete="given-name"
              required
              value={form.first_name}
              onChange={(e) => setField("first_name", e.target.value)}
              error={fieldErrors.first_name}
            />
            <Input
              label="Last name"
              placeholder="Doe"
              autoComplete="family-name"
              required
              value={form.last_name}
              onChange={(e) => setField("last_name", e.target.value)}
              error={fieldErrors.last_name}
            />
          </div>
          <Input
            label="Email"
            type="email"
            placeholder="you@company.com"
            autoComplete="email"
            required
            value={form.email}
            onChange={(e) => setField("email", e.target.value)}
            error={fieldErrors.email}
          />
          <Input
            label="Password"
            type="password"
            placeholder="At least 8 characters"
            autoComplete="new-password"
            required
            value={form.password}
            onChange={(e) => setField("password", e.target.value)}
            error={fieldErrors.password}
          />

          <Button type="submit" className="w-full" loading={submitting}>
            Create account
          </Button>
        </form>

        <p className="mt-6 text-center text-sm text-slate-500">
          Already have an account?{" "}
          <Link
            href="/login"
            className="font-medium text-indigo-600 hover:text-indigo-700"
          >
            Sign in
          </Link>
        </p>
      </CardContent>
    </Card>
  );
}
