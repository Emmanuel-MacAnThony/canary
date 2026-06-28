import { CheckCircle2, XCircle, AlertTriangle, Clock } from "lucide-react";
import { type Status } from "@/lib/api";
import { cn } from "@/lib/utils";

const config: Record<
  string,
  { label: string; icon: React.ElementType; className: string; dot: string }
> = {
  UP: {
    label: "Up",
    icon: CheckCircle2,
    className: "text-[#10B981] bg-[#10B981]/10 border-[#10B981]/20",
    dot: "bg-[#10B981]",
  },
  DOWN: {
    label: "Down",
    icon: XCircle,
    className: "text-[#EF4444] bg-[#EF4444]/10 border-[#EF4444]/20",
    dot: "bg-[#EF4444]",
  },
  DEGRADED: {
    label: "Degraded",
    icon: AlertTriangle,
    className: "text-[#F59E0B] bg-[#F59E0B]/10 border-[#F59E0B]/20",
    dot: "bg-[#F59E0B]",
  },
  PENDING: {
    label: "Pending",
    icon: Clock,
    className: "text-muted-foreground bg-muted border-border",
    dot: "bg-muted-foreground",
  },
};

export function StatusBadge({ status }: { status: Status }) {
  const s = config[status] ?? config.PENDING;
  const Icon = s.icon;

  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium",
        s.className
      )}
    >
      <Icon className="size-3" />
      {s.label}
    </span>
  );
}

export function StatusDot({ status }: { status: Status }) {
  const s = config[status] ?? config.PENDING;
  return (
    <span
      className={cn("inline-block size-2 rounded-full shrink-0", s.dot)}
      aria-hidden
    />
  );
}
