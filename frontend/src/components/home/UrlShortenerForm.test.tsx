import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { describe, expect, it, vi, beforeEach } from "vitest";
import { MemoryRouter } from "react-router-dom";
import UrlShortenerForm from "./UrlShortenerForm";

const mockShorten = vi.fn();
const mockReset = vi.fn();

vi.mock("@/hooks/useShortenUrl", () => ({
  useShortenUrl: () => ({
    data: null,
    isLoading: false,
    error: null,
    shorten: mockShorten,
    reset: mockReset,
  }),
}));

describe("UrlShortenerForm", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders the form with input and button", () => {
    render(
      <MemoryRouter>
        <UrlShortenerForm />
      </MemoryRouter>
    );

    expect(screen.getByPlaceholderText("Paste your long URL here...")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Shrink It" })).toBeInTheDocument();
  });

  it("calls shorten when form is submitted", async () => {
    mockShorten.mockResolvedValueOnce({ short_url: "http://localhost:8080/abc", id: "1", short_code: "abc" });

    render(
      <MemoryRouter>
        <UrlShortenerForm />
      </MemoryRouter>
    );

    const input = screen.getByPlaceholderText("Paste your long URL here...");
    fireEvent.change(input, { target: { value: "https://example.com" } });

    const button = screen.getByRole("button", { name: "Shrink It" });
    fireEvent.click(button);

    await waitFor(() => {
      expect(mockShorten).toHaveBeenCalledWith("https://example.com");
    });
  });

  it("disables button when input is empty", () => {
    render(
      <MemoryRouter>
        <UrlShortenerForm />
      </MemoryRouter>
    );

    const button = screen.getByRole("button", { name: "Shrink It" });
    expect(button).toBeDisabled();
  });
});
