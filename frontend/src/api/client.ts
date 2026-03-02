export interface RequestOptions {
  method?: "GET" | "POST";
  body?: unknown;
  signal?: AbortSignal;
}

/** Generic fetch wrapper that builds the URL from baseUrl + path, sets JSON
 *  headers, and throws on non-2xx responses. All API modules delegate here. */
export async function request<T>(baseUrl: string, path: string, options?: RequestOptions): Promise<T> {
  const { method = "GET", body, signal } = options ?? {};

  const response = await fetch(`${baseUrl}${path}`, {
    method,
    signal,
    headers: {
      Accept: "application/json",
      ...(body !== undefined && { "Content-Type": "application/json" }),
    },
    ...(body !== undefined && { body: JSON.stringify(body) }),
  });

  if (!response.ok) {
    const text = await response.text();
    throw new Error(`API ${response.status}: ${text || response.statusText}`);
  }

  return (await response.json()) as T;
}
