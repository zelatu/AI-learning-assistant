import type { UserSummary } from "@/types/api";
import type { SessionState } from "@/types/domain";

const storageKey = "ai-learning-assistant.session";

const listeners = new Set<() => void>();
let sessionState = loadSessionState();

function loadSessionState(): SessionState {
  if (typeof window === "undefined") {
    return {
      token: null,
      user: null
    };
  }

  const raw = window.localStorage.getItem(storageKey);

  if (!raw) {
    return {
      token: null,
      user: null
    };
  }

  try {
    return JSON.parse(raw) as SessionState;
  } catch {
    return {
      token: null,
      user: null
    };
  }
}

function persistSessionState() {
  if (typeof window === "undefined") {
    return;
  }

  window.localStorage.setItem(storageKey, JSON.stringify(sessionState));
}

function emitChange() {
  listeners.forEach((listener) => listener());
}

export function getSessionSnapshot() {
  return sessionState;
}

export function subscribeToSession(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function setSession(token: string, user: UserSummary) {
  sessionState = {
    token,
    user
  };
  persistSessionState();
  emitChange();
}

export function clearSession() {
  sessionState = {
    token: null,
    user: null
  };
  persistSessionState();
  emitChange();
}
