import { CitationList } from "@/components/chat/CitationList";
import type { ChatMessage } from "@/types/domain";
import { formatTimestamp } from "@/utils/format";

type MessageBubbleProps = {
  message: ChatMessage;
};

export function MessageBubble({ message }: MessageBubbleProps) {
  const roleLabel =
    message.role === "assistant"
      ? "学习助手"
      : message.role === "user"
        ? "我"
        : "系统";

  return (
    <article className={`bubble bubble--${message.role}`}>
      <div className="bubble__header">
        <span className="bubble__role">{roleLabel}</span>
        <time dateTime={message.createdAt}>{formatTimestamp(message.createdAt)}</time>
      </div>
      <p className="bubble__content">{message.content}</p>

      {message.steps?.length ? (
        <div className="bubble__steps">
          <p className="bubble__meta-label">推理过程摘录</p>
          <ul>
            {message.steps.map((step) => (
              <li key={`${step.tool}-${step.observation}`}>
                <strong>{step.tool}</strong>
                <span>{step.observation}</span>
              </li>
            ))}
          </ul>
        </div>
      ) : null}

      <CitationList citations={message.citations ?? []} />
    </article>
  );
}
