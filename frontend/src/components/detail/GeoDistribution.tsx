import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";
import type { DistributionItem } from "@/types/analytics";

interface GeoDistributionProps {
  data: DistributionItem[];
}

const chartConfig: ChartConfig = {
  count: {
    label: "Clicks",
    color: "#22D3EE",
  },
};

export default function GeoDistribution({ data }: GeoDistributionProps) {
  const formatted = data
    .sort((a, b) => b.count - a.count)
    .slice(0, 10)
    .map((item) => ({ country: item.key, count: item.count }));

  return (
    <Card className="bg-[#0A0A0A] border-[#1A1A1A] rounded-xl">
      <CardHeader className="pb-2">
        <CardTitle className="text-xs font-medium text-[#555555] uppercase tracking-[0.1em]">Geo Distribution</CardTitle>
      </CardHeader>
      <CardContent>
        {data.length === 0 ? (
          <p className="text-sm text-[#555555] py-8 text-center">No geo data yet.</p>
        ) : (
          <ChartContainer config={chartConfig} className="h-[280px] w-full">
            <BarChart data={formatted} layout="vertical" margin={{ top: 8, right: 8, bottom: 0, left: 0 }}>
              <defs>
                <linearGradient id="geoGradient" x1="0" y1="0" x2="1" y2="0">
                  <stop offset="0%" stopColor="#14B8A6" />
                  <stop offset="100%" stopColor="#2DD4BF" />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="#141414" horizontal={false} />
              <XAxis type="number" stroke="#555555" fontSize={12} tickLine={false} axisLine={false} allowDecimals={false} />
              <YAxis
                type="category"
                dataKey="country"
                stroke="#555555"
                fontSize={12}
                tickLine={false}
                axisLine={false}
                width={60}
                className="[&_text]:fill-[#878787] [&_text]:font-medium"
              />
              <ChartTooltip content={<ChartTooltipContent />} />
              <Bar dataKey="count" fill="url(#geoGradient)" radius={[0, 4, 4, 0]} />
            </BarChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  );
}
