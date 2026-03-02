import { useEffect, useState } from "react";
import { fetchDetail } from "@/api/analyticsApi";
import type { DetailResponse } from "@/types/analytics";
import { POLL_INTERVAL_MS } from "@/lib/constants";

/** Polls the detail analytics endpoint for a specific short code on a fixed
 *  interval. Returns null when no short code is provided. Aborts in-flight
 *  requests on cleanup or short code change. */
export function useAnalyticsDetail(shortCode: string | undefined) {
  const [detail, setDetail] = useState<DetailResponse | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!shortCode) {
      setDetail(null);
      return;
    }

    const controller = new AbortController();

    const load = async () => {
      setIsLoading(true);
      try {
        const payload = await fetchDetail(shortCode, controller.signal);
        if (controller.signal.aborted) return;
        setDetail(payload);
        setError(null);
      } catch (err) {
        if (controller.signal.aborted) return;
        setError(err instanceof Error ? err.message : "Failed to load detail");
      } finally {
        if (!controller.signal.aborted) setIsLoading(false);
      }
    };

    void load();
    const interval = setInterval(load, POLL_INTERVAL_MS);
    return () => {
      controller.abort();
      clearInterval(interval);
    };
  }, [shortCode]);

  return { detail, isLoading, error };
}
