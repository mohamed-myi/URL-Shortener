import { motion } from "framer-motion";
import KpiCard from "@/components/shared/KpiCard";
import { staggerContainer, staggerItem } from "@/lib/animations";
import { Link2, MousePointerClick, Trophy, Clock } from "lucide-react";
import type { SummaryItem } from "@/types/analytics";

interface KpiGridProps {
  summary: SummaryItem[];
  totalClicks: number;
}

export default function KpiGrid({ summary, totalClicks }: KpiGridProps) {
  const topPerformer = summary.length > 0
    ? [...summary].sort((a, b) => b.total_clicks - a.total_clicks)[0]
    : null;

  const lastActivity = summary.length > 0
    ? [...summary].sort((a, b) => new Date(b.last_update).getTime() - new Date(a.last_update).getTime())[0]
    : null;

  return (
    <motion.div
      className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6"
      variants={staggerContainer}
      initial="hidden"
      animate="visible"
    >
      <motion.div variants={staggerItem}>
        <KpiCard label="Tracked Links" value={summary.length} icon={Link2} />
      </motion.div>
      <motion.div variants={staggerItem}>
        <KpiCard label="Total Clicks" value={totalClicks} icon={MousePointerClick} />
      </motion.div>
      <motion.div variants={staggerItem}>
        <KpiCard
          label="Top Performer"
          value={topPerformer ? topPerformer.short_code : "\u2014"}
          icon={Trophy}
        />
      </motion.div>
      <motion.div variants={staggerItem}>
        <KpiCard
          label="Last Activity"
          value={lastActivity ? new Date(lastActivity.last_update).toLocaleTimeString() : "\u2014"}
          icon={Clock}
        />
      </motion.div>
    </motion.div>
  );
}
