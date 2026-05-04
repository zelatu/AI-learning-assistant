import { startTransition, useState } from "react";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { PlanItem, PlanRequest, PlanResponse } from "@/types/api";

const defaultRequest: PlanRequest = {
  goal: "Help me map a 7 day sprint toward the final project demo.",
  duration_days: 7
};

export function PlanPage() {
  const [request, setRequest] = useState(defaultRequest);
  const [generatedPlan, setGeneratedPlan] = useState<PlanResponse | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  usePageTitle("Plan");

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
      setError(submitError instanceof Error ? submitError.message : "Unable to generate plan.");
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="Planning"
        title="Shape study goals into a runnable sprint"
        description="This page is ready for both lightweight plan generation and future execution traces."
      />

      <div className="stats-grid">
        <StatCard label="Plan items" value={String(generatedPlan?.items.length ?? 0)} detail="The plan response returns a summary plus day-by-day items." />
        <StatCard label="Sprint length" value={`${request.duration_days} days`} detail="The request shape mirrors the planner endpoint from the docs." />
        <StatCard label="State" value={generatedPlan ? "Generated" : "Draft"} detail="Current output stays local and can later be persisted by the backend." />
      </div>

      <div className="content-grid">
        <section className="surface surface--padded">
          <form className="form-grid" onSubmit={handleSubmit}>
            <label className="field">
              <span>Goal</span>
              <textarea
                onChange={(event) =>
                  setRequest((current) => ({ ...current, goal: event.target.value }))
                }
                rows={5}
                value={request.goal}
              />
            </label>

            <label className="field">
              <span>Duration (days)</span>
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
              {isSubmitting ? "Generating..." : "Generate plan"}
            </button>
          </form>
        </section>

        <section className="surface surface--padded">
          <h3>Latest generated outline</h3>
          {generatedPlan ? (
            <div className="plan-list">
              <p className="surface__description">{generatedPlan.summary}</p>
              {generatedPlan.items.map((item) => (
                <PlanCard item={item} key={`${item.day}-${item.title}`} />
              ))}
            </div>
          ) : (
            <p className="surface__description">
              Generate a plan to preview how this page will render day-by-day steps.
            </p>
          )}
        </section>

        <section className="surface surface--padded">
          <h3>How to use this page</h3>
          <ul className="feature-list">
            <li>Describe a concrete study or delivery goal in one sentence.</li>
            <li>Choose a short sprint length so the plan stays actionable.</li>
            <li>Use the generated day blocks as a working checklist for the next iteration.</li>
          </ul>
        </section>
      </div>
    </section>
  );
}

function PlanCard({ item }: { item: PlanItem }) {
  return (
    <article className="plan-card">
      <div className="plan-card__day">Day {item.day}</div>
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
