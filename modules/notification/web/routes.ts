// Notification module web: routes + nav for the irovee shell.
// Pages live at /notification/... and call :8080/notification/v1/...
// Display copy says "workspace", never naming an organization scope.
export interface WebRoute {
  path: string;
  title: string;
}

export const routes: WebRoute[] = [
  { path: "/", title: "Notification Operations" },
  { path: "/operations", title: "Notification Operations" },
];

export interface WebNavItem {
  label: string;
  href: string;
}

export const nav: WebNavItem[] = [
  { label: "Operations", href: "/notification/operations" },
  { label: "Providers", href: "/notification/operations#providers" },
  { label: "Send Jobs", href: "/notification/operations#send-jobs" },
];
