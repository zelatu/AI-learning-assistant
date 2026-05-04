import { NavLink } from "react-router-dom";
import type { UserSummary } from "@/types/api";
import type { NavigationItem } from "@/types/domain";
import { cn } from "@/utils/cn";

const navigationItems: NavigationItem[] = [
  {
    to: "/dashboard",
    label: "工作台",
    description: "查看当前目标、今日动作和最近系统建议。"
  },
  {
    to: "/chat",
    label: "智能对话",
    description: "提问、分析、生成计划，并查看引用和过程。"
  },
  {
    to: "/plan",
    label: "学习规划",
    description: "把目标拆成可执行的阶段安排和每日任务。"
  },
  {
    to: "/knowledge",
    label: "知识库",
    description: "导入资料、调试检索效果、检查分块与来源。"
  },
  {
    to: "/profile",
    label: "学习画像",
    description: "维护当前阶段、优势、薄弱点和阶段目标。"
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
          <p className="sidebar__eyebrow">训练营加分项目</p>
          <h1>知行 AI 学习助手</h1>
        </div>
      </div>

      <div className="sidebar__panel">
        <p className="sidebar__section-label">工作台概览</p>
        <p className="sidebar__summary">
          一个面向学习场景的 AI 工作区，串起目标推进、问答协作、规划生成、RAG 检索与学习画像。
        </p>
      </div>

      <div className="sidebar__panel sidebar__panel--accent">
        <p className="sidebar__section-label">当前能力</p>
        <ul className="sidebar__mini-list">
          <li>对话问答与知识引用</li>
          <li>ReAct 分析链路</li>
          <li>学习计划生成</li>
        </ul>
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
          <p className="sidebar__section-label">当前登录</p>
          <p className="sidebar__user">{user?.nickname ?? user?.username ?? "学习者"}</p>
        </div>
        <button className="button button--ghost button--full" onClick={onLogout} type="button">
          退出登录
        </button>
      </div>
    </aside>
  );
}
