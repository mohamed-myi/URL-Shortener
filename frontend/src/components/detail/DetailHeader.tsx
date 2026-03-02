import { useState } from "react";
import { Link } from "react-router-dom";
import { Copy, Check } from "lucide-react";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { Button } from "@/components/ui/button";
import NumberTicker from "@/components/shared/NumberTicker";
import { API_URLS } from "@/lib/constants";

interface DetailHeaderProps {
  shortCode: string;
  totalClicks: number;
  topReferrer: string;
  topCountry: string;
  peakHour: string;
}

export default function DetailHeader({
  shortCode,
  totalClicks,
  topReferrer,
  topCountry,
  peakHour,
}: DetailHeaderProps) {
  const [copied, setCopied] = useState(false);
  const shortUrl = `${API_URLS.SHORTENER}/${shortCode}`;

  const handleCopy = async () => {
    await navigator.clipboard.writeText(shortUrl);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="space-y-8">
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink asChild>
              <Link to="/dashboard" className="text-[#555555] hover:text-foreground transition-colors">Dashboard</Link>
            </BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage className="text-foreground">{shortCode}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      {/* Short code + copy */}
      <div className="flex items-center gap-3">
        <h1 className="font-display text-3xl sm:text-4xl text-foreground font-bold tracking-tight">{shortCode}</h1>
        <Button
          variant="ghost"
          size="icon"
          onClick={handleCopy}
          className="h-8 w-8 text-[#555555] hover:text-foreground"
          aria-label={copied ? "Copied" : "Copy URL"}
        >
          {copied ? <Check className="h-4 w-4 text-primary" /> : <Copy className="h-4 w-4" />}
        </Button>
      </div>

      {/* Hero metric card */}
      <div className="inline-block rounded-2xl border border-[#1A1A1A] bg-[#0A0A0A] px-8 py-6">
        <p
          className="font-display text-6xl sm:text-7xl text-foreground font-black tracking-tight"
          style={{ textShadow: "0 0 80px rgba(74,222,128,0.15)" }}
        >
          <NumberTicker value={totalClicks} />
        </p>
        <p className="text-[10px] text-[#555555] uppercase tracking-[0.14em] mt-2">clicks</p>
      </div>

      {/* Inline sub-metrics */}
      <div className="flex flex-wrap">
        <SubMetric label="Top Referrer" value={topReferrer} first />
        <SubMetric label="Top Country" value={topCountry} />
        <SubMetric label="Peak Hour" value={peakHour} />
      </div>
    </div>
  );
}

function SubMetric({ label, value, first }: { label: string; value: string; first?: boolean }) {
  return (
    <div className={first ? "pr-6" : "border-l border-[#1A1A1A] pl-6 pr-6"}>
      <p className="text-[10px] uppercase tracking-[0.14em] text-[#555555] font-medium">{label}</p>
      <p className="text-sm font-medium text-foreground mt-0.5">{value}</p>
    </div>
  );
}
