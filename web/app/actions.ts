"use server";

import { revalidatePath } from "next/cache";
import { createURL } from "@/lib/api";

export type CreateMonitorState = {
  error?: string;
  success?: boolean;
} | null;

export async function createMonitor(
  _prev: CreateMonitorState,
  formData: FormData
): Promise<CreateMonitorState> {
  const address = (formData.get("address") as string)?.trim();
  if (!address) return { error: "Address is required" };

  const interval = Number(formData.get("interval") || 0) || undefined;
  const threshold = Number(formData.get("threshold_value") || 0) || undefined;
  const rtThreshold =
    Number(formData.get("response_time_threshold_ms") || 0) || undefined;
  const timeout =
    Number(formData.get("ping_timeout_ms") || 0) || undefined;

  const result = await createURL({
    address,
    interval,
    threshold_value: threshold,
    response_time_threshold_ms: rtThreshold,
    ping_timeout_ms: timeout,
  });

  if (result.error) return { error: result.error };

  revalidatePath("/");
  return { success: true };
}
