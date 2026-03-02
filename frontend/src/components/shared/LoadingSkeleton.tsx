import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

export function HomePageSkeleton() {
  return (
    <div className="flex flex-col items-center gap-6 pt-36 lg:pt-32 px-6 max-w-2xl mx-auto">
      <Skeleton className="h-16 w-96 max-w-full" />
      <Skeleton className="h-16 w-80 max-w-full" />
      <Skeleton className="h-5 w-72 max-w-full" />
      <Skeleton className="h-14 w-full max-w-2xl rounded-xl" />
    </div>
  );
}

export function DashboardSkeleton() {
  return (
    <div className="space-y-16">
      <div>
        <Skeleton className="h-12 w-80" />
        <Skeleton className="h-5 w-64 mt-3" />
      </div>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton key={i} className="h-28 rounded-xl" />
        ))}
      </div>
      <Skeleton className="h-10 w-64 rounded-lg" />
      <Skeleton className="h-80 rounded-xl" />
    </div>
  );
}

export function DetailSkeleton() {
  return (
    <div className="space-y-12">
      <div className="flex items-center gap-3">
        <Skeleton className="h-5 w-48" />
      </div>
      <Skeleton className="h-9 w-48" />
      <Skeleton className="h-32 w-64 rounded-2xl" />
      <div className="flex gap-8">
        <Skeleton className="h-10 w-28" />
        <Skeleton className="h-10 w-28" />
        <Skeleton className="h-10 w-28" />
      </div>
      <div className={cn("grid grid-cols-1 lg:grid-cols-2 gap-8")}>
        <Skeleton className="h-72 rounded-xl" />
        <Skeleton className="h-72 rounded-xl" />
      </div>
    </div>
  );
}
