import { API_URLS } from "@/lib/constants";
import type { DetailResponse, SummaryResponse } from "@/types/analytics";
import { request } from "./client";

/** Fetches aggregated click data for all tracked short codes, optionally
 *  filtered by time period (24h, 7d, or all). */
export function fetchSummary(period?: string, signal?: AbortSignal): Promise<SummaryResponse> {
  const query = period && period !== "all" ? `?period=${encodeURIComponent(period)}` : "";
  return request<SummaryResponse>(API_URLS.ANALYTICS, `/api/v1/analytics/summary${query}`, { signal });
}

/** Fetches per-short-code analytics: time series, geo, and referrer breakdowns. */
export function fetchDetail(shortCode: string, signal?: AbortSignal): Promise<DetailResponse> {
  return request<DetailResponse>(API_URLS.ANALYTICS, `/api/v1/analytics/${encodeURIComponent(shortCode)}`, { signal });
}
