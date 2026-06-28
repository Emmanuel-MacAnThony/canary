const API = process.env.API_URL ?? "http://localhost:8080";

export type Status = "UP" | "DOWN" | "DEGRADED" | "PENDING" | "";

export interface URLSummary {
  id: string;
  address: string;
  status: Status;
  interval: number;
  threshold_value: number;
  response_time_threshold_ms: number;
  last_pinged_at: string | null;
  latest_response_time_ms: number | null;
  created_at: string;
}

export interface PingResult {
  reachable: boolean;
  status_code: number;
  response_time_ms: number;
  timed_out: boolean;
  checked_at: string;
}

export async function listURLs(): Promise<URLSummary[]> {
  const res = await fetch(`${API}/urls`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch URLs");
  return res.json();
}

export async function getURL(id: string): Promise<URLSummary> {
  const res = await fetch(`${API}/urls/${id}`, { cache: "no-store" });
  if (!res.ok) throw new Error("Failed to fetch URL");
  return res.json();
}

export async function getPingResults(
  id: string,
  limit = 50
): Promise<PingResult[]> {
  const res = await fetch(`${API}/urls/${id}/ping-results?limit=${limit}`, {
    cache: "no-store",
  });
  if (!res.ok) throw new Error("Failed to fetch ping results");
  return res.json();
}

export async function createURL(data: {
  address: string;
  interval?: number;
  threshold_value?: number;
  response_time_threshold_ms?: number;
  ping_timeout_ms?: number;
}): Promise<{ error?: string }> {
  const res = await fetch(`${API}/urls`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    return { error: body.error ?? "Something went wrong" };
  }
  return {};
}
