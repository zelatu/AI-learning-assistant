import { PageHeader } from "../components/PageHeader";
import { ResultCard } from "../components/ResultCard";
import { demoPlan } from "../services/mockData";

export function PlanPage() {
  return (
    <div className="page-stack">
      <PageHeader
        eyebrow="Planning"
        title="学习计划"
        description="计划页优先体现按天拆分的结构化结果，方便后续接 Plan-and-Execute。"
      />

      <section className="panel">
        <label className="field field--grow">
          <span>目标</span>
          <textarea defaultValue="帮我做一份最终大作业前 7 天冲刺计划" rows={3} />
        </label>
        <button className="primary-button" type="button">
          生成计划
        </button>
      </section>

      <ResultCard title={demoPlan.summary}>
        <div className="plan-list">
          {demoPlan.items.map((item) => (
            <article className="plan-item" key={item.day}>
              <div className="plan-item__day">Day {item.day}</div>
              <div>
                <strong>{item.title}</strong>
                <ul>
                  {item.tasks.map((task) => (
                    <li key={task}>{task}</li>
                  ))}
                </ul>
              </div>
            </article>
          ))}
        </div>
      </ResultCard>
    </div>
  );
}

