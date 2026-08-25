import { api } from "@/lib/api-client";
import type { LoginResponse, User } from "@/types/api";

export interface LoginInput {
  email: string;
  password: string;
}

export interface RegisterInput {
  email: string;
  password: string;
  first_name: string;
  last_name: string;
}

export async function loginRequest(input: LoginInput): Promise<LoginResponse> {
  return api.post<LoginResponse>("/auth/login", input);
}

export async function registerRequest(input: RegisterInput): Promise<User> {
  return api.post<User>("/auth/register", input);
}
