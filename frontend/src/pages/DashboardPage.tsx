import { Link } from "react-router-dom";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";

const quickActions = [
  {
    title: "继续智能对话",
    description: "继续围绕当前项目提问、分析卡点或让系统生成下一步建议。",
    to: "/chat",
    cta: "进入对话"
  },
  {
    title: "补充知识资料",
    description: "导入项目文档、方案记录或学习笔记，增强后续问答和分析质量。",
    to: "/knowledge",
    cta: "管理知识库"
  },
  {
    title: "生成本周计划",
    description: "把现在的目标拆成按天推进的执行清单，便于真正落地。",
    to: "/plan",
    cta: "查看计划"
  }
];

const dashboardCards = [
  {
    title: "当前学习目标",
    content: "把训练营加分项目打磨成一套前后端完整、可以正式演示的 AI 学习助手。",
    note: "建议优先完成第一期正式产品化前端重构，再继续后端持久化。 "
  },
  {
    title: "今日建议动作",
    content: "完成工作台、对话页和全局壳层重构，建立后续所有页面可复用的设计系统基础。",
    note: "这是最容易显著提升“正式项目感”的一轮。"
  },
  {
    title: "系统当前能力",
    content: "已打通问答、分析、规划、知识导入与检索、学习画像维护。",
    note: "下一阶段重点是产品化体验、持久化与服务编排。"
  }
];

const recentModules = [
  {
    title: "最近对话",
    summary: "继续围绕正式产品化前端方案执行第一期重构。",
    meta: "来自智能对话"
  },
  {
    title: "最近计划",
    summary: "先完成全局壳层、工作台首页和三栏智能对话页，再推进知识库后台化。",
    meta: "来自学习计划"
  },
  {
    title: "知识库状态",
    summary: "文档导入和检索链路可用，适合后续进一步升级成资料管理后台。",
    meta: "来自知识库"
  }
];

export function DashboardPage() {
  usePageTitle("工作台");

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="学习总览"
        title="把目标、资料、对话和计划收拢到同一个工作台"
        description="这里不只是首页，而是整个学习系统的总调度中心。你可以快速看到当前目标、今天该做什么，以及系统建议的下一步。"
      />

      <div className="stats-grid">
        <StatCard label="当前阶段" value="产品化重构" detail="正在把 MVP 打磨成更像正式上线项目的完整产品。" />
        <StatCard label="当前重点" value="前端第一期" detail="优先完成全局壳层、工作台首页与三栏智能对话页。" />
        <StatCard label="系统链路" value="已打通" detail="问答、分析、规划、RAG 和画像接口都已经可联调。" />
      </div>

      <section className="dashboard-hero surface surface--padded">
        <div className="dashboard-hero__content">
          <p className="dashboard-hero__eyebrow">今日优先级</p>
          <h3>先做出一套像正式产品的 AI 学习工作台，再继续补强后端能力。</h3>
          <p className="surface__description">
            这一轮的目标不是继续叠功能，而是把已有能力组织成一个结构清晰、体验稳定、适合展示和后续扩展的产品外壳。
          </p>
        </div>
        <div className="dashboard-hero__actions">
          <Link className="button" to="/chat">
            进入主对话区
          </Link>
          <Link className="button button--ghost" to="/plan">
            查看当前计划
          </Link>
        </div>
      </section>

      <div className="dashboard-grid">
        <section className="dashboard-grid__main">
          <div className="surface surface--padded">
            <h3>当前工作焦点</h3>
            <div className="list-stack">
              {dashboardCards.map((card) => (
                <article className="list-card" key={card.title}>
                  <strong>{card.title}</strong>
                  <p>{card.content}</p>
                  <span>{card.note}</span>
                </article>
              ))}
            </div>
          </div>

          <div className="surface surface--padded">
            <h3>快速入口</h3>
            <div className="action-grid">
              {quickActions.map((action) => (
                <article className="action-card" key={action.title}>
                  <strong>{action.title}</strong>
                  <p>{action.description}</p>
                  <Link className="button button--ghost" to={action.to}>
                    {action.cta}
                  </Link>
                </article>
              ))}
            </div>
          </div>
        </section>

        <aside className="dashboard-grid__side">
          <section className="surface surface--padded">
            <h3>最近沉淀</h3>
            <div className="list-stack">
              {recentModules.map((item) => (
                <article className="list-card" key={item.title}>
                  <strong>{item.title}</strong>
                  <p>{item.summary}</p>
                  <span>{item.meta}</span>
                </article>
              ))}
            </div>
          </section>

          <section className="surface surface--padded">
            <h3>下一步建议</h3>
            <ul className="feature-list">
              <li>完成新工作台和主对话结构后，再统一升级知识库页面。</li>
              <li>后端持久化优先从 `user-service` 入手，补齐会话与画像沉淀。</li>
              <li>等产品骨架稳定后，再考虑 `eino` 工作流集成。</li>
            </ul>
          </section>
        </aside>
      </div>
    </section>
  );
}
