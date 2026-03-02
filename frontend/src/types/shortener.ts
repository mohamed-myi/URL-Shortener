export interface ShortenRequest {
  long_url: string;
}

export interface ShortenResponse {
  short_url: string;
  id: string;
  short_code: string;
}
