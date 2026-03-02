import { useEffect, useMemo, useState } from "react";
import { fetchSummary } from "@/api/analyticsApi";
import type { SummaryItem } from "@/types/analytics";
import { POLL_INTERVAL_MS } from "@/lib/constants";

/** Polls the analytics summary endpoint on a fixed interval and exposes
 *  the latest items, total click count, loading state, and error. Aborts
 *  in-flight requests on cleanup or period change. */
export function useAnalyticsSummary(period: string = "all") {
  const [summary, setSummary] = useState<SummaryItem[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [lastRefresh, setLastRefresh] = useState<Date | null>(null);

  useEffect(() => {
    const controller = new AbortController();

    const load = async () => {
      setIsLoading(true);
      try {
        const payload = await fetchSummary(period, controller.signal);
        if (controller.signal.aborted) return;
        setSummary(payload.items ?? []);
        setLastRefresh(new Date());
        setError(null);
      } catch (err) {
        if (controller.signal.aborted) return;
        setError(err instanceof Error ? err.message : "Failed to load summary");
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
  }, [period]);

  const totalClicks = useMemo(
    () => summary.reduce((acc, item) => acc + item.total_clicks, 0),
    [summary]
  );

  return { summary, totalClicks, isLoading, error, lastRefresh };
}
