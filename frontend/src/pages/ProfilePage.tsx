import { useEffect, useState } from "react";
import { PageHeader } from "@/components/common/PageHeader";
import { StatCard } from "@/components/common/StatCard";
import { usePageTitle } from "@/hooks/usePageTitle";
import { apiClient } from "@/services/api";
import type { ProfileResponse } from "@/types/api";
import { joinTags, splitTags } from "@/utils/format";

const emptyProfile: ProfileResponse = {
  current_stage: "",
  strengths: [],
  weak_topics: [],
  target: ""
};

export function ProfilePage() {
  const [profile, setProfile] = useState<ProfileResponse>(emptyProfile);
  const [isSaving, setIsSaving] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [feedback, setFeedback] = useState<string | null>(null);

  usePageTitle("学习画像");

  useEffect(() => {
    let isMounted = true;

    apiClient
      .getProfile()
      .then((response) => {
        if (isMounted) {
          setProfile(response);
        }
      })
      .catch(() => {
        if (isMounted) {
          setProfile(emptyProfile);
        }
      })
      .finally(() => {
        if (isMounted) {
          setIsLoading(false);
        }
      });

    return () => {
      isMounted = false;
    };
  }, []);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsSaving(true);
    setFeedback(null);

    try {
      const response = await apiClient.updateProfile(profile);
      setProfile(response);
      setFeedback("学习画像已保存。");
    } catch (submitError) {
      setFeedback(
        submitError instanceof Error ? submitError.message : "当前无法保存学习画像，请稍后再试。"
      );
    } finally {
      setIsSaving(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="用户画像"
        title="让系统真正理解当前学习者是谁"
        description="学习画像决定了后续分析和规划是否贴近真实情况。你可以在这里维护当前阶段、优势、薄弱点和短期目标。"
      />

      <div className="stats-grid">
        <StatCard label="优势项" value={String(profile.strengths.length)} detail="这些信息可以帮助系统减少重复性建议。" />
        <StatCard label="薄弱点" value={String(profile.weak_topics.length)} detail="后续可进一步作为检索过滤、计划约束或提示条件。" />
        <StatCard label="阶段目标" value={profile.target || "未设置"} detail={isLoading ? "正在从网关加载画像信息。" : "目标越清晰，规划和分析结果越稳定。"} />
      </div>

      <div className="profile-layout">
        <section className="surface surface--padded">
          <h3>编辑学习画像</h3>
          <form className="form-grid" onSubmit={handleSubmit}>
            <label className="field">
              <span>当前阶段</span>
              <input
                onChange={(event) =>
                  setProfile((current) => ({ ...current, current_stage: event.target.value }))
                }
                type="text"
                value={profile.current_stage}
              />
            </label>

            <label className="field">
              <span>优势能力</span>
              <input
                onChange={(event) =>
                  setProfile((current) => ({
                    ...current,
                    strengths: splitTags(event.target.value)
                  }))
                }
                type="text"
                value={joinTags(profile.strengths)}
              />
            </label>

            <label className="field">
              <span>薄弱知识点</span>
              <input
                onChange={(event) =>
                  setProfile((current) => ({
                    ...current,
                    weak_topics: splitTags(event.target.value)
                  }))
                }
                type="text"
                value={joinTags(profile.weak_topics)}
              />
            </label>

            <label className="field">
              <span>短期目标</span>
              <textarea
                onChange={(event) =>
                  setProfile((current) => ({ ...current, target: event.target.value }))
                }
                rows={4}
                value={profile.target}
              />
            </label>

            {feedback ? <p className="form-success">{feedback}</p> : null}

            <button className="button" disabled={isSaving} type="submit">
              {isSaving ? "保存中..." : "保存画像"}
            </button>
          </form>
        </section>

        <aside className="profile-sidepanel">
          <section className="surface surface--padded">
            <h3>系统如何使用这些信息</h3>
            <ul className="feature-list">
              <li>优势能力会影响建议难度和默认假设。</li>
              <li>薄弱点会影响分析重点和计划安排。</li>
              <li>短期目标会直接影响规划与优先级判断。</li>
            </ul>
          </section>

          <section className="surface surface--padded">
            <h3>当前画像摘要</h3>
            <div className="list-stack">
              <article className="list-card">
                <strong>当前阶段</strong>
                <p>{profile.current_stage || "尚未填写当前阶段。"}</p>
              </article>
              <article className="list-card">
                <strong>短期目标</strong>
                <p>{profile.target || "尚未填写短期目标。"}</p>
              </article>
            </div>
          </section>
        </aside>
      </div>
    </section>
  );
}
