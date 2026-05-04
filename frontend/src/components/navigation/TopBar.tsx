import { useLocation } from "react-router-dom";
import type { UserSummary } from "@/types/api";

const pageMeta: Record<string, { title: string; subtitle: string }> = {
  "/dashboard": {
    title: "工作台",
    subtitle: "围绕当前学习目标推进今天最重要的动作"
  },
  "/chat": {
    title: "智能对话",
    subtitle: "围绕知识问答、学习分析和计划生成进行深入协作"
  },
  "/knowledge": {
    title: "知识库",
    subtitle: "管理资料、检查分块，并调试 RAG 检索效果"
  },
  "/plan": {
    title: "学习计划",
    subtitle: "把阶段目标拆成真正可执行的推进路径"
  },
  "/profile": {
    title: "学习画像",
    subtitle: "维护系统理解你的方式，让建议更贴近真实需求"
  }
};

type TopBarProps = {
  user: UserSummary | null;
};

export function TopBar({ user }: TopBarProps) {
  const location = useLocation();
  const meta = pageMeta[location.pathname] ?? pageMeta["/dashboard"];

  return (
    <header className="topbar">
      <div>
        <p className="topbar__eyebrow">正式产品化第一期</p>
        <h2>{meta.title}</h2>
        <p className="topbar__subtitle">{meta.subtitle}</p>
      </div>

      <div className="topbar__actions">
        <div className="topbar__status">
          <span className="status-dot" />
          <span>系统可用</span>
        </div>
        <div className="topbar__usercard">
          <div className="topbar__avatar">
            {(user?.nickname ?? user?.username ?? "学").slice(0, 1).toUpperCase()}
          </div>
          <div>
            <strong>{user?.nickname ?? user?.username ?? "学习者"}</strong>
            <p>{user?.username ?? "local-user"}</p>
          </div>
        </div>
      </div>
    </header>
  );
}
