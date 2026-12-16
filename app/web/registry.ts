// Module registry: the shell builds nav + routes from this list.
// Each entry mirrors its backend prefix: /{key}/... pages call
// /{key}/v1/... APIs on :8080. Single-organization scope only;
// nothing here selects or branches on an organization.
export interface IroveeModule {
  key: string;
  title: string;
}

export const IROVEE_MODULES: IroveeModule[] = [
  { key: "notification", title: "Notification" },
];

export const IROVEE_API_BASE =
  process.env.IROVEE_API_BASE_URL ?? "http://localhost:8080";

export function moduleApiUrl(moduleKey: string, path: string): string {
  const clean = path.startsWith("/") ? path : `/${path}`;
  return `${IROVEE_API_BASE}/${moduleKey}/v1${clean}`;
}

export function modulePagePath(moduleKey: string, path = "/"): string {
  const clean = path.startsWith("/") ? path : `/${path}`;
  return `/${moduleKey}${clean === "/" ? "" : clean}`;
}
