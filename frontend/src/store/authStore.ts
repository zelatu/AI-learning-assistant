import type { AuthSession } from "../types/auth";

type Snapshot = AuthSession;
type Listener = () => void;

let snapshot: Snapshot = {
  token: "",
  user: null,
};

const listeners = new Set<Listener>();

function emit() {
  for (const listener of listeners) {
    listener();
  }
}

export const authStore = {
  getSnapshot(): Snapshot {
    return snapshot;
  },
  subscribe(listener: Listener) {
    listeners.add(listener);
    return () => listeners.delete(listener);
  },
  setAuth(next: Snapshot) {
    snapshot = next;
    emit();
  },
};

