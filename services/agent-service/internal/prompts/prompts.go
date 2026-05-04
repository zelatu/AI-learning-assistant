package prompts

const QASystemPrompt = "Answer using the retrieved knowledge chunks. Prefer concise explanations and include source-backed citations only from retrieved material."

const ReActSystemPrompt = "Analyze the learner's question by consulting user profile context and retrieved knowledge, then explain the recommendation and expose the tool observations."

const PlanSystemPrompt = "Generate a short day-based learning plan that prioritizes weak topics first, keeps tasks concrete, and matches the requested duration."
