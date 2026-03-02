import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import FilterBar from "./FilterBar";

describe("FilterBar", () => {
  it("renders all filter tabs", () => {
    render(
      <FilterBar activeFilter="all" onFilterChange={vi.fn()} isLive={true} />
    );

    expect(screen.getByText("All Time")).toBeInTheDocument();
    expect(screen.getByText("24h")).toBeInTheDocument();
    expect(screen.getByText("7d")).toBeInTheDocument();
  });

  it("shows live status badge", () => {
    render(
      <FilterBar activeFilter="all" onFilterChange={vi.fn()} isLive={true} />
    );

    expect(screen.getByText("Live \u2014 polling")).toBeInTheDocument();
  });

  it("shows disconnected badge", () => {
    render(
      <FilterBar activeFilter="all" onFilterChange={vi.fn()} isLive={false} />
    );

    expect(screen.getByText("Disconnected")).toBeInTheDocument();
  });
});
