import { PageHeader } from "../components/PageHeader";
import { ResultCard } from "../components/ResultCard";
import { demoProfile } from "../services/mockData";

export function ProfilePage() {
  return (
    <div className="page-stack">
      <PageHeader
        eyebrow="Profile"
        title="学习画像"
        description="这里用于承接当前阶段、优势项、薄弱点和目标方向，作为 ReAct 与计划生成的关键上下文。"
      />

      <div className="grid-two">
        <ResultCard title="当前阶段">
          <p>{demoProfile.currentStage}</p>
        </ResultCard>
        <ResultCard title="目标">
          <p>{demoProfile.target}</p>
        </ResultCard>
      </div>

      <div className="grid-two">
        <ResultCard title="优势项">
          <div className="tag-list">
            {demoProfile.strengths.map((item) => (
              <span className="tag" key={item}>
                {item}
              </span>
            ))}
          </div>
        </ResultCard>
        <ResultCard title="薄弱点">
          <div className="tag-list">
            {demoProfile.weakTopics.map((item) => (
              <span className="tag tag--warning" key={item}>
                {item}
              </span>
            ))}
          </div>
        </ResultCard>
      </div>
    </div>
  );
}

