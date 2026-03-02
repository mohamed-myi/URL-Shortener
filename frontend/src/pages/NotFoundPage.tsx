import { Link } from "react-router-dom";
import { motion } from "framer-motion";
import { blurFadeUp } from "@/lib/animations";

export default function NotFoundPage() {
  return (
    <motion.div
      className="flex flex-col items-center justify-center min-h-[60vh] gap-4 pt-32"
      variants={blurFadeUp}
      initial="hidden"
      animate="visible"
    >
      <h1 className="font-display text-8xl sm:text-9xl text-[#141414] font-black tracking-tighter select-none">404</h1>
      <p className="text-lg text-[#555555]">This page doesn't exist.</p>
      <Link
        to="/"
        className="text-primary font-medium hover:underline underline-offset-4 transition-colors"
      >
        Go home
      </Link>
    </motion.div>
  );
}
