import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Link } from "react-router-dom";
import { Copy, Check, ExternalLink, BarChart3 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { ShinyButton } from "@/components/ui/shiny-button";
import { useShortenUrl } from "@/hooks/useShortenUrl";
import { blurFadeUp } from "@/lib/animations";
import type { ShortenResponse } from "@/types/shortener";

interface UrlShortenerFormProps {
  onShorten?: (result: ShortenResponse) => void;
}

export default function UrlShortenerForm({ onShorten }: UrlShortenerFormProps) {
  const [url, setUrl] = useState("");
  const [copied, setCopied] = useState(false);
  const { data, isLoading, error, shorten, reset } = useShortenUrl();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!url.trim()) return;
    const result = await shorten(url.trim());
    if (result) {
      onShorten?.(result);
    }
  };

  const handleCopy = async () => {
    if (!data?.short_url) return;
    await navigator.clipboard.writeText(data.short_url);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleNewUrl = () => {
    setUrl("");
    reset();
    setCopied(false);
  };

  return (
    <motion.div className="w-full max-w-2xl mx-auto" variants={blurFadeUp}>
      <form onSubmit={handleSubmit}>
        <div className="relative w-full h-14 rounded-xl bg-[#0A0A0A] border border-[#1A1A1A] transition-all focus-within:border-[#2A2A2A] focus-within:shadow-[0_0_0_1px_rgba(255,255,255,0.04)]">
          <input
            type="url"
            placeholder="Paste your long URL here..."
            value={url}
            onChange={(e) => setUrl(e.target.value)}
            className="absolute inset-0 bg-transparent border-0 px-5 pr-36 text-base text-foreground placeholder:text-[#555555] rounded-xl outline-none font-body"
            required
            disabled={isLoading}
          />
          <ShinyButton
            type="submit"
            disabled={isLoading || !url.trim()}
            className="absolute right-1.5 top-1/2 -translate-y-1/2 h-11 px-5"
          >
            {isLoading ? "Shrinking..." : "Shrink It"}
          </ShinyButton>
        </div>
      </form>

      {error && (
        <p className="mt-3 text-sm text-destructive">{error}</p>
      )}

      <AnimatePresence>
        {data && (
          <motion.div
            initial={{ opacity: 0, y: 12, scale: 0.98 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -8 }}
            transition={{ type: "spring", stiffness: 200, damping: 24 }}
            className="mt-4"
          >
            <div className="relative rounded-xl bg-[#0A0A0A] border border-primary/20 px-5 py-4 overflow-hidden">
              <div className="flex items-center justify-between gap-3">
                <div className="flex-1 min-w-0">
                  <p className="text-[10px] uppercase tracking-[0.14em] text-[#555555] font-medium mb-1">
                    Your short link
                  </p>
                  <p className="font-mono text-base text-primary truncate">{data.short_url}</p>
                </div>
                <div className="flex items-center gap-1.5">
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={handleCopy}
                    className="h-8 w-8 text-[#555555] hover:text-foreground"
                    aria-label="Copy short URL"
                  >
                    {copied ? <Check className="h-4 w-4 text-primary" /> : <Copy className="h-4 w-4" />}
                  </Button>
                  <a
                    href={data.short_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center justify-center h-8 w-8 rounded-md text-[#555555] hover:text-foreground hover:bg-accent transition-colors"
                    aria-label="Open short URL"
                  >
                    <ExternalLink className="h-4 w-4" />
                  </a>
                  <Link
                    to={`/analytics/${data.short_code}`}
                    className="inline-flex items-center justify-center h-8 w-8 rounded-md text-[#555555] hover:text-foreground hover:bg-accent transition-colors"
                    aria-label="View analytics"
                  >
                    <BarChart3 className="h-4 w-4" />
                  </Link>
                </div>
              </div>
            </div>
            <button
              onClick={handleNewUrl}
              className="mt-2 text-xs text-[#555555] hover:text-foreground transition-colors"
            >
              Shorten another URL
            </button>
          </motion.div>
        )}
      </AnimatePresence>
    </motion.div>
  );
}
