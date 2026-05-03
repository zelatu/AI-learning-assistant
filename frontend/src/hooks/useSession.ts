import { useSyncExternalStore } from "react";
import {
  clearSession,
  getSessionSnapshot,
  setSession,
  subscribeToSession
} from "@/store/sessionStore";

export function useSession() {
  const session = useSyncExternalStore(
    subscribeToSession,
    getSessionSnapshot,
    getSessionSnapshot
  );

  return {
    session,
    isAuthenticated: Boolean(session.token),
    setSession,
    clearSession
  };
}
