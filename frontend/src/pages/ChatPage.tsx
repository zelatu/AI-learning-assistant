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
    "你好，我是你的 AI 学习助手。你可以直接提问课程知识、让我分析学习卡点，或者把一个阶段目标交给我，我会生成分天执行计划。",
  createdAt: new Date().toISOString()
};

export function ChatPage() {
  const [messages, setMessages] = useState<ChatMessage[]>([starterMessage]);
  const [mode, setMode] = useState<ChatMode>("qa");
  const [prompt, setPrompt] = useState("");
  const [conversationId, setConversationId] = useState<string | undefined>();
  const [isSending, setIsSending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  usePageTitle("智能对话");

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
      const response =
        mode === "qa"
          ? await apiClient.sendChat({
              mode,
              message: content,
              conversation_id: conversationId,
              stream: false
            })
          : mode === "react"
            ? await apiClient.analyzeLearning({
                question: content
              })
            : await apiClient.generatePlan({
                goal: content,
                duration_days: 7
              });

      if ("conversation_id" in response) {
        setConversationId(response.conversation_id);
      }

      startTransition(() => {
        setMessages((current) => [
          ...current,
          "conversation_id" in response
            ? {
                id: crypto.randomUUID(),
                role: "assistant",
                mode: response.mode,
                content: response.answer,
                citations: response.citations,
                createdAt: new Date().toISOString()
              }
            : "steps" in response
              ? {
                  id: crypto.randomUUID(),
                  role: "assistant",
                  mode: response.mode,
                  content: response.answer,
                  steps: response.steps,
                  createdAt: new Date().toISOString()
                }
              : {
                  id: crypto.randomUUID(),
                  role: "assistant",
                  mode: "plan",
                  content: response.summary,
                  steps: response.items.map((item) => ({
                    tool: `day_${item.day}`,
                    observation: `${item.title}: ${item.tasks.join(" | ")}`
                  })),
                  createdAt: new Date().toISOString()
                }
        ]);
      });
    } catch (sendError) {
      setError(sendError instanceof Error ? sendError.message : "发送失败，请稍后重试。");
    } finally {
      setIsSending(false);
    }
  }

  const modeLabel =
    mode === "qa" ? "知识问答" : mode === "react" ? "学习分析" : "计划生成";

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="核心对话区"
        title="用一段对话串起问答、分析和学习规划"
        description="这是一块更接近真实产品的主工作台。你可以随时切换模式，让系统基于知识库、用户画像和大模型能力完成不同任务。"
      />

      <div className="stats-grid">
        <StatCard label="当前模式" value={modeLabel} detail="问答、分析、规划三种能力共用同一个对话体验。" />
        <StatCard label="会话消息" value={String(messages.length)} detail="当前消息已接入页面状态，后续可以进一步接历史持久化。" />
        <StatCard label="请求通道" value={import.meta.env.VITE_API_MOCK === "false" ? "真实接口" : "Mock 演示"} detail="问答走 /api/chat，分析走 /api/analyze，规划走 /api/plan。" />
      </div>

      <div className="assistant-workspace">
        <section className="surface surface--padded surface--chat">
          <div className="assistant-workspace__hero">
            <div>
              <p className="assistant-workspace__eyebrow">当前已选择</p>
              <h3>{modeLabel}</h3>
              <p className="surface__description">
                {mode === "qa"
                  ? "适合直接提问知识点、方案取舍或实现细节，系统会尽量返回引用信息。"
                  : mode === "react"
                    ? "适合分析你现在的阻塞点、学习策略或架构决策，并展示关键中间步骤。"
                    : "适合把一个阶段目标拆成几天的执行计划，便于你直接照着推进。"}
              </p>
            </div>
            <div className="assistant-workspace__chips">
              <button className={`chip ${mode === "qa" ? "chip--active" : ""}`} onClick={() => setMode("qa")} type="button">
                知识问答
              </button>
              <button className={`chip ${mode === "react" ? "chip--active" : ""}`} onClick={() => setMode("react")} type="button">
                学习分析
              </button>
              <button className={`chip ${mode === "plan" ? "chip--active" : ""}`} onClick={() => setMode("plan")} type="button">
                计划生成
              </button>
            </div>
          </div>

          <div className="chat-thread">
            {messages.map((message) => (
              <MessageBubble key={message.id} message={message} />
            ))}
          </div>

          <form className="composer" onSubmit={handleSubmit}>
            <label className="field">
              <span>任务模式</span>
              <select onChange={(event) => setMode(event.target.value as ChatMode)} value={mode}>
                <option value="qa">知识问答</option>
                <option value="react">学习分析</option>
                <option value="plan">计划生成</option>
              </select>
            </label>

            <label className="field field--grow">
              <span>输入内容</span>
              <textarea
                onChange={(event) => setPrompt(event.target.value)}
                placeholder={
                  mode === "qa"
                    ? "例如：RAG 和 gRPC 在这个项目里分别解决什么问题？"
                    : mode === "react"
                      ? "例如：我现在后端接口都通了，但不知道该先打磨哪一块，帮我分析一下。"
                      : "例如：我想在 7 天内完成训练营加分项目的可演示版本。"
                }
                rows={4}
                value={prompt}
              />
            </label>

            <button className="button" disabled={isSending} type="submit">
              {isSending ? "生成中..." : "发送给助手"}
            </button>
          </form>

          {error ? <p className="form-error">{error}</p> : null}
        </section>

        <aside className="assistant-sidepanel">
          <section className="surface surface--padded">
            <h3>推荐提问方式</h3>
            <ul className="feature-list">
              <li>问答模式适合知识解释、技术选型和代码实现问题。</li>
              <li>分析模式适合复盘当前瓶颈、拆解卡点和给出取舍建议。</li>
              <li>规划模式适合把目标拆成按天推进的执行方案。</li>
            </ul>
          </section>

          <section className="surface surface--padded">
            <h3>体验亮点</h3>
            <div className="list-stack">
              <article className="list-card">
                <strong>引用可见</strong>
                <p>问答结果会展示知识库引用，方便追溯来源。</p>
              </article>
              <article className="list-card">
                <strong>过程可见</strong>
                <p>分析链路会暴露关键步骤，便于做教学和演示。</p>
              </article>
              <article className="list-card">
                <strong>计划可执行</strong>
                <p>规划结果直接转换为每天的任务块，适合继续落地。</p>
              </article>
            </div>
          </section>
        </aside>
      </div>
    </section>
  );
}
