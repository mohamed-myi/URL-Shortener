import React from "react";
import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi, beforeEach } from "vitest";
import { MemoryRouter } from "react-router-dom";
import DashboardPage from "./DashboardPage";

const mockUseAnalyticsSummary = vi.fn();

vi.mock("@/hooks/useAnalyticsSummary", () => ({
  useAnalyticsSummary: (...args: unknown[]) => mockUseAnalyticsSummary(...args),
}));

vi.mock("framer-motion", () => {
  const makeMotionComponent = (tag: string) =>
    React.forwardRef(({ children, ...props }: any, ref: any) =>
      React.createElement(tag, { ...props, ref }, children)
    );

  return {
    motion: new Proxy(
      {},
      {
        get: (_target, prop: string) => makeMotionComponent(prop),
      }
    ),
    AnimatePresence: ({ children }: any) => <>{children}</>,
  };
});

describe("DashboardPage", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders loading skeleton initially", () => {
    mockUseAnalyticsSummary.mockReturnValue({
      summary: [],
      totalClicks: 0,
      isLoading: true,
      error: null,
    });

    const { container } = render(
      <MemoryRouter>
        <DashboardPage />
      </MemoryRouter>
    );

    // DashboardSkeleton renders Skeleton components which use data-slot="skeleton"
    const skeletons = container.querySelectorAll("[data-slot='skeleton']");
    expect(skeletons.length).toBeGreaterThan(0);

    // Should NOT render the main heading when loading
    expect(screen.queryByText("Analytics")).not.toBeInTheDocument();
  });

  it("renders dashboard with data", () => {
    const summaryData = [
      {
        short_code: "abc123",
        total_clicks: 42,
        last_update: "2026-02-22T10:00:00Z",
        referrer_counts: { "google.com": 20 },
      },
      {
        short_code: "xyz789",
        total_clicks: 18,
        last_update: "2026-02-22T09:00:00Z",
        referrer_counts: { "twitter.com": 10 },
      },
    ];

    mockUseAnalyticsSummary.mockReturnValue({
      summary: summaryData,
      totalClicks: 60,
      isLoading: false,
      error: null,
    });

    render(
      <MemoryRouter>
        <DashboardPage />
      </MemoryRouter>
    );

    // Main heading renders
    expect(screen.getByText("Analytics")).toBeInTheDocument();
    expect(
      screen.getByText("Monitor your links and track performance in real time.")
    ).toBeInTheDocument();

    // KPI grid renders — labels from KpiCard
    expect(screen.getByText("Tracked Links")).toBeInTheDocument();
    // "Total Clicks" appears in both the KPI card and the data table header
    expect(screen.getAllByText("Total Clicks").length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText("Top Performer")).toBeInTheDocument();
    expect(screen.getByText("Last Activity")).toBeInTheDocument();

    // SummaryDataTable renders short codes (abc123 also appears as Top Performer in KPI)
    expect(screen.getAllByText("abc123").length).toBeGreaterThanOrEqual(1);
    expect(screen.getAllByText("xyz789").length).toBeGreaterThanOrEqual(1);

    // FilterBar tabs render
    expect(screen.getByText("All Time")).toBeInTheDocument();
    expect(screen.getByText("24h")).toBeInTheDocument();
    expect(screen.getByText("7d")).toBeInTheDocument();
  });

  it("displays error banner on error", () => {
    mockUseAnalyticsSummary.mockReturnValue({
      summary: [],
      totalClicks: 0,
      isLoading: false,
      error: "Failed to fetch analytics",
    });

    render(
      <MemoryRouter>
        <DashboardPage />
      </MemoryRouter>
    );

    const alert = screen.getByRole("alert");
    expect(alert).toBeInTheDocument();
    expect(alert).toHaveTextContent("Failed to fetch analytics");
  });
});
