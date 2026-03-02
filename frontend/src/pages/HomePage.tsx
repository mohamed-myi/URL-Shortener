import { useCallback, useState } from "react";
import HeroSection from "@/components/home/HeroSection";
import UrlShortenerForm from "@/components/home/UrlShortenerForm";
import RecentLinksCard, { addRecentLink } from "@/components/home/RecentLinksCard";
import { DotPattern } from "@/components/ui/dot-pattern";
import type { ShortenResponse } from "@/types/shortener";

export default function HomePage() {
  const [refreshKey, setRefreshKey] = useState(0);

  const handleShorten = useCallback((result: ShortenResponse) => {
    addRecentLink(result);
    setRefreshKey((k) => k + 1);
  }, []);

  return (
    <div className="relative min-h-screen flex flex-col items-center">
      {/* Dot pattern background with radial fade */}
      <div className="absolute inset-0 overflow-hidden">
        <DotPattern
          width={24}
          height={24}
          cr={0.8}
          className="opacity-40"
        />
        <div
          className="absolute inset-0"
          style={{
            background: "radial-gradient(ellipse at 50% 40%, transparent 30%, #050505 70%)",
          }}
        />
      </div>

      {/* Content */}
      <div className="relative z-10 max-w-2xl w-full px-6 flex flex-col items-center justify-center flex-1">
        <HeroSection />

        <div className="mt-14 w-full">
          <UrlShortenerForm onShorten={handleShorten} />
        </div>

        <RecentLinksCard refreshKey={refreshKey} />
      </div>
    </div>
  );
}
