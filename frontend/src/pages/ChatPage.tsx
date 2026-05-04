import { startTransition, useState } from "react";
import { MessageBubble } from "@/components/chat/MessageBubble";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { AgentStep, ChatMode, Citation } from "@/types/api";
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
  const latestAssistantMessage = [...messages].reverse().find((message) => message.role === "assistant");
  const latestCitations: Citation[] = latestAssistantMessage?.citations ?? [];
  const latestSteps: AgentStep[] = latestAssistantMessage?.steps ?? [];
  const suggestedPrompts =
    mode === "qa"
      ? [
          "RAG 和 gRPC 在这个项目里的职责应该怎么区分？",
          "为什么训练营项目里要优先把知识库链路做通？",
          "前后端联调时最值得先验证的接口有哪些？"
        ]
      : mode === "react"
        ? [
            "我现在功能都通了，但产品感不够，应该先补哪一块？",
            "如果要做正式演示，现阶段最大的风险是什么？",
            "帮我分析一下目前项目结构还缺哪些正式化能力。"
          ]
        : [
            "帮我拆一个 7 天内完成正式 Demo 的计划。",
            "我想先做前端第一期重构，再补后端持久化，怎么安排？",
            "围绕训练营加分项目，给我一个 5 天冲刺方案。"
          ];

  const conversationItems = [
    {
      title: "正式产品化第一期",
      description: "围绕工作台、三栏对话页和统一壳层推进重构",
      active: true
    },
    {
      title: "知识库与 RAG 调试",
      description: "后续升级为资料管理后台和命中分析面板",
      active: false
    },
    {
      title: "后端持久化收口",
      description: "下一阶段推进 user-service MySQL 仓储接入",
      active: false
    }
  ];

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="核心工作区"
        title="把问答、分析和计划收束到同一个正式协作界面"
        description="这里是整个产品的主阵地。左侧管理会话，中间完成交互，右侧持续展示当前模式、引用资料和关键过程信息。"
      />

      <div className="stats-grid">
        <StatCard label="当前模式" value={modeLabel} detail="问答、分析、规划三种能力共用同一个对话体验。" />
        <StatCard label="会话消息" value={String(messages.length)} detail="当前消息已接入页面状态，后续可以进一步接历史持久化。" />
        <StatCard label="请求通道" value={import.meta.env.VITE_API_MOCK === "false" ? "真实接口" : "Mock 演示"} detail="问答走 /api/chat，分析走 /api/analyze，规划走 /api/plan。" />
      </div>

      <div className="chat-product-layout">
        <aside className="surface surface--padded conversation-rail">
          <div className="conversation-rail__header">
            <div>
              <p className="assistant-workspace__eyebrow">会话中心</p>
              <h3>当前会话</h3>
            </div>
            <button className="button button--ghost" type="button">
              新建会话
            </button>
          </div>

          <div className="conversation-rail__list">
            {conversationItems.map((item) => (
              <article
                className={`conversation-item ${item.active ? "conversation-item--active" : ""}`}
                key={item.title}
              >
                <strong>{item.title}</strong>
                <p>{item.description}</p>
              </article>
            ))}
          </div>

          <section className="conversation-rail__footer">
            <p className="assistant-workspace__eyebrow">本轮建议</p>
            <ul className="feature-list">
              <li>先通过主对话区验证产品主路径是否足够顺手。</li>
              <li>再把右侧上下文面板沉淀成复用组件。</li>
              <li>后续可接真实会话持久化与历史分组。</li>
            </ul>
          </section>
        </aside>

        <section className="surface surface--padded surface--chat">
          <div className="assistant-workspace__hero assistant-workspace__hero--compact">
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

          <div className="suggestion-row">
            {suggestedPrompts.map((item) => (
              <button className="suggestion-chip" key={item} onClick={() => setPrompt(item)} type="button">
                {item}
              </button>
            ))}
          </div>

          <div className="chat-thread chat-thread--product">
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

        <aside className="assistant-sidepanel assistant-sidepanel--product">
          <section className="surface surface--padded">
            <h3>模式说明</h3>
            <div className="list-stack">
              <article className="list-card">
                <strong>{modeLabel}</strong>
                <p>
                  {mode === "qa"
                    ? "偏向直接回答问题，并尽量附带引用内容，适合做知识解释与方案判断。"
                    : mode === "react"
                      ? "偏向拆解问题、分析卡点和组织思路，适合做决策支持与复盘。"
                      : "偏向把目标转成结构化执行方案，适合短冲刺和演示准备。"}
                </p>
              </article>
            </div>
          </section>

          <section className="surface surface--padded">
            <h3>本轮引用资料</h3>
            {latestCitations.length ? (
              <div className="list-stack">
                {latestCitations.map((citation) => (
                  <article className="list-card" key={`${citation.documentTitle}-${citation.originPath}`}>
                    <strong>{citation.documentTitle}</strong>
                    <p>{citation.snippet}</p>
                    <code>{citation.originPath}</code>
                  </article>
                ))}
              </div>
            ) : (
              <p className="surface__description">当前还没有引用资料。问答模式返回命中后，这里会展示来源内容。</p>
            )}
          </section>

          <section className="surface surface--padded">
            <h3>关键过程</h3>
            {latestSteps.length ? (
              <div className="list-stack">
                {latestSteps.map((step) => (
                  <article className="list-card" key={`${step.tool}-${step.observation}`}>
                    <strong>{step.tool}</strong>
                    <p>{step.observation}</p>
                  </article>
                ))}
              </div>
            ) : (
              <p className="surface__description">分析模式或计划模式产生结构化步骤后，这里会持续显示关键过程。</p>
            )}
          </section>

          <section className="surface surface--padded">
            <h3>提问建议</h3>
            <ul className="feature-list">
              <li>问答模式适合知识解释、技术取舍和实现细节问题。</li>
              <li>分析模式适合复盘当前瓶颈、拆解卡点和判断优先级。</li>
              <li>规划模式适合把阶段目标拆成按天执行的安排。</li>
            </ul>
          </section>
        </aside>
      </div>
    </section>
  );
}
