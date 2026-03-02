import { useParams } from "react-router-dom";
import { useAnalyticsDetail } from "@/hooks/useAnalyticsDetail";
import DetailHeader from "@/components/detail/DetailHeader";
import ClicksChart from "@/components/detail/ClicksChart";
import GeoDistribution from "@/components/detail/GeoDistribution";
import ReferrerDistribution from "@/components/detail/ReferrerDistribution";
import ErrorBanner from "@/components/shared/ErrorBanner";
import { DetailSkeleton } from "@/components/shared/LoadingSkeleton";

export default function DetailPage() {
  const { shortCode } = useParams<{ shortCode: string }>();
  const { detail, isLoading, error } = useAnalyticsDetail(shortCode);

  if (isLoading && !detail) {
    return (
      <div className="max-w-6xl mx-auto pt-32 px-4">
        <DetailSkeleton />
      </div>
    );
  }

  if (error && !detail) {
    return (
      <div className="max-w-6xl mx-auto pt-32 px-4">
        <ErrorBanner message={error} />
      </div>
    );
  }

  if (!detail) {
    return (
      <div className="max-w-6xl mx-auto pt-32 px-4">
        <p className="text-[#555555]">No data found for this short code.</p>
      </div>
    );
  }

  const topReferrer = detail.referrer_distribution.length > 0
    ? [...detail.referrer_distribution].sort((a, b) => b.count - a.count)[0].key
    : "\u2014";

  const topCountry = detail.geo_distribution.length > 0
    ? [...detail.geo_distribution].sort((a, b) => b.count - a.count)[0].key
    : "\u2014";

  const peakHour = detail.clicks_per_hour.length > 0
    ? new Date([...detail.clicks_per_hour].sort((a, b) => b.clicks - a.clicks)[0].hour).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
    : "\u2014";

  return (
    <div className="max-w-6xl mx-auto pt-32 pb-24 px-4 space-y-12">
      <DetailHeader
        shortCode={detail.short_code}
        totalClicks={detail.total_clicks}
        topReferrer={topReferrer}
        topCountry={topCountry}
        peakHour={peakHour}
      />

      {error && <ErrorBanner message={error} />}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        <ClicksChart data={detail.clicks_per_hour} />
        <GeoDistribution data={detail.geo_distribution} />
      </div>

      <ReferrerDistribution data={detail.referrer_distribution} />
    </div>
  );
}
