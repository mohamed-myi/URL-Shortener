import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from "recharts";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";
import type { TimeSeriesPoint } from "@/types/analytics";

interface ClicksChartProps {
  data: TimeSeriesPoint[];
}

const chartConfig: ChartConfig = {
  clicks: {
    label: "Clicks",
    color: "#4ADE80",
  },
};

export default function ClicksChart({ data }: ClicksChartProps) {
  const formatted = data.map((point) => ({
    hour: new Date(point.hour).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
    clicks: point.clicks,
  }));

  return (
    <Card className="bg-[#0A0A0A] border-[#1A1A1A] rounded-xl">
      <CardHeader className="pb-2">
        <CardTitle className="text-xs font-medium text-[#555555] uppercase tracking-[0.1em]">Clicks</CardTitle>
      </CardHeader>
      <CardContent>
        {data.length === 0 ? (
          <p className="text-sm text-[#555555] py-8 text-center">No time-series data yet.</p>
        ) : (
          <ChartContainer config={chartConfig} className="h-[280px] w-full">
            <AreaChart data={formatted} margin={{ top: 8, right: 8, bottom: 0, left: -12 }}>
              <defs>
                <linearGradient id="clicksGradient" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="#4ADE80" stopOpacity={0.2} />
                  <stop offset="50%" stopColor="#0D9488" stopOpacity={0.08} />
                  <stop offset="100%" stopColor="#0D9488" stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="#141414" vertical={false} />
              <XAxis
                dataKey="hour"
                stroke="#555555"
                fontSize={12}
                tickLine={false}
                axisLine={false}
              />
              <YAxis
                stroke="#555555"
                fontSize={12}
                tickLine={false}
                axisLine={false}
                allowDecimals={false}
              />
              <ChartTooltip content={<ChartTooltipContent />} />
              <Area
                type="monotone"
                dataKey="clicks"
                stroke="#4ADE80"
                strokeWidth={1.5}
                fill="url(#clicksGradient)"
              />
            </AreaChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  );
}
