import { renderHook, waitFor } from "@testing-library/react";
import { describe, expect, it, vi, beforeEach } from "vitest";
import { useAnalyticsSummary } from "./useAnalyticsSummary";

const mockFetchSummary = vi.fn();

vi.mock("@/api/analyticsApi", () => ({
  fetchSummary: (...args: unknown[]) => mockFetchSummary(...args),
}));

vi.mock("@/lib/constants", () => ({
  POLL_INTERVAL_MS: 600_000,
}));

describe("useAnalyticsSummary", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("returns initial loading state", () => {
    mockFetchSummary.mockReturnValue(new Promise(() => {}));

    const { result } = renderHook(() => useAnalyticsSummary());

    expect(result.current.summary).toEqual([]);
    expect(result.current.isLoading).toBe(true);
    expect(result.current.error).toBeNull();
    expect(result.current.lastRefresh).toBeNull();
  });

  it("fetches and returns summary data", async () => {
    const items = [
      {
        short_code: "abc",
        total_clicks: 10,
        last_update: "2026-02-22T10:00:00Z",
        referrer_counts: {},
      },
    ];
    mockFetchSummary.mockResolvedValue({ items });

    const { result } = renderHook(() => useAnalyticsSummary());

    await waitFor(() => {
      expect(result.current.isLoading).toBe(false);
    });

    expect(result.current.summary).toEqual(items);
    expect(result.current.error).toBeNull();
    expect(result.current.lastRefresh).toBeInstanceOf(Date);
  });

  it("computes totalClicks from summary items", async () => {
    const items = [
      {
        short_code: "a",
        total_clicks: 15,
        last_update: "2026-02-22T10:00:00Z",
        referrer_counts: {},
      },
      {
        short_code: "b",
        total_clicks: 25,
        last_update: "2026-02-22T11:00:00Z",
        referrer_counts: {},
      },
    ];
    mockFetchSummary.mockResolvedValue({ items });

    const { result } = renderHook(() => useAnalyticsSummary());

    await waitFor(() => {
      expect(result.current.isLoading).toBe(false);
    });

    expect(result.current.totalClicks).toBe(40);
  });

  it("passes period to fetchSummary", async () => {
    mockFetchSummary.mockResolvedValue({ items: [] });

    renderHook(() => useAnalyticsSummary("7d"));

    await waitFor(() => {
      expect(mockFetchSummary).toHaveBeenCalledWith("7d", expect.any(AbortSignal));
    });
  });
});
