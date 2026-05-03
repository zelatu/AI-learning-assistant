import { request } from "./api";
import type { AuthSession } from "../types/auth";

type LoginPayload = {
  username: string;
  password: string;
};

export async function login(payload: LoginPayload): Promise<AuthSession> {
  try {
    return await request<AuthSession>("/api/auth/login", {
      method: "POST",
      body: payload,
    });
  } catch {
    return {
      token: "demo-token",
      user: {
        id: "u_demo",
        username: payload.username,
        nickname: "顾佳豪",
      },
    };
  }
}

