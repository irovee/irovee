// Scoped API client for one module. All calls go to
// :8080/{module}/v1/... with no organization headers or params.
const IROVEE_API_BASE =
  (globalThis as { process?: { env?: Record<string, string> } }).process
    ?.env?.IROVEE_API_BASE_URL ?? "http://localhost:8080";

export interface ListResponse<T> {
  items?: T[];
  total?: number;
}

async function request<T>(moduleKey: string, path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${IROVEE_API_BASE}/${moduleKey}/v1${path}`, {
    ...init,
    headers: { "content-type": "application/json", ...(init?.headers ?? {}) },
  });
  if (!res.ok) {
    throw new Error(`${moduleKey} ${path} failed: ${res.status}`);
  }
  return (await res.json()) as T;
}

export type NotificationProvider = {
  id?: string;
  name?: string;
  channel?: string;
  type?: string;
  enabled?: boolean;
};

export type SendJobRecord = {
  id?: string;
  status?: string;
  created_at?: string;
};

export const NotificationApi = {
  providers: () =>
    request<ListResponse<NotificationProvider>>("notification", "/providers"),
  sendJobs: () =>
    request<ListResponse<SendJobRecord>>("notification", "/send-jobs"),
};
