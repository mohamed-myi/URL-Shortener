import * as React from "react";
import { cn } from "@/lib/utils";

interface ShimmerButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  shimmerColor?: string;
  shimmerSize?: string;
}

const ShimmerButton = React.forwardRef<HTMLButtonElement, ShimmerButtonProps>(
  ({ className, shimmerColor = "rgba(255,255,255,0.15)", shimmerSize = "60%", children, ...props }, ref) => {
    return (
      <button
        ref={ref}
        className={cn(
          "relative overflow-hidden rounded-xl bg-primary text-primary-foreground font-semibold transition-all hover:shadow-lg hover:shadow-primary/20 hover:-translate-y-0.5 disabled:opacity-50 disabled:pointer-events-none",
          className,
        )}
        {...props}
      >
        {/* Shimmer sweep */}
        <span
          className="absolute inset-0 pointer-events-none"
          style={{
            background: `linear-gradient(120deg, transparent 30%, ${shimmerColor} 50%, transparent 70%)`,
            backgroundSize: `${shimmerSize} 100%`,
            animation: "shimmer-sweep 3s ease-in-out infinite",
          }}
          aria-hidden="true"
        />
        <span className="relative z-10">{children}</span>
      </button>
    );
  },
);

ShimmerButton.displayName = "ShimmerButton";

export { ShimmerButton };
