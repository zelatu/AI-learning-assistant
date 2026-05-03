import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { login } from "../services/auth";
import { authStore } from "../store/authStore";

export function LoginPage() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("gujiahao");
  const [password, setPassword] = useState("123456");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    setError(null);

    try {
      const result = await login({ username, password });
      authStore.setAuth(result);
      navigate("/");
    } catch (submitError) {
      const message =
        submitError instanceof Error ? submitError.message : "登录失败，请稍后再试。";
      setError(message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <span className="page-header__eyebrow">AI Learning Assistant</span>
        <h1>登录训练营助教</h1>
        <p>先用一个干净的登录入口承接后续的 RAG、分析和计划功能。</p>
        <form className="auth-form" onSubmit={handleSubmit}>
          <label>
            <span>用户名</span>
            <input value={username} onChange={(event) => setUsername(event.target.value)} />
          </label>
          <label>
            <span>密码</span>
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          </label>
          {error ? <div className="error-banner">{error}</div> : null}
          <button className="primary-button" disabled={loading} type="submit">
            {loading ? "登录中..." : "进入系统"}
          </button>
        </form>
      </div>
    </div>
  );
}

