import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { motion, AnimatePresence } from "framer-motion";
import { BarChart3 } from "lucide-react";
import type { ShortenResponse } from "@/types/shortener";

const STORAGE_KEY = "shrinkme_recent_links";
const MAX_LINKS = 5;

export interface RecentLink {
  short_url: string;
  short_code: string;
  created_at: string;
}

export function addRecentLink(result: ShortenResponse) {
  const existing = getRecentLinks();
  const newLink: RecentLink = {
    short_url: result.short_url,
    short_code: result.short_code,
    created_at: new Date().toISOString(),
  };
  const updated = [newLink, ...existing.filter((l) => l.short_code !== result.short_code)].slice(0, MAX_LINKS);
  localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
  return updated;
}

export function getRecentLinks(): RecentLink[] {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    return stored ? (JSON.parse(stored) as RecentLink[]) : [];
  } catch {
    return [];
  }
}

interface RecentLinksCardProps {
  refreshKey?: number;
}

export default function RecentLinksCard({ refreshKey = 0 }: RecentLinksCardProps) {
  const [links, setLinks] = useState<RecentLink[]>([]);

  useEffect(() => {
    setLinks(getRecentLinks());
  }, [refreshKey]);

  useEffect(() => {
    const handler = () => setLinks(getRecentLinks());
    window.addEventListener("storage", handler);
    return () => window.removeEventListener("storage", handler);
  }, []);

  if (links.length === 0) return null;

  return (
    <motion.div
      className="w-full max-w-2xl mx-auto mt-10"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ delay: 0.3, duration: 0.4 }}
    >
      <p className="text-[10px] uppercase tracking-[0.14em] text-[#555555] font-medium mb-3">
        Recently Created
      </p>
      <div className="flex flex-col gap-0.5">
        <AnimatePresence>
          {links.map((link) => (
            <motion.div
              key={link.short_code}
              layout
              initial={{ opacity: 0, x: -12 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: 12 }}
              className="py-2.5 px-3 rounded-lg flex items-center justify-between hover:bg-[#111111] transition-colors"
            >
              <span className="font-mono text-sm text-[#878787] hover:text-foreground transition-colors truncate">
                {link.short_url}
              </span>
              <Link
                to={`/analytics/${link.short_code}`}
                className="text-[#555555] hover:text-primary transition-colors shrink-0"
                aria-label={`View analytics for ${link.short_code}`}
              >
                <BarChart3 className="h-4 w-4" />
              </Link>
            </motion.div>
          ))}
        </AnimatePresence>
      </div>
    </motion.div>
  );
}
