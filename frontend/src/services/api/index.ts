import { HttpApiClient } from "@/services/api/client";
import { mockApiClient } from "@/services/api/mock";

export * from "@/services/api/client";

const shouldUseMock = import.meta.env.VITE_API_MOCK !== "false";

export const apiClient = shouldUseMock ? mockApiClient : new HttpApiClient("/api");
