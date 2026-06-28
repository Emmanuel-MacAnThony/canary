import Link from "next/link";
import { notFound } from "next/navigation";
import {
  ArrowLeft,
  Bird,
  Timer,
  RefreshCw,
  ShieldAlert,
  Clock,
  CheckCircle2,
  XCircle,
  AlertTriangle,
  Minus,
} from "lucide-react";
import { getURL, getPingResults, type PingResult } from "@/lib/api";
import { StatusBadge } from "@/components/status-badge";
import { ResponseChart } from "@/components/response-chart";
import { fmtDate, timeAgo } from "@/lib/utils";
import { AutoRefresh } from "@/components/auto-refresh";

function InfoPill({
  icon: Icon,
  label,
  value,
}: {
  icon: React.ElementType;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-center gap-2 rounded-lg border border-border bg-muted/30 px-3.5 py-2.5">
      <Icon className="size-3.5 shrink-0 text-muted-foreground" />
      <div>
        <p className="text-[10px] uppercase tracking-wider text-muted-foreground">
          {label}
        </p>
        <p className="text-sm font-medium">{value}</p>
      </div>
    </div>
  );
}

function pingStatus(
  result: PingResult,
  responseThresholdMs: number
): { label: string; icon: React.ElementType; color: string } {
  if (!result.reachable || result.timed_out)
    return { label: "Down", icon: XCircle, color: "text-[#EF4444]" };
  if (responseThresholdMs > 0 && result.response_time_ms > responseThresholdMs)
    return { label: "Degraded", icon: AlertTriangle, color: "text-[#F59E0B]" };
  return { label: "Up", icon: CheckCircle2, color: "text-[#10B981]" };
}

function PingRow({
  result,
  index,
  responseThresholdMs,
}: {
  result: PingResult;
  index: number;
  responseThresholdMs: number;
}) {
  const { label, icon: Icon, color } = pingStatus(result, responseThresholdMs);

  return (
    <tr
      className={`border-b border-border last:border-0 text-sm ${
        index % 2 === 0 ? "" : "bg-muted/10"
      }`}
    >
      <td className="px-4 py-3 text-muted-foreground">
        {timeAgo(result.checked_at)}
      </td>
      <td className="px-4 py-3">
        <span className={`inline-flex items-center gap-1.5 ${color}`}>
          <Icon className="size-3.5" />
          {label}
        </span>
      </td>
      <td className="px-4 py-3 tabular-nums text-muted-foreground">
        {result.status_code > 0 ? result.status_code : <Minus className="size-3" />}
      </td>
      <td className="px-4 py-3 tabular-nums text-muted-foreground">
        {result.response_time_ms > 0 ? `${result.response_time_ms}ms` : "—"}
      </td>
      <td className="px-4 py-3 tabular-nums text-muted-foreground">
        {result.timed_out ? (
          <span className="text-[#F59E0B]">Yes</span>
        ) : (
          "—"
        )}
      </td>
    </tr>
  );
}

export default async function URLDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;

  let url, results: PingResult[];
  try {
    [url, results] = await Promise.all([getURL(id), getPingResults(id, 50)]);
  } catch {
    notFound();
  }

  return (
    <div className="min-h-screen bg-grid bg-background">
      <AutoRefresh intervalMs={30_000} />

      {/* Header */}
      <header className="sticky top-0 z-10 border-b border-border bg-background/80 backdrop-blur-sm">
        <div className="mx-auto flex max-w-4xl items-center justify-between px-6 py-3.5">
          <div className="flex items-center gap-2.5">
            <Bird className="size-5 text-primary" />
            <span className="text-base font-semibold tracking-tight">
              Canary
            </span>
          </div>
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground transition-colors"
          >
            <ArrowLeft className="size-3.5" />
            Dashboard
          </Link>
        </div>
      </header>

      <main className="mx-auto max-w-4xl px-6 py-8 space-y-6">
        {/* URL Header */}
        <div className="space-y-3">
          <div className="flex items-start justify-between gap-4">
            <div className="space-y-1 min-w-0">
              <p className="text-xs text-muted-foreground uppercase tracking-wider">
                Monitor
              </p>
              <h1 className="text-xl font-semibold break-all">{url!.address}</h1>
              <p className="text-xs text-muted-foreground">
                Added {fmtDate(url!.created_at)}
                {url!.last_pinged_at && (
                  <> · Last checked {timeAgo(url!.last_pinged_at)}</>
                )}
              </p>
            </div>
            <StatusBadge status={url!.status} />
          </div>

          {/* Config pills */}
          <div className="flex flex-wrap gap-2">
            <InfoPill
              icon={RefreshCw}
              label="Interval"
              value={`${url!.interval}s`}
            />
            <InfoPill
              icon={ShieldAlert}
              label="Fail threshold"
              value={`${url!.threshold_value} failures`}
            />
            <InfoPill
              icon={Timer}
              label="Response threshold"
              value={`${url!.response_time_threshold_ms}ms`}
            />
            {url!.latest_response_time_ms != null && (
              <InfoPill
                icon={Clock}
                label="Latest response"
                value={`${url!.latest_response_time_ms}ms`}
              />
            )}
          </div>
        </div>

        {/* Chart */}
        <div className="rounded-xl border border-border bg-card p-5">
          <h2 className="mb-4 text-sm font-medium text-muted-foreground uppercase tracking-wider">
            Response time — last {results!.length} pings
          </h2>
          <ResponseChart results={results!} />
        </div>

        {/* Ping history */}
        <div className="rounded-xl border border-border bg-card overflow-hidden">
          <div className="border-b border-border px-4 py-3">
            <h2 className="text-sm font-medium">Recent pings</h2>
          </div>
          {results!.length === 0 ? (
            <div className="px-6 py-12 text-center text-sm text-muted-foreground">
              No pings yet. The scheduler will pick this up shortly.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left">
                <thead>
                  <tr className="border-b border-border bg-muted/30">
                    {["Time", "Status", "Code", "Response", "Timeout"].map(
                      (h) => (
                        <th
                          key={h}
                          className="px-4 py-2.5 text-xs font-medium uppercase tracking-wider text-muted-foreground"
                        >
                          {h}
                        </th>
                      )
                    )}
                  </tr>
                </thead>
                <tbody>
                  {results!.map((r, i) => (
                    <PingRow
                      key={r.checked_at}
                      result={r}
                      index={i}
                      responseThresholdMs={url!.response_time_threshold_ms}
                    />
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </main>
    </div>
  );
}
