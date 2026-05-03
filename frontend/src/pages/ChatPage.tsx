import { PageHeader } from "../components/PageHeader";
import { ResultCard } from "../components/ResultCard";
import { demoChatResult } from "../services/mockData";

export function ChatPage() {
  return (
    <div className="page-stack">
      <PageHeader
        eyebrow="Assistant"
        title="助教对话"
        description="这里优先承接 QA、ReAct 和 Plan 三种返回结构，保证前端联调时能稳定展示引用、步骤和计划。"
      />

      <section className="panel">
        <div className="panel__row">
          <label className="field">
            <span>模式</span>
            <select defaultValue="qa">
              <option value="qa">QA / RAG</option>
              <option value="react">ReAct / 分析</option>
              <option value="plan">Plan / 规划</option>
            </select>
          </label>
          <label className="field field--grow">
            <span>问题</span>
            <textarea
              defaultValue="课程后台作业里课程排序是怎么做的？"
              rows={4}
            />
          </label>
        </div>
        <button className="primary-button" type="button">
          发送请求
        </button>
      </section>

      <div className="grid-two">
        <ResultCard title="答案">
          <p>{demoChatResult.answer}</p>
        </ResultCard>
        <ResultCard title="引用来源">
          {demoChatResult.citations.map((citation) => (
            <article className="citation-item" key={citation.originPath}>
              <strong>{citation.documentTitle}</strong>
              <p>{citation.snippet}</p>
              <span>{citation.originPath}</span>
            </article>
          ))}
        </ResultCard>
      </div>

      <ResultCard title="工具步骤">
        <div className="steps">
          {demoChatResult.steps.map((step) => (
            <div className="step-item" key={`${step.tool}-${step.observation}`}>
              <strong>{step.tool}</strong>
              <p>{step.observation}</p>
            </div>
          ))}
        </div>
      </ResultCard>
    </div>
  );
}

