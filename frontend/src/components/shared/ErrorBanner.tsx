import { cn } from "@/lib/utils";

interface ErrorBannerProps {
  message: string;
  className?: string;
}

export default function ErrorBanner({ message, className }: ErrorBannerProps) {
  return (
    <div
      className={cn(
        "rounded-lg border border-destructive/20 bg-destructive/10 px-4 py-3 text-sm text-destructive",
        className
      )}
      role="alert"
    >
      {message}
    </div>
  );
}
