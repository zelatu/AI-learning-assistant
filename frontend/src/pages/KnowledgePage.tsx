import { startTransition, useEffect, useState } from "react";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { KnowledgeDocument, KnowledgeSearchResult } from "@/types/api";
import { joinTags, splitTags } from "@/utils/format";

export function KnowledgePage() {
  const [query, setQuery] = useState("grpc service boundaries");
  const [topK, setTopK] = useState(5);
  const [title, setTitle] = useState("RAG MVP checklist");
  const [sourceType, setSourceType] = useState("markdown");
  const [content, setContent] = useState("# gRPC and RAG\n\nPrefer RAG for visible demo value, then harden the gRPC chain.");
  const [originPath, setOriginPath] = useState("docs/rag-mvp-checklist.md");
  const [tagsInput, setTagsInput] = useState("rag, grpc, demo");
  const [documents, setDocuments] = useState<KnowledgeDocument[]>([]);
  const [results, setResults] = useState<KnowledgeSearchResult[]>([]);
  const [isImporting, setIsImporting] = useState(false);
  const [isSearching, setIsSearching] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  usePageTitle("Knowledge");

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
      setError(submitError instanceof Error ? submitError.message : "Unable to search knowledge.");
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
      setFeedback(`Imported document ${response.document_id}.`);
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Unable to import knowledge.");
    } finally {
      setIsImporting(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="Knowledge retrieval"
        title="Inspect what the assistant can cite"
        description="Use this workspace to test document ingestion output, retrieval quality, and future filters."
      />

      <div className="stats-grid">
        <StatCard label="Indexed docs" value={String(documents.length)} detail="Document inventory can later come from import and sync jobs." />
        <StatCard label="Top K" value={String(topK)} detail="Search depth is already wired into the request payload." />
        <StatCard label="Search mode" value="Direct" detail="Useful for retrieval debugging before responses are stitched into chat." />
      </div>

      <div className="content-grid">
        <section className="surface surface--padded">
          <h3>Import document</h3>
          <form className="form-grid" onSubmit={handleImport}>
            <label className="field">
              <span>Title</span>
              <input onChange={(event) => setTitle(event.target.value)} type="text" value={title} />
            </label>

            <label className="field">
              <span>Source type</span>
              <input onChange={(event) => setSourceType(event.target.value)} type="text" value={sourceType} />
            </label>

            <label className="field">
              <span>Origin path</span>
              <input onChange={(event) => setOriginPath(event.target.value)} type="text" value={originPath} />
            </label>

            <label className="field">
              <span>Tags</span>
              <input onChange={(event) => setTagsInput(event.target.value)} type="text" value={tagsInput} />
            </label>

            <label className="field">
              <span>Content</span>
              <textarea onChange={(event) => setContent(event.target.value)} rows={8} value={content} />
            </label>

            {feedback ? <p className="form-success">{feedback}</p> : null}

            <button className="button" disabled={isImporting} type="submit">
              {isImporting ? "Importing..." : "Import document"}
            </button>
          </form>
        </section>

        <section className="surface surface--padded">
          <h3>Run retrieval</h3>
          <form className="form-grid" onSubmit={handleSubmit}>
            <label className="field">
              <span>Query</span>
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
              {isSearching ? "Searching..." : "Run search"}
            </button>
          </form>
        </section>

        <section className="surface surface--padded">
          <h3>Search results</h3>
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
                Search results will appear here with score, source path, and chunk content.
              </p>
            )}
          </div>
        </section>

        <section className="surface surface--padded">
          <h3>Document catalog</h3>
          <div className="list-stack">
            {documents.map((document) => (
              <article className="list-card" key={document.document_id}>
                <strong>{document.title}</strong>
                <span>{document.source_type}</span>
                {document.tags?.length ? <code>{joinTags(document.tags)}</code> : null}
              </article>
            ))}
          </div>
        </section>
      </div>
    </section>
  );
}
