import type { ReactNode } from "react";

type ResultCardProps = {
  title: string;
  children: ReactNode;
};

export function ResultCard({ title, children }: ResultCardProps) {
  return (
    <section className="result-card">
      <div className="result-card__title">{title}</div>
      <div className="result-card__body">{children}</div>
    </section>
  );
}

