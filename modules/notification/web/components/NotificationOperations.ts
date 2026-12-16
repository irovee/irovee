import { NotificationApi } from "../lib/api";

export async function NotificationOperations() {
  const [providers, jobs] = await Promise.all([
    NotificationApi.providers().catch(() => ({ items: [] })),
    NotificationApi.sendJobs().catch(() => ({ items: [] })),
  ]);
  const ready = (providers.items ?? []).filter((p) => p.enabled).length;
  const pending = (jobs.items ?? []).filter((j) => j.status === "pending").length;
  return { readyProviders: ready, pendingJobs: pending };
}
