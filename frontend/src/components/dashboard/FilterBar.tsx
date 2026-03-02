import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import StatusBadge from "@/components/shared/StatusBadge";

interface FilterBarProps {
  activeFilter: string;
  onFilterChange: (value: string) => void;
  isLive: boolean;
}

export default function FilterBar({ activeFilter, onFilterChange, isLive }: FilterBarProps) {
  return (
    <div className="flex items-center justify-between gap-4 flex-wrap">
      <Tabs value={activeFilter} onValueChange={onFilterChange}>
        <TabsList className="bg-[#0A0A0A] border border-[#1A1A1A] rounded-lg p-1">
          <TabsTrigger value="all" className="data-[state=active]:bg-[#191919] data-[state=active]:text-foreground text-[#555555] rounded-md">
            All Time
          </TabsTrigger>
          <TabsTrigger value="24h" className="data-[state=active]:bg-[#191919] data-[state=active]:text-foreground text-[#555555] rounded-md">
            24h
          </TabsTrigger>
          <TabsTrigger value="7d" className="data-[state=active]:bg-[#191919] data-[state=active]:text-foreground text-[#555555] rounded-md">
            7d
          </TabsTrigger>
        </TabsList>
      </Tabs>

      <StatusBadge
        label={isLive ? "Live \u2014 polling" : "Disconnected"}
        variant={isLive ? "live" : "default"}
      />
    </div>
  );
}
