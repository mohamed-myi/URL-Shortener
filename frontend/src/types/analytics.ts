export type ReferrerCounts = Record<string, number>;

export interface SummaryItem {
  short_code: string;
  total_clicks: number;
  last_update: string;
  referrer_counts: ReferrerCounts;
}

export interface SummaryResponse {
  items: SummaryItem[];
}

export interface DistributionItem {
  key: string;
  count: number;
}

export interface TimeSeriesPoint {
  hour: string;
  clicks: number;
}

export interface DetailResponse {
  short_code: string;
  total_clicks: number;
  clicks_per_hour: TimeSeriesPoint[];
  geo_distribution: DistributionItem[];
  referrer_distribution: DistributionItem[];
}
