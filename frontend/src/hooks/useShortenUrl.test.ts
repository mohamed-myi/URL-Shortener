import { renderHook, act } from "@testing-library/react";
import { describe, expect, it, vi, beforeEach } from "vitest";
import { useShortenUrl } from "./useShortenUrl";

const mockShortenUrl = vi.fn();

vi.mock("@/api/shortenerApi", () => ({
  shortenUrl: (...args: unknown[]) => mockShortenUrl(...args),
}));

describe("useShortenUrl", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("returns initial state", () => {
    const { result } = renderHook(() => useShortenUrl());
    expect(result.current.data).toBeNull();
    expect(result.current.isLoading).toBe(false);
    expect(result.current.error).toBeNull();
  });

  it("shortens a URL successfully", async () => {
    const mockResponse = { short_url: "http://localhost:8080/abc123", id: "1", short_code: "abc123" };
    mockShortenUrl.mockResolvedValueOnce(mockResponse);

    const { result } = renderHook(() => useShortenUrl());

    await act(async () => {
      const res = await result.current.shorten("https://example.com");
      expect(res).toEqual(mockResponse);
    });

    expect(result.current.data).toEqual(mockResponse);
    expect(result.current.isLoading).toBe(false);
    expect(result.current.error).toBeNull();
  });

  it("handles errors", async () => {
    mockShortenUrl.mockRejectedValueOnce(new Error("Network error"));

    const { result } = renderHook(() => useShortenUrl());

    await act(async () => {
      const res = await result.current.shorten("https://example.com");
      expect(res).toBeNull();
    });

    expect(result.current.data).toBeNull();
    expect(result.current.error).toBe("Network error");
  });

  it("resets state", async () => {
    const mockResponse = { short_url: "http://localhost:8080/abc123", id: "1", short_code: "abc123" };
    mockShortenUrl.mockResolvedValueOnce(mockResponse);

    const { result } = renderHook(() => useShortenUrl());

    await act(async () => {
      await result.current.shorten("https://example.com");
    });

    expect(result.current.data).not.toBeNull();

    act(() => {
      result.current.reset();
    });

    expect(result.current.data).toBeNull();
    expect(result.current.error).toBeNull();
  });
});
