import { ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { Pagination as PaginationMeta } from "@/types/api";
import { formatNumber } from "@/lib/utils";

interface PaginationProps {
  pagination: PaginationMeta | undefined;
  onPageChange: (page: number) => void;
  disabled?: boolean;
}

export function Pagination({ pagination, onPageChange, disabled }: PaginationProps) {
  if (!pagination || pagination.total === 0) return null;

  return (
    <div className="flex items-center justify-between border-t border-slate-100 px-5 py-3">
      <p className="text-xs text-slate-500">
        Page {formatNumber(pagination.page)} of {formatNumber(pagination.total_pages)} ·{" "}
        {formatNumber(pagination.total)}{" "}
        {pagination.total === 1 ? "item" : "items"}
      </p>
      <div className="flex gap-2">
        <Button
          variant="secondary"
          size="sm"
          disabled={!pagination.has_prev || disabled}
          onClick={() => onPageChange(pagination.page - 1)}
        >
          <ChevronLeft className="size-4" />
          Previous
        </Button>
        <Button
          variant="secondary"
          size="sm"
          disabled={!pagination.has_next || disabled}
          onClick={() => onPageChange(pagination.page + 1)}
        >
          Next
          <ChevronRight className="size-4" />
        </Button>
      </div>
    </div>
  );
}
