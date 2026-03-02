import { useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { motion } from "framer-motion";
import { Menu, Link2, BarChart3 } from "lucide-react";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import StatusBadge from "@/components/shared/StatusBadge";
import { blurFadeIn } from "@/lib/animations";

const NAV_LINKS = [
  { label: "Create", href: "/", icon: Link2 },
  { label: "Dashboard", href: "/dashboard", icon: BarChart3 },
];

export default function Navbar() {
  const { pathname } = useLocation();
  const [open, setOpen] = useState(false);

  const isActive = (href: string) =>
    href === "/" ? pathname === "/" : pathname.startsWith(href);

  return (
    <motion.nav
      className="fixed top-4 left-1/2 -translate-x-1/2 z-50 w-[calc(100%-2rem)] max-w-xl"
      variants={blurFadeIn}
      initial="hidden"
      animate="visible"
    >
      <div className="flex items-center justify-between bg-[#0A0A0A]/80 backdrop-blur-xl border border-[#1A1A1A] rounded-full px-5 py-2 shadow-[0_0_40px_rgba(0,0,0,0.4)]">
        {/* Logo */}
        <Link
          to="/"
          className="flex items-center gap-2.5 text-sm font-semibold text-foreground hover:text-primary transition-colors shrink-0"
        >
          <span className="block h-2.5 w-2.5 rounded-full bg-primary animate-pulse-dot" />
          <span className="font-display tracking-tight">ShrinkMe</span>
        </Link>

        {/* Desktop nav links */}
        <div className="hidden sm:flex items-center gap-1">
          {NAV_LINKS.map((item) => {
            const active = isActive(item.href);
            return (
              <Link
                key={item.href}
                to={item.href}
                className={cn(
                  "relative px-3.5 py-1.5 text-sm font-medium rounded-full transition-colors duration-150",
                  active
                    ? "text-foreground"
                    : "text-[#555555] hover:text-[#878787]"
                )}
              >
                {active && (
                  <motion.span
                    layoutId="nav-active"
                    className="absolute inset-0 bg-[#191919] rounded-full"
                    transition={{ type: "spring", stiffness: 400, damping: 30 }}
                  />
                )}
                <span className="relative z-10">{item.label}</span>
              </Link>
            );
          })}
        </div>

        {/* Right side */}
        <div className="hidden sm:block">
          <StatusBadge label="MYI" variant="live" />
        </div>

        {/* Mobile hamburger */}
        <div className="sm:hidden">
          <Sheet open={open} onOpenChange={setOpen}>
            <SheetTrigger asChild>
              <Button
                variant="ghost"
                size="icon"
                className="h-8 w-8 text-[#555555] hover:text-foreground"
                aria-label="Open menu"
              >
                <Menu className="h-4 w-4" />
              </Button>
            </SheetTrigger>
            <SheetContent side="right" className="w-64 bg-[#0A0A0A] border-[#1A1A1A]">
              <SheetHeader>
                <SheetTitle className="text-foreground font-display">Navigation</SheetTitle>
              </SheetHeader>
              <div className="flex flex-col gap-1 mt-6">
                {NAV_LINKS.map((link) => {
                  const Icon = link.icon;
                  return (
                    <Link
                      key={link.href}
                      to={link.href}
                      onClick={() => setOpen(false)}
                      className={cn(
                        "px-4 py-3 rounded-lg text-sm transition-colors min-h-[44px] flex items-center gap-3",
                        isActive(link.href)
                          ? "bg-[#191919] text-foreground"
                          : "text-[#555555] hover:text-foreground hover:bg-[#111111]"
                      )}
                    >
                      <Icon className="h-4 w-4" />
                      {link.label}
                    </Link>
                  );
                })}
              </div>
            </SheetContent>
          </Sheet>
        </div>
      </div>
    </motion.nav>
  );
}
