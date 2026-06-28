"use client";

import { useActionState, useEffect, useState } from "react";
import { Dialog } from "@base-ui/react/dialog";
import { Plus, X, Globe, Loader2 } from "lucide-react";
import { createMonitor, type CreateMonitorState } from "@/app/actions";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

function Field({
  label,
  name,
  placeholder,
  type = "text",
  required,
  hint,
}: {
  label: string;
  name: string;
  placeholder?: string;
  type?: string;
  required?: boolean;
  hint?: string;
}) {
  return (
    <div className="space-y-1.5">
      <label className="text-sm font-medium text-foreground" htmlFor={name}>
        {label}
        {required && <span className="text-destructive ml-0.5">*</span>}
      </label>
      <input
        id={name}
        name={name}
        type={type}
        placeholder={placeholder}
        required={required}
        className={cn(
          "w-full rounded-lg border border-input bg-muted/30 px-3 py-2 text-sm",
          "placeholder:text-muted-foreground",
          "focus:outline-none focus:ring-2 focus:ring-ring/50 focus:border-ring",
          "transition-colors"
        )}
      />
      {hint && <p className="text-xs text-muted-foreground">{hint}</p>}
    </div>
  );
}

export function AddURLDialog() {
  const [open, setOpen] = useState(false);
  const [state, action, pending] = useActionState<CreateMonitorState, FormData>(
    createMonitor,
    null
  );

  useEffect(() => {
    if (state?.success) setOpen(false);
  }, [state]);

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger
        render={
          <Button>
            <Plus className="size-4" />
            Add monitor
          </Button>
        }
      />

      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/60 backdrop-blur-sm data-[ending-style]:opacity-0 data-[starting-style]:opacity-0 transition-opacity duration-200" />
        <Dialog.Popup className="fixed inset-0 z-50 flex items-center justify-center p-4">
          <div className="w-full max-w-md rounded-xl border border-border bg-card shadow-2xl">
            <div className="flex items-center justify-between border-b border-border px-6 py-4">
              <div className="flex items-center gap-2">
                <Globe className="size-4 text-primary" />
                <Dialog.Title className="text-base font-semibold">
                  Add monitor
                </Dialog.Title>
              </div>
              <Dialog.Close
                render={
                  <button className="rounded-md p-1 text-muted-foreground hover:text-foreground transition-colors">
                    <X className="size-4" />
                  </button>
                }
              />
            </div>

            <form action={action} className="px-6 py-5 space-y-4">
              <Field
                label="URL"
                name="address"
                placeholder="https://example.com"
                required
                hint="Must be a valid HTTP or HTTPS address"
              />

              <details className="group">
                <summary className="cursor-pointer text-sm text-muted-foreground hover:text-foreground transition-colors list-none flex items-center gap-1.5">
                  <span className="text-xs">▶</span>
                  <span className="group-open:hidden">Advanced options</span>
                  <span className="hidden group-open:inline">
                    Hide advanced
                  </span>
                </summary>
                <div className="mt-4 space-y-4 border-t border-border pt-4">
                  <Field
                    label="Interval (seconds)"
                    name="interval"
                    type="number"
                    placeholder="30"
                    hint="How often to ping. Default: 30s"
                  />
                  <Field
                    label="Failure threshold"
                    name="threshold_value"
                    type="number"
                    placeholder="3"
                    hint="Consecutive failures before marking DOWN. Default: 3"
                  />
                  <Field
                    label="Response time threshold (ms)"
                    name="response_time_threshold_ms"
                    type="number"
                    placeholder="3000"
                    hint="Response time before marking DEGRADED. Default: 3000ms"
                  />
                  <Field
                    label="Ping timeout (ms)"
                    name="ping_timeout_ms"
                    type="number"
                    placeholder="10000"
                    hint="Per-request timeout. Default: 10000ms"
                  />
                </div>
              </details>

              {state?.error && (
                <p className="rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive">
                  {state.error}
                </p>
              )}

              <div className="flex justify-end gap-2 pt-1">
                <Dialog.Close
                  render={
                    <Button variant="outline" type="button">
                      Cancel
                    </Button>
                  }
                />
                <Button type="submit" disabled={pending}>
                  {pending ? (
                    <Loader2 className="size-4 animate-spin" />
                  ) : (
                    <Plus className="size-4" />
                  )}
                  {pending ? "Adding…" : "Add monitor"}
                </Button>
              </div>
            </form>
          </div>
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
