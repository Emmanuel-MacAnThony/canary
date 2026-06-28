import Link from "next/link";
import { Bird, Activity, ArrowUpRight, Globe } from "lucide-react";
import { listURLs, type URLSummary } from "@/lib/api";
import { StatusBadge } from "@/components/status-badge";
import { AddURLDialog } from "@/components/add-url-dialog";
import { AutoRefresh } from "@/components/auto-refresh";
import { timeAgo } from "@/lib/utils";

function StatCard({
  label,
  value,
  accent,
}: {
  label: string;
  value: number;
  accent?: string;
}) {
  return (
    <div className="rounded-xl border border-border bg-card px-5 py-4">
      <p className="text-xs font-medium text-muted-foreground uppercase tracking-wider">
        {label}
      </p>
      <p
        className="mt-1 text-3xl font-semibold tabular-nums"
        style={accent ? { color: accent } : undefined}
      >
        {value}
      </p>
    </div>
  );
}

function URLRow({ url }: { url: URLSummary }) {
  return (
    <tr className="group border-b border-border last:border-0 hover:bg-muted/30 transition-colors">
      <td className="px-4 py-3.5">
        <StatusBadge status={url.status} />
      </td>
      <td className="px-4 py-3.5 max-w-xs">
        <div className="flex items-center gap-2">
          <Globe className="size-3.5 shrink-0 text-muted-foreground" />
          <span className="truncate text-sm font-medium text-foreground">
            {url.address}
          </span>
        </div>
      </td>
      <td className="px-4 py-3.5 tabular-nums text-sm text-muted-foreground">
        {url.latest_response_time_ms != null
          ? `${url.latest_response_time_ms}ms`
          : "—"}
      </td>
      <td className="px-4 py-3.5 text-sm text-muted-foreground">
        {timeAgo(url.last_pinged_at)}
      </td>
      <td className="px-4 py-3.5 text-sm text-muted-foreground">
        {url.interval}s
      </td>
      <td className="px-4 py-3.5 text-right">
        <Link
          href={`/urls/${url.id}`}
          className="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs text-muted-foreground hover:text-foreground hover:bg-muted transition-colors opacity-0 group-hover:opacity-100"
        >
          View
          <ArrowUpRight className="size-3" />
        </Link>
      </td>
    </tr>
  );
}

export default async function DashboardPage() {
  let urls: URLSummary[] = [];
  let fetchError = false;

  try {
    urls = await listURLs();
  } catch {
    fetchError = true;
  }

  const up = urls.filter((u) => u.status === "UP").length;
  const down = urls.filter((u) => u.status === "DOWN").length;
  const degraded = urls.filter((u) => u.status === "DEGRADED").length;

  return (
    <div className="min-h-screen bg-grid bg-background">
      <AutoRefresh intervalMs={30_000} />

      {/* Header */}
      <header className="sticky top-0 z-10 border-b border-border bg-background/80 backdrop-blur-sm">
        <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-3.5">
          <div className="flex items-center gap-2.5">
            <Bird className="size-5 text-primary" />
            <span className="text-base font-semibold tracking-tight">
              Canary
            </span>
          </div>
          <AddURLDialog />
        </div>
      </header>

      <main className="mx-auto max-w-6xl px-6 py-8 space-y-6">
        {/* Stats */}
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <StatCard label="Total" value={urls.length} />
          <StatCard label="Up" value={up} accent="#10B981" />
          <StatCard label="Down" value={down} accent="#EF4444" />
          <StatCard label="Degraded" value={degraded} accent="#F59E0B" />
        </div>

        {/* Table */}
        <div className="rounded-xl border border-border bg-card overflow-hidden">
          <div className="flex items-center gap-2 border-b border-border px-4 py-3">
            <Activity className="size-4 text-muted-foreground" />
            <h2 className="text-sm font-medium">Monitors</h2>
            <span className="ml-auto rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground">
              {urls.length}
            </span>
          </div>

          {fetchError ? (
            <div className="px-6 py-12 text-center text-sm text-muted-foreground">
              Could not reach the API server. Make sure the backend is running.
            </div>
          ) : urls.length === 0 ? (
            <div className="px-6 py-16 text-center space-y-2">
              <Globe className="mx-auto size-8 text-muted-foreground/50" />
              <p className="text-sm text-muted-foreground">
                No monitors yet. Add one to get started.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left">
                <thead>
                  <tr className="border-b border-border bg-muted/30">
                    {["Status", "URL", "Response", "Last checked", "Interval", ""].map(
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
                  {urls.map((url) => (
                    <URLRow key={url.id} url={url} />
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
