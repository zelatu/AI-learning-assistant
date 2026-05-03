import { PageHeader } from "../components/PageHeader";
import { ResultCard } from "../components/ResultCard";
import { demoKnowledgeItems } from "../services/mockData";

export function KnowledgePage() {
  return (
    <div className="page-stack">
      <PageHeader
        eyebrow="Knowledge"
        title="知识库调试"
        description="MVP 阶段这里先承接文档导入、文档列表和直接检索调试，方便快速验证 RAG 基座。"
      />

      <div className="grid-two">
        <section className="panel">
          <h2>导入文档</h2>
          <label className="field">
            <span>文档标题</span>
            <input defaultValue="week07 在线学习后台作业说明" />
          </label>
          <label className="field">
            <span>标签</span>
            <input defaultValue="week07, koa, react" />
          </label>
          <label className="field">
            <span>内容</span>
            <textarea rows={8} defaultValue="# 在线学习后台作业说明" />
          </label>
          <button className="primary-button" type="button">
            导入知识
          </button>
        </section>

        <section className="panel">
          <h2>检索调试</h2>
          <label className="field">
            <span>查询</span>
            <input defaultValue="课程管理 服务端排序" />
          </label>
          <button className="primary-button" type="button">
            搜索片段
          </button>
        </section>
      </div>

      <ResultCard title="当前文档与搜索结果">
        <div className="knowledge-list">
          {demoKnowledgeItems.map((item) => (
            <article className="knowledge-item" key={item.chunkId}>
              <strong>{item.documentTitle}</strong>
              <p>{item.content}</p>
              <span>score: {item.score.toFixed(2)}</span>
            </article>
          ))}
        </div>
      </ResultCard>
    </div>
  );
}

