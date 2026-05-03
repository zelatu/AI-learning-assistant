import { startTransition, useState } from "react";
import { MessageBubble } from "@/components/chat/MessageBubble";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { ChatMode } from "@/types/api";
import type { ChatMessage } from "@/types/domain";

const starterMessage: ChatMessage = {
  id: "assistant-welcome",
  role: "assistant",
  content:
    "Ask for course help, retrieval-backed answers, or a study sprint. The shell is ready for both mock and real API traffic.",
  createdAt: new Date().toISOString()
};

export function ChatPage() {
  const [messages, setMessages] = useState<ChatMessage[]>([starterMessage]);
  const [mode, setMode] = useState<ChatMode>("qa");
  const [prompt, setPrompt] = useState("");
  const [conversationId, setConversationId] = useState<string | undefined>();
  const [isSending, setIsSending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  usePageTitle("Chat");

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const content = prompt.trim();

    if (!content) {
      return;
    }

    const userMessage: ChatMessage = {
      id: crypto.randomUUID(),
      role: "user",
      content,
      mode,
      createdAt: new Date().toISOString()
    };

    setPrompt("");
    setError(null);
    setIsSending(true);
    setMessages((current) => [...current, userMessage]);

    try {
      const response = await apiClient.sendChat({
        mode,
        message: content,
        conversation_id: conversationId,
        stream: false
      });

      setConversationId(response.conversation_id);
      startTransition(() => {
        setMessages((current) => [
          ...current,
          {
            id: crypto.randomUUID(),
            role: "assistant",
            mode: response.mode,
            content: response.answer,
            citations: response.citations,
            steps: response.steps,
            createdAt: new Date().toISOString()
          }
        ]);
      });
    } catch (sendError) {
      setError(sendError instanceof Error ? sendError.message : "Unable to send message.");
    } finally {
      setIsSending(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="Assistant workspace"
        title="Chat with study context in view"
        description="Drive the core interaction loop with a mode selector, visible citations, and space for tool-step traces."
      />

      <div className="stats-grid">
        <StatCard label="Active mode" value={mode.toUpperCase()} detail="Switch between answer, analysis, and planning flows." />
        <StatCard label="Messages" value={String(messages.length)} detail="State lives locally for now and can move to persisted history later." />
        <StatCard label="Transport" value={import.meta.env.VITE_API_MOCK === "false" ? "HTTP" : "Mock"} detail="The typed API client already targets the gateway contract." />
      </div>

      <div className="content-grid content-grid--chat">
        <section className="surface surface--padded">
          <div className="chat-thread">
            {messages.map((message) => (
              <MessageBubble key={message.id} message={message} />
            ))}
          </div>

          <form className="composer" onSubmit={handleSubmit}>
            <label className="field">
              <span>Mode</span>
              <select onChange={(event) => setMode(event.target.value as ChatMode)} value={mode}>
                <option value="qa">QA</option>
                <option value="react">ReAct</option>
                <option value="plan">Plan</option>
              </select>
            </label>

            <label className="field field--grow">
              <span>Prompt</span>
              <textarea
                onChange={(event) => setPrompt(event.target.value)}
                placeholder="Ask about a concept, a backlog item, or a study plan."
                rows={4}
                value={prompt}
              />
            </label>

            <button className="button" disabled={isSending} type="submit">
              {isSending ? "Sending..." : "Send"}
            </button>
          </form>

          {error ? <p className="form-error">{error}</p> : null}
        </section>

        <aside className="surface surface--padded">
          <h3>Implementation notes</h3>
          <ul className="feature-list">
            <li>Response cards already understand citations and agent steps.</li>
            <li>The service contract matches `/api/chat` from the design docs.</li>
            <li>Streaming can slot into the same page once the gateway exposes SSE.</li>
          </ul>
        </aside>
      </div>
    </section>
  );
}
