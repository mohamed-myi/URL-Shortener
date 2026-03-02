import { useState } from "react";
import { motion } from "framer-motion";
import { useAnalyticsSummary } from "@/hooks/useAnalyticsSummary";
import KpiGrid from "@/components/dashboard/KpiGrid";
import FilterBar from "@/components/dashboard/FilterBar";
import SummaryDataTable from "@/components/dashboard/SummaryDataTable";
import ErrorBanner from "@/components/shared/ErrorBanner";
import { DashboardSkeleton } from "@/components/shared/LoadingSkeleton";
import { blurFadeUp } from "@/lib/animations";

export default function DashboardPage() {
  const [filter, setFilter] = useState("all");
  const { summary, totalClicks, isLoading, error } = useAnalyticsSummary(filter);

  if (isLoading && summary.length === 0) {
    return (
      <div className="max-w-7xl mx-auto pt-32 px-4">
        <DashboardSkeleton />
      </div>
    );
  }

  return (
    <div className="max-w-7xl mx-auto pt-32 pb-24 px-4 space-y-16">
      <motion.div variants={blurFadeUp} initial="hidden" animate="visible">
        <h1 className="font-display text-4xl sm:text-5xl tracking-[-0.03em] text-foreground font-bold">
          Analytics
        </h1>
        <p className="text-muted text-lg mt-3">
          Monitor your links and track performance in real time.
        </p>
      </motion.div>

      {error && <ErrorBanner message={error} />}

      <KpiGrid summary={summary} totalClicks={totalClicks} />

      <FilterBar
        activeFilter={filter}
        onFilterChange={setFilter}
        isLive={!error}
      />

      <SummaryDataTable data={summary} />
    </div>
  );
}
