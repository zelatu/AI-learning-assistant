import { NavLink, Outlet } from "react-router-dom";
import { useAuth } from "../hooks/useAuth";

const navItems = [
  { to: "/", label: "助教对话" },
  { to: "/plan", label: "学习计划" },
  { to: "/knowledge", label: "知识库" },
  { to: "/profile", label: "学习画像" },
];

export function AppLayout() {
  const auth = useAuth();

  return (
    <div className="shell">
      <aside className="sidebar">
        <div>
          <div className="sidebar__brand">AI Learning Assistant</div>
          <p className="sidebar__tagline">
            训练营加分项目的微服务 AI 助教骨架
          </p>
        </div>
        <nav className="sidebar__nav">
          {navItems.map((item) => (
            <NavLink
              key={item.to}
              className={({ isActive }) =>
                isActive ? "sidebar__link sidebar__link--active" : "sidebar__link"
              }
              to={item.to}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="sidebar__footer">
          <span className="sidebar__user-label">当前用户</span>
          <strong>{auth.user?.nickname ?? "Demo User"}</strong>
          <span>{auth.user?.username ?? "gujiahao"}</span>
        </div>
      </aside>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}

