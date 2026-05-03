import { NavLink } from "react-router-dom";
import type { UserSummary } from "@/types/api";
import type { NavigationItem } from "@/types/domain";
import { cn } from "@/utils/cn";

const navigationItems: NavigationItem[] = [
  {
    to: "/chat",
    label: "Chat",
    description: "Ask, inspect reasoning, and review citations."
  },
  {
    to: "/plan",
    label: "Plan",
    description: "Create study plans and track saved sprints."
  },
  {
    to: "/knowledge",
    label: "Knowledge",
    description: "Search indexed material and inspect chunks."
  },
  {
    to: "/profile",
    label: "Profile",
    description: "Capture strengths, gaps, and your current target."
  }
];

type SidebarNavProps = {
  user: UserSummary | null;
  onLogout: () => void;
};

export function SidebarNav({ user, onLogout }: SidebarNavProps) {
  return (
    <aside className="sidebar">
      <div className="sidebar__brand">
        <div className="sidebar__brand-mark">AI</div>
        <div>
          <p className="sidebar__eyebrow">Project baseline</p>
          <h1>Learning Assistant</h1>
        </div>
      </div>

      <div className="sidebar__panel">
        <p className="sidebar__section-label">Workspace</p>
        <p className="sidebar__summary">
          A focused frontend shell for auth, chat, planning, knowledge search, and learner profiles.
        </p>
      </div>

      <nav className="sidebar__nav" aria-label="Primary">
        {navigationItems.map((item) => (
          <NavLink
            key={item.to}
            className={({ isActive }) =>
              cn("sidebar__link", isActive && "sidebar__link--active")
            }
            to={item.to}
          >
            <span className="sidebar__link-label">{item.label}</span>
            <span className="sidebar__link-description">{item.description}</span>
          </NavLink>
        ))}
      </nav>

      <div className="sidebar__footer">
        <div>
          <p className="sidebar__section-label">Signed in as</p>
          <p className="sidebar__user">{user?.nickname ?? user?.username ?? "Learner"}</p>
        </div>
        <button className="button button--ghost button--full" onClick={onLogout} type="button">
          Log out
        </button>
      </div>
    </aside>
  );
}
