export const POLL_INTERVAL_MS = 10_000;

export const ROUTES = {
  HOME: "/",
  DASHBOARD: "/dashboard",
  DETAIL: "/analytics/:shortCode",
} as const;

export const API_URLS = {
  ANALYTICS: (import.meta.env.VITE_ANALYTICS_API_URL ?? "http://localhost:8081").replace(/\/$/, ""),
  SHORTENER: (import.meta.env.VITE_SHORTENER_API_URL ?? "http://localhost:8080").replace(/\/$/, ""),
} as const;
