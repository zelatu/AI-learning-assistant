import { useState } from "react";
import { Navigate, useNavigate } from "react-router-dom";
import { usePageTitle } from "@/hooks/usePageTitle";
import { useSession } from "@/hooks/useSession";
import { apiClient } from "@/services/api";

export function LoginPage() {
  const navigate = useNavigate();
  const { isAuthenticated, setSession } = useSession();
  const [username, setUsername] = useState("gujiahao");
  const [password, setPassword] = useState("123456");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  usePageTitle("登录");

  if (isAuthenticated) {
    return <Navigate to="/dashboard" replace />;
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsSubmitting(true);
    setError(null);

    try {
      const response = await apiClient.login({ username, password });
      setSession(response.token, response.user);
      navigate("/dashboard", { replace: true });
    } catch (submitError) {
      setError(
        submitError instanceof Error ? submitError.message : "当前无法完成登录，请稍后再试。"
      );
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <div className="auth-shell">
      <section className="auth-shell__hero">
        <p className="auth-shell__eyebrow">学习工作台</p>
        <h1>把你的训练营项目，变成一套能真正演示的 AI 学习产品。</h1>
        <p className="auth-shell__description">
          这里不是简单的聊天页，而是一套围绕学习目标构建的智能工作区。你可以在同一个界面里完成问答、资料检索、计划生成和学习画像维护。
        </p>
        <div className="auth-shell__highlights">
          <div className="highlight-card">
            <strong>多种智能模式</strong>
            <span>统一接入问答、分析和规划三条核心能力链路。</span>
          </div>
          <div className="highlight-card">
            <strong>学习画像驱动</strong>
            <span>把当前阶段、优势和薄弱点交给系统，回答会更贴近真实需求。</span>
          </div>
          <div className="highlight-card">
            <strong>支持本地联调</strong>
            <span>前端、网关、微服务和模型链路都能在本地逐步验证与演示。</span>
          </div>
        </div>
      </section>

      <section className="auth-panel">
        <div className="auth-panel__header">
          <p className="page-header__eyebrow">登录入口</p>
          <h2>进入 AI 学习助手</h2>
          <p className="page-header__description">
            已预置演示账号。需要联调真实后端时，把 `VITE_API_MOCK=false` 打开即可切到网关接口。
          </p>
        </div>

        <form className="form-grid" onSubmit={handleSubmit}>
          <label className="field">
            <span>用户名</span>
            <input
              autoComplete="username"
              onChange={(event) => setUsername(event.target.value)}
              placeholder="请输入用户名"
              type="text"
              value={username}
            />
          </label>

          <label className="field">
            <span>密码</span>
            <input
              autoComplete="current-password"
              onChange={(event) => setPassword(event.target.value)}
              placeholder="请输入密码"
              type="password"
              value={password}
            />
          </label>

          {error ? <p className="form-error">{error}</p> : null}

          <button className="button" disabled={isSubmitting} type="submit">
            {isSubmitting ? "登录中..." : "开始使用"}
          </button>
        </form>
      </section>
    </div>
  );
}
