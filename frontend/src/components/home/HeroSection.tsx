import { motion } from "framer-motion";
import { staggerContainer } from "@/lib/animations";
import { TextShimmer } from "@/components/ui/text-shimmer";

export default function HeroSection() {
  return (
    <motion.div
      className="flex flex-col items-center text-center gap-6"
      variants={staggerContainer}
      initial="hidden"
      animate="visible"
    >
      <h1 className="font-display text-5xl sm:text-6xl lg:text-7xl tracking-[-0.04em] leading-[1.05] text-foreground font-black">
        <motion.span
          className="inline-block"
          variants={{
            hidden: { opacity: 0, y: 20 },
            visible: {
              opacity: 1,
              y: 0,
              transition: { type: "spring", stiffness: 200, damping: 24, delay: 0 },
            },
          }}
        >
          Shrink
        </motion.span>
        <TextShimmer
          as="span"
          className="font-display text-5xl sm:text-6xl lg:text-7xl tracking-[-0.04em] leading-[1.05] font-black"
          duration={3}
          spread={3}
        >
          Me.
        </TextShimmer>
      </h1>

      <motion.p
        className="text-xl sm:text-2xl text-muted max-w-lg mt-2 leading-relaxed"
        variants={{
          hidden: { opacity: 0, y: 12 },
          visible: {
            opacity: 1,
            y: 0,
            transition: { type: "spring", stiffness: 200, damping: 24, delay: 0.2 },
          },
        }}
      >
        Shorten your URLs and track analytics in real time.
      </motion.p>
    </motion.div>
  );
}
