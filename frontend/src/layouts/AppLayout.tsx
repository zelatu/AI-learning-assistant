import { Navigate, Outlet } from "react-router-dom";
import { SidebarNav } from "@/components/navigation/SidebarNav";
import { TopBar } from "@/components/navigation/TopBar";
import { useSession } from "@/hooks/useSession";

export function AppLayout() {
  const { clearSession, isAuthenticated, session } = useSession();

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />;
  }

  return (
    <div className="shell">
      <SidebarNav user={session.user} onLogout={clearSession} />
      <main className="shell__content">
        <div className="shell__content-inner">
          <TopBar user={session.user} />
          <Outlet />
        </div>
      </main>
    </div>
  );
}
