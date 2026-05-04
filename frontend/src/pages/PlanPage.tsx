import { startTransition, useState } from "react";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { PlanItem, PlanRequest, PlanResponse } from "@/types/api";

const defaultRequest: PlanRequest = {
  goal: "帮我把训练营加分项目拆成一个 7 天内可落地、可演示的冲刺计划。",
  duration_days: 7
};

export function PlanPage() {
  const [request, setRequest] = useState(defaultRequest);
  const [generatedPlan, setGeneratedPlan] = useState<PlanResponse | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  usePageTitle("学习规划");

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsSubmitting(true);
    setError(null);

    try {
      const response = await apiClient.generatePlan(request);
      startTransition(() => {
        setGeneratedPlan(response);
      });
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "生成计划失败，请稍后再试。");
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="计划生成"
        title="把模糊目标，整理成可执行的学习冲刺"
        description="输入一个阶段目标和时长，系统会把任务拆成按天推进的计划，方便你直接照着做，也方便对外演示。"
      />

      <div className="stats-grid">
        <StatCard label="计划天数" value={String(generatedPlan?.items.length ?? 0)} detail="输出会包含摘要和逐天任务列表。" />
        <StatCard label="冲刺时长" value={`${request.duration_days} 天`} detail="当前请求结构已与后端规划接口保持一致。" />
        <StatCard label="当前状态" value={generatedPlan ? "已生成" : "待生成"} detail="后续可以继续把计划保存到数据库或任务流里。" />
      </div>

      <div className="plan-layout">
        <section className="surface surface--padded plan-summary">
          <h3>计划输入</h3>
          <form className="form-grid" onSubmit={handleSubmit}>
            <label className="field">
              <span>目标描述</span>
              <textarea
                onChange={(event) =>
                  setRequest((current) => ({ ...current, goal: event.target.value }))
                }
                rows={5}
                value={request.goal}
              />
            </label>

            <label className="field">
              <span>计划天数</span>
              <input
                min={1}
                onChange={(event) =>
                  setRequest((current) => ({
                    ...current,
                    duration_days: Number(event.target.value) || 1
                  }))
                }
                type="number"
                value={request.duration_days}
              />
            </label>

            {error ? <p className="form-error">{error}</p> : null}

            <button className="button" disabled={isSubmitting} type="submit">
              {isSubmitting ? "生成中..." : "生成学习计划"}
            </button>
          </form>
        </section>

        <section className="surface surface--padded">
          <h3>计划时间轴</h3>
          {generatedPlan ? (
            <div className="plan-list">
              <p className="surface__description">{generatedPlan.summary}</p>
              {generatedPlan.items.map((item) => (
                <PlanCard item={item} key={`${item.day}-${item.title}`} />
              ))}
            </div>
          ) : (
            <p className="surface__description">
              生成后，这里会按天展示计划内容，适合直接拿去执行或继续改写。
            </p>
          )}
        </section>

        <aside className="plan-sidepanel">
          <section className="surface surface--padded">
            <h3>使用建议</h3>
            <ul className="feature-list">
              <li>目标越具体，生成结果越容易落地。</li>
              <li>建议用 5 到 7 天的小冲刺，便于持续推进。</li>
              <li>可以把生成出的每日任务直接转成你自己的开发清单。</li>
            </ul>
          </section>

          <section className="surface surface--padded">
            <h3>适用场景</h3>
            <div className="list-stack">
              <article className="list-card">
                <strong>项目冲刺</strong>
                <p>适合围绕一个明确的交付目标做短周期推进。</p>
              </article>
              <article className="list-card">
                <strong>学习复习</strong>
                <p>适合把薄弱知识点拆成阶段复习任务。</p>
              </article>
            </div>
          </section>
        </aside>
      </div>
    </section>
  );
}

function PlanCard({ item }: { item: PlanItem }) {
  return (
    <article className="plan-card">
      <div className="plan-card__day">第 {item.day} 天</div>
      <div>
        <h4>{item.title}</h4>
        <ul className="feature-list">
          {item.tasks.map((task) => (
            <li key={task}>{task}</li>
          ))}
        </ul>
      </div>
    </article>
  );
}
