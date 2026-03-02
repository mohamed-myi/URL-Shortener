import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";

interface StatusBadgeProps {
  label: string;
  variant?: "live" | "default";
  className?: string;
}

export default function StatusBadge({ label, variant = "default", className }: StatusBadgeProps) {
  return (
    <Badge
      variant="outline"
      className={cn(
        "gap-1.5 border-[#1A1A1A] bg-[#0A0A0A] text-[#555555] text-xs",
        className
      )}
    >
      {variant === "live" && (
        <span className="inline-block h-1.5 w-1.5 rounded-full bg-primary animate-pulse-dot" />
      )}
      {label}
    </Badge>
  );
}
