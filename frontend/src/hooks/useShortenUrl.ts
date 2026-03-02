import { useState } from "react";
import { shortenUrl } from "@/api/shortenerApi";
import type { ShortenResponse } from "@/types/shortener";

/** Manages the shorten request lifecycle: loading, success data, and error
 *  state. Exposes a shorten function and a reset to clear previous results. */
export function useShortenUrl() {
  const [data, setData] = useState<ShortenResponse | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const shorten = async (longUrl: string) => {
    setIsLoading(true);
    setError(null);
    setData(null);
    try {
      const result = await shortenUrl(longUrl);
      setData(result);
      return result;
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to shorten URL";
      setError(message);
      return null;
    } finally {
      setIsLoading(false);
    }
  };

  const reset = () => {
    setData(null);
    setError(null);
  };

  return { data, isLoading, error, shorten, reset };
}
