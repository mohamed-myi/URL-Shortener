import { Outlet, useLocation } from "react-router-dom";
import { AnimatePresence, motion } from "framer-motion";
import { TooltipProvider } from "@/components/ui/tooltip";
import Navbar from "@/components/shared/Navbar";
import { pageTransition, pageTransitionReduced } from "@/lib/animations";
import { usePrefersReducedMotion } from "@/hooks/usePrefersReducedMotion";

export default function RootLayout() {
  const { pathname } = useLocation();
  const prefersReducedMotion = usePrefersReducedMotion();
  const transition = prefersReducedMotion ? pageTransitionReduced : pageTransition;

  return (
    <TooltipProvider>
      <div className="relative min-h-screen">
        {/* Noise texture overlay */}
        <div
          className="fixed inset-0 pointer-events-none opacity-[0.03] z-[100] noise-overlay"
          aria-hidden="true"
        />

        {/* Atmospheric glow */}
        <div
          className="fixed inset-0 pointer-events-none"
          style={{
            background:
              "radial-gradient(ellipse at 50% -20%, rgba(74,222,128,0.04) 0%, transparent 50%)",
          }}
          aria-hidden="true"
        />

        <Navbar />

        <AnimatePresence mode="wait">
          <motion.main
            key={pathname}
            className="min-h-screen relative"
            {...transition}
          >
            <Outlet />
          </motion.main>
        </AnimatePresence>
      </div>
    </TooltipProvider>
  );
}
