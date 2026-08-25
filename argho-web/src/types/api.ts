// Shared API types — mirror the Go backend's response DTOs.

/** Error body returned by the Argho API on failures. */
export interface ErrorResponse {
  code: string;
  message: string;
  details?: string;
}

/** Pagination metadata returned alongside paginated lists. */
export interface Pagination {
  page: number;
  page_size: number;
  total: number;
  total_pages: number;
  has_next: boolean;
  has_prev: boolean;
}

export interface Paginated<T> {
  data: T[];
  pagination: Pagination;
}

export type UserRole = "ADMIN" | "MANAGER" | "STAFF" | "VIEWER";

export interface User {
  id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: string;
  is_active: boolean;
  created_at: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}
