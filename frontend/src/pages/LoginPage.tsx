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

  usePageTitle("Login");

  if (isAuthenticated) {
    return <Navigate to="/chat" replace />;
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsSubmitting(true);
    setError(null);

    try {
      const response = await apiClient.login({ username, password });
      setSession(response.token, response.user);
      navigate("/chat", { replace: true });
    } catch (submitError) {
      setError(
        submitError instanceof Error ? submitError.message : "Unable to sign in right now."
      );
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <div className="auth-shell">
      <section className="auth-shell__hero">
        <p className="auth-shell__eyebrow">Frontend baseline</p>
        <h1>Build study momentum with a clear AI workspace.</h1>
        <p className="auth-shell__description">
          This starter app gives the project a clean React + TypeScript foundation with auth,
          routed workspaces, typed services, and lightweight custom styling.
        </p>
        <div className="auth-shell__highlights">
          <div className="highlight-card">
            <strong>Chat modes</strong>
            <span>QA, ReAct, and planning views share one typed API layer.</span>
          </div>
          <div className="highlight-card">
            <strong>Profile aware</strong>
            <span>Capture weak spots, goals, and strengths before the backend lands.</span>
          </div>
          <div className="highlight-card">
            <strong>Mock ready</strong>
            <span>Default mock responses keep the frontend usable during parallel development.</span>
          </div>
        </div>
      </section>

      <section className="auth-panel">
        <div className="auth-panel__header">
          <p className="page-header__eyebrow">Sign in</p>
          <h2>Enter the learning workspace</h2>
          <p className="page-header__description">
            Demo credentials are prefilled. Swap the mock mode off later by setting
            `VITE_API_MOCK=false`.
          </p>
        </div>

        <form className="form-grid" onSubmit={handleSubmit}>
          <label className="field">
            <span>Username</span>
            <input
              autoComplete="username"
              onChange={(event) => setUsername(event.target.value)}
              placeholder="demo"
              type="text"
              value={username}
            />
          </label>

          <label className="field">
            <span>Password</span>
            <input
              autoComplete="current-password"
              onChange={(event) => setPassword(event.target.value)}
              placeholder="123456"
              type="password"
              value={password}
            />
          </label>

          {error ? <p className="form-error">{error}</p> : null}

          <button className="button" disabled={isSubmitting} type="submit">
            {isSubmitting ? "Signing in..." : "Start session"}
          </button>
        </form>
      </section>
    </div>
  );
}
