import { startTransition, useEffect, useState } from "react";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { KnowledgeDocument, KnowledgeSearchResult } from "@/types/api";
import { joinTags, splitTags } from "@/utils/format";

export function KnowledgePage() {
  const [query, setQuery] = useState("gRPC 服务边界应该如何划分");
  const [topK, setTopK] = useState(5);
  const [title, setTitle] = useState("RAG MVP 检查清单");
  const [sourceType, setSourceType] = useState("markdown");
  const [content, setContent] = useState("# gRPC 与 RAG\n\n优先把 RAG 的展示价值跑通，再补强 gRPC 调用链路与稳定性。");
  const [originPath, setOriginPath] = useState("docs/rag-mvp-checklist.md");
  const [tagsInput, setTagsInput] = useState("rag，grpc，demo");
  const [documents, setDocuments] = useState<KnowledgeDocument[]>([]);
  const [results, setResults] = useState<KnowledgeSearchResult[]>([]);
  const [selectedDocumentId, setSelectedDocumentId] = useState<string | null>(null);
  const [isImporting, setIsImporting] = useState(false);
  const [isSearching, setIsSearching] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  usePageTitle("知识库");

  useEffect(() => {
    let isMounted = true;

    apiClient
      .listDocuments()
      .then((response) => {
        if (isMounted) {
          setDocuments(response.items);
        }
      })
      .catch(() => {
        if (isMounted) {
          setDocuments([]);
        }
      });

    return () => {
      isMounted = false;
    };
  }, []);

  const selectedDocument =
    documents.find((document) => document.document_id === selectedDocumentId) ?? documents[0] ?? null;

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsSearching(true);
    setError(null);

    try {
      const response = await apiClient.searchKnowledge({
        query,
        top_k: topK
      });

      startTransition(() => {
        setResults(response.chunks);
      });
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "检索失败，请稍后再试。");
    } finally {
      setIsSearching(false);
    }
  }

  async function handleImport(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsImporting(true);
    setError(null);
    setFeedback(null);

    try {
      const response = await apiClient.importKnowledge({
        title,
        source_type: sourceType,
        content,
        tags: splitTags(tagsInput),
        origin_path: originPath
      });

      const documentsResponse = await apiClient.listDocuments();
      setDocuments(documentsResponse.items);
      setFeedback(`文档已导入，编号 ${response.document_id}。`);
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "导入失败，请检查内容后重试。");
    } finally {
      setIsImporting(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="RAG 工作台"
        title="把资料真正喂给系统，并直接观察检索效果"
        description="这里用于导入文档、查看索引结果和测试召回质量，是知识库链路最适合演示与排查的页面。"
      />

      <div className="stats-grid">
        <StatCard label="已入库文档" value={String(documents.length)} detail="后续可以继续扩展为批量导入、同步任务和状态追踪。" />
        <StatCard label="召回数量" value={String(topK)} detail="当前已接入 Top K 参数，可直接观察召回深度变化。" />
        <StatCard label="检索模式" value="直接调试" detail="适合在对话拼装答案之前，先单独验证 RAG 质量。" />
      </div>

      <div className="knowledge-layout">
        <section className="surface surface--padded knowledge-sidebar">
          <div className="section-header-inline">
            <div>
              <p className="assistant-workspace__eyebrow">文档仓库</p>
              <h3>已入库文档</h3>
            </div>
          </div>

          <div className="knowledge-document-list">
            {documents.length ? (
              documents.map((document) => {
                const active = (selectedDocument?.document_id ?? "") === document.document_id;

                return (
                  <article
                    className={`knowledge-document-item ${active ? "knowledge-document-item--active" : ""}`}
                    key={document.document_id}
                    onClick={() => setSelectedDocumentId(document.document_id)}
                  >
                    <strong>{document.title}</strong>
                    <p>{document.source_type}</p>
                    {document.tags?.length ? <code>{joinTags(document.tags)}</code> : null}
                  </article>
                );
              })
            ) : (
              <p className="surface__description">还没有导入文档，先在中间面板添加第一份资料。</p>
            )}
          </div>
        </section>

        <section className="knowledge-main">
          <section className="surface surface--padded">
            <h3>导入文档</h3>
            <form className="form-grid" onSubmit={handleImport}>
              <label className="field">
                <span>文档标题</span>
                <input onChange={(event) => setTitle(event.target.value)} type="text" value={title} />
              </label>

              <div className="two-column-fields">
                <label className="field">
                  <span>来源类型</span>
                  <input onChange={(event) => setSourceType(event.target.value)} type="text" value={sourceType} />
                </label>

                <label className="field">
                  <span>原始路径</span>
                  <input onChange={(event) => setOriginPath(event.target.value)} type="text" value={originPath} />
                </label>
              </div>

              <label className="field">
                <span>标签</span>
                <input onChange={(event) => setTagsInput(event.target.value)} type="text" value={tagsInput} />
              </label>

              <label className="field">
                <span>正文内容</span>
                <textarea onChange={(event) => setContent(event.target.value)} rows={8} value={content} />
              </label>

              {feedback ? <p className="form-success">{feedback}</p> : null}

              <button className="button" disabled={isImporting} type="submit">
                {isImporting ? "导入中..." : "导入到知识库"}
              </button>
            </form>
          </section>

          <section className="surface surface--padded">
            <h3>当前文档详情</h3>
            {selectedDocument ? (
              <div className="list-stack">
                <article className="list-card">
                  <strong>{selectedDocument.title}</strong>
                  <p>来源类型：{selectedDocument.source_type}</p>
                  <span>
                    {selectedDocument.tags?.length ? `标签：${joinTags(selectedDocument.tags)}` : "当前暂无标签"}
                  </span>
                </article>
                <article className="list-card">
                  <strong>当前用途</strong>
                  <p>该文档将参与知识检索、问答引用和后续分析过程，是 RAG 链路的重要输入。</p>
                  <span>后续可以继续补充 chunk 预览与原文定位。</span>
                </article>
              </div>
            ) : (
              <p className="surface__description">选择左侧一篇文档后，这里会展示它的详情与用途说明。</p>
            )}
          </section>
        </section>

        <aside className="knowledge-sidepanel">
          <section className="surface surface--padded">
            <h3>执行检索</h3>
            <form className="form-grid" onSubmit={handleSubmit}>
              <label className="field">
                <span>检索问题</span>
                <input onChange={(event) => setQuery(event.target.value)} type="text" value={query} />
              </label>

              <label className="field">
                <span>Top K</span>
                <input
                  min={1}
                  onChange={(event) => setTopK(Number(event.target.value) || 1)}
                  type="number"
                  value={topK}
                />
              </label>

              {error ? <p className="form-error">{error}</p> : null}

              <button className="button" disabled={isSearching} type="submit">
                {isSearching ? "检索中..." : "开始检索"}
              </button>
            </form>
          </section>

          <section className="surface surface--padded">
            <h3>检索结果</h3>
            <div className="list-stack">
              {results.length ? (
                results.map((item) => (
                  <article className="list-card list-card--rich" key={item.chunk_id}>
                    <div className="list-card__header">
                      <strong>{item.document_title}</strong>
                      <span>{item.score.toFixed(2)}</span>
                    </div>
                    <p>{item.content}</p>
                    <code>{item.origin_path}</code>
                  </article>
                ))
              ) : (
                <p className="surface__description">
                  这里会展示召回分数、来源路径和分块正文，便于你判断知识库是否真正命中。
                </p>
              )}
            </div>
          </section>
        </aside>
      </div>
    </section>
  );
}
