import type { Variants, Transition } from "framer-motion";

/* ── Spring presets ────────────────────────────────────── */

const springDefault: Transition = { type: "spring", stiffness: 200, damping: 24 };
const springSnappy: Transition = { type: "spring", stiffness: 400, damping: 30 };

/* ── No-op variants (reduced motion) ─────────────────── */

const noMotion: Variants = { hidden: {}, visible: {} };

/* ── Core variants ─────────────────────────────────────── */

export const blurFadeUp: Variants = {
  hidden: { opacity: 0, y: 16 },
  visible: { opacity: 1, y: 0, transition: springDefault },
};

export const blurFadeIn: Variants = {
  hidden: { opacity: 0, filter: "blur(6px)" },
  visible: {
    opacity: 1,
    filter: "blur(0px)",
    transition: { duration: 0.5, ease: [0.25, 0.46, 0.45, 0.94] },
  },
};

export const subtleFade: Variants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { duration: 0.4, ease: [0.25, 0.46, 0.45, 0.94] },
  },
};

export const scaleBlurIn: Variants = {
  hidden: { opacity: 0, scale: 0.92, filter: "blur(8px)" },
  visible: { opacity: 1, scale: 1, filter: "blur(0px)", transition: springDefault },
};

export const staggerContainer: Variants = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { staggerChildren: 0.06, delayChildren: 0.12 },
  },
};

export const staggerItem: Variants = {
  hidden: { opacity: 0, y: 16 },
  visible: { opacity: 1, y: 0, transition: springSnappy },
};

/* ── Page transition ──────────────────────────────────── */

export const pageTransition = {
  initial: { opacity: 0, y: 8 },
  animate: {
    opacity: 1,
    y: 0,
    transition: springDefault,
  },
  exit: {
    opacity: 0,
    y: -6,
    transition: { duration: 0.2, ease: [0.4, 0, 1, 1] as [number, number, number, number] },
  },
};

/* ── Reduced-motion page transition ──────────────────── */

export const pageTransitionReduced = {
  initial: {},
  animate: {},
  exit: {},
};

/* ── Hover / tap ───────────────────────────────────────── */

export const hoverLift = {
  whileHover: { y: -4, scale: 1.01, transition: { type: "spring", stiffness: 400, damping: 20 } },
  whileTap: { y: 1, scale: 0.98, transition: { type: "spring", stiffness: 400, damping: 20 } },
};

/* ── Reduced-motion helper ────────────────────────────── */

/** Returns the original variants when motion is enabled, no-op when reduced. */
export function withReducedMotion(variants: Variants, prefersReduced: boolean): Variants {
  return prefersReduced ? noMotion : variants;
}

/* ── Backward-compat aliases ───────────────────────────── */

export const fadeUp = blurFadeUp;
export const fadeIn = blurFadeIn;
export const scaleIn = scaleBlurIn;
