import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Link } from "react-router-dom";
import {
  flexRender,
  getCoreRowModel,
  getSortedRowModel,
  useReactTable,
  type ColumnDef,
  type SortingState,
} from "@tanstack/react-table";
import { ArrowUpDown, Plus } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { ShinyButton } from "@/components/ui/shiny-button";
import type { SummaryItem } from "@/types/analytics";

interface SummaryDataTableProps {
  data: SummaryItem[];
}

export default function SummaryDataTable({ data }: SummaryDataTableProps) {
  const navigate = useNavigate();
  const [sorting, setSorting] = useState<SortingState>([]);

  const columns = useMemo<ColumnDef<SummaryItem>[]>(
    () => [
      {
        accessorKey: "short_code",
        header: "Short Code",
        cell: ({ row }) => (
          <span className="font-mono text-sm text-primary font-medium">{row.getValue("short_code")}</span>
        ),
      },
      {
        accessorKey: "total_clicks",
        header: ({ column }) => (
          <Button
            variant="ghost"
            size="sm"
            className="-ml-3 h-8 text-[#555555] hover:text-foreground"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            Total Clicks
            <ArrowUpDown className="ml-1 h-3.5 w-3.5" />
          </Button>
        ),
        cell: ({ row }) => (
          <span className="tabular-nums font-medium text-foreground">{(row.getValue("total_clicks") as number).toLocaleString()}</span>
        ),
      },
      {
        id: "top_referrer",
        header: "Top Referrer",
        cell: ({ row }) => {
          const counts = row.original.referrer_counts;
          const entries = Object.entries(counts);
          if (entries.length === 0) return <span className="text-[#555555]">{"\u2014"}</span>;
          const [topRef] = entries.sort(([, a], [, b]) => b - a)[0];
          return <span className="text-sm text-[#878787] truncate max-w-[160px] inline-block">{topRef}</span>;
        },
      },
      {
        accessorKey: "last_update",
        header: ({ column }) => (
          <Button
            variant="ghost"
            size="sm"
            className="-ml-3 h-8 text-[#555555] hover:text-foreground"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            Last Updated
            <ArrowUpDown className="ml-1 h-3.5 w-3.5" />
          </Button>
        ),
        cell: ({ row }) => (
          <span className="text-sm text-[#555555] tabular-nums">
            {new Date(row.getValue("last_update") as string).toLocaleString()}
          </span>
        ),
      },
    ],
    []
  );

  const table = useReactTable({
    data,
    columns,
    state: { sorting },
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
  });

  if (data.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-16 gap-4 rounded-xl border border-[#1A1A1A] bg-[#0A0A0A]">
        <p className="text-[#555555]">No tracked links yet.</p>
        <Link to="/">
          <ShinyButton className="gap-2">
            <Plus className="h-4 w-4" />
            Create your first link
          </ShinyButton>
        </Link>
      </div>
    );
  }

  return (
    <div className="rounded-xl border border-[#1A1A1A] bg-[#0A0A0A] overflow-hidden">
      <Table>
        <TableHeader>
          {table.getHeaderGroups().map((headerGroup) => (
            <TableRow key={headerGroup.id} className="border-[#1A1A1A] hover:bg-transparent">
              {headerGroup.headers.map((header) => (
                <TableHead key={header.id} className="text-[10px] uppercase tracking-[0.12em] text-[#555555] font-medium bg-[#0A0A0A]">
                  {header.isPlaceholder
                    ? null
                    : flexRender(header.column.columnDef.header, header.getContext())}
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody>
          {table.getRowModel().rows.map((row, i) => (
            <TableRow
              key={row.id}
              className={`border-[#1A1A1A] cursor-pointer hover:bg-[#111111] transition-colors duration-150 ${i % 2 === 0 ? "bg-[#080808]" : ""}`}
              onClick={() => navigate(`/analytics/${row.original.short_code}`)}
            >
              {row.getVisibleCells().map((cell) => (
                <TableCell key={cell.id}>
                  {flexRender(cell.column.columnDef.cell, cell.getContext())}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
