import { API_URLS } from "@/lib/constants";
import type { ShortenRequest, ShortenResponse } from "@/types/shortener";
import { request } from "./client";

/** Sends a long URL to the shortener API and returns the generated short URL. */
export function shortenUrl(longUrl: string): Promise<ShortenResponse> {
  return request<ShortenResponse>(API_URLS.SHORTENER, "/api/v1/shorten", {
    method: "POST",
    body: { long_url: longUrl } satisfies ShortenRequest,
  });
}
