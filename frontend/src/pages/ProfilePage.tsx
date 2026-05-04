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

  usePageTitle("Profile");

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
      setFeedback("Profile saved.");
    } catch (submitError) {
      setFeedback(
        submitError instanceof Error ? submitError.message : "Unable to save profile right now."
      );
    } finally {
      setIsSaving(false);
    }
  }

  return (
    <section className="page-stack">
      <PageHeader
        eyebrow="Learner profile"
        title="Keep the assistant grounded in the learner"
        description="The profile contract is typed end-to-end so backend work can plug in without reshaping the UI."
      />

      <div className="stats-grid">
        <StatCard label="Strengths" value={String(profile.strengths.length)} detail="Use these to tune suggestions and avoid redundant review." />
        <StatCard label="Weak topics" value={String(profile.weak_topics.length)} detail="These can become retrieval filters, plan constraints, or prompt hints." />
        <StatCard label="Target" value={profile.target || "Unset"} detail={isLoading ? "Loading profile from the gateway." : "A concise goal helps planning and triage pages stay aligned."} />
      </div>

      <section className="surface surface--padded">
        <form className="form-grid" onSubmit={handleSubmit}>
          <label className="field">
            <span>Current stage</span>
            <input
              onChange={(event) =>
                setProfile((current) => ({ ...current, current_stage: event.target.value }))
              }
              type="text"
              value={profile.current_stage}
            />
          </label>

          <label className="field">
            <span>Strengths</span>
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
            <span>Weak topics</span>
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
            <span>Target</span>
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
            {isSaving ? "Saving..." : "Save profile"}
          </button>
        </form>
      </section>
    </section>
  );
}
