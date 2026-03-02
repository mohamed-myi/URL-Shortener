import type { LucideIcon } from "lucide-react";
import { MagicCard } from "@/components/ui/magic-card";
import NumberTicker from "./NumberTicker";
import { cn } from "@/lib/utils";

interface KpiCardProps {
  label: string;
  value: number | string;
  icon?: LucideIcon;
  className?: string;
}

export default function KpiCard({ label, value, icon: Icon, className }: KpiCardProps) {
  return (
    <MagicCard
      gradientColor="rgba(74, 222, 128, 0.05)"
      className={cn("group", className)}
    >
      <div className="p-6 relative">
        {Icon && (
          <Icon className="absolute top-5 right-5 h-5 w-5 text-[#1A1A1A] group-hover:text-[#2A2A2A] transition-colors" />
        )}
        <p className="text-[10px] uppercase tracking-[0.14em] text-[#555555] font-medium mb-3">
          {label}
        </p>
        {typeof value === "number" ? (
          <p className="text-4xl font-display font-bold text-foreground">
            <NumberTicker value={value} />
          </p>
        ) : (
          <p className="font-mono text-xl text-[#878787]">{value}</p>
        )}
      </div>
    </MagicCard>
  );
}
