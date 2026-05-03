import type { Citation } from "@/types/api";

type CitationListProps = {
  citations: Citation[];
};

export function CitationList({ citations }: CitationListProps) {
  if (!citations.length) {
    return null;
  }

  return (
    <div className="citation-list">
      <p className="bubble__meta-label">Citations</p>
      <ul>
        {citations.map((citation) => (
          <li key={`${citation.documentTitle}-${citation.originPath}`}>
            <strong>{citation.documentTitle}</strong>
            <span>{citation.snippet}</span>
            <code>{citation.originPath}</code>
          </li>
        ))}
      </ul>
    </div>
  );
}
