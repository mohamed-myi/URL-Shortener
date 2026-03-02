import React from "react";
import { motion, type MotionProps } from "framer-motion";
import { cn } from "@/lib/utils";

const animationProps: MotionProps = {
  initial: { "--x": "100%", scale: 0.8 } as MotionProps["initial"],
  animate: { "--x": "-100%", scale: 1 } as MotionProps["animate"],
  whileTap: { scale: 0.95 },
  transition: {
    repeat: Infinity,
    repeatType: "loop",
    repeatDelay: 1,
    type: "spring",
    stiffness: 20,
    damping: 15,
    mass: 2,
    scale: {
      type: "spring",
      stiffness: 200,
      damping: 5,
      mass: 0.5,
    },
  },
};

interface ShinyButtonProps
  extends Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, keyof MotionProps> {
  children: React.ReactNode;
  className?: string;
}

export const ShinyButton = React.forwardRef<HTMLButtonElement, ShinyButtonProps>(
  ({ children, className, ...props }, ref) => {
    return (
      <motion.button
        ref={ref}
        className={cn(
          "relative cursor-pointer rounded-lg border border-[#1A1A1A] px-6 py-2 font-medium backdrop-blur-xl transition-shadow duration-300 ease-in-out",
          "bg-[radial-gradient(circle_at_50%_0%,rgba(74,222,128,0.1)_0%,transparent_60%)]",
          "hover:shadow-[0_0_20px_rgba(74,222,128,0.1)]",
          "disabled:pointer-events-none disabled:opacity-50",
          className
        )}
        {...animationProps}
        {...(props as MotionProps)}
      >
        <span
          className="relative block size-full text-sm font-medium tracking-wide text-[rgb(255,255,255,90%)]"
          style={{
            maskImage:
              "linear-gradient(-75deg,hsl(142.1 76.2% 36.3%) calc(var(--x) + 20%),transparent calc(var(--x) + 30%),hsl(142.1 76.2% 36.3%) calc(var(--x) + 100%))",
          }}
        >
          {children}
        </span>
        <span
          style={{
            mask: "linear-gradient(rgb(0,0,0), rgb(0,0,0)) content-box exclude,linear-gradient(rgb(0,0,0), rgb(0,0,0))",
            WebkitMask:
              "linear-gradient(rgb(0,0,0), rgb(0,0,0)) content-box exclude,linear-gradient(rgb(0,0,0), rgb(0,0,0))",
            backgroundImage:
              "linear-gradient(-75deg,rgba(74,222,128,0.1) calc(var(--x)+20%),rgba(74,222,128,0.5) calc(var(--x)+25%),rgba(74,222,128,0.1) calc(var(--x)+100%))",
          }}
          className="absolute inset-0 z-10 block rounded-[inherit] p-px"
        />
      </motion.button>
    );
  }
);

ShinyButton.displayName = "ShinyButton";
