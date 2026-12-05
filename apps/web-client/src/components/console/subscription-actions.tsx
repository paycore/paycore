"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Loader2, RefreshCw, Square } from "lucide-react";

import { apiPost, ApiError } from "@/lib/api/client";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";

/**
 * Ending and restarting an agreement.
 *
 * The default is to cancel at the end of the period, because that is the
 * one that keeps the customer entitled to what they already paid for — so
 * it is the pre-selected option, and cancelling outright is a deliberate
 * second choice behind a confirmation. Nothing here refunds: the API does
 * not refund, and pretending otherwise in the UI would be worse than not
 * offering it.
 */
export function SubscriptionActions({
  subscriptionId,
  cancelAtPeriodEnd,
  disabled,
}: {
  subscriptionId: string;
  cancelAtPeriodEnd: boolean;
  disabled?: boolean;
}) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [timing, setTiming] = useState<"period_end" | "now">("period_end");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState<"cancel" | "reactivate" | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function reactivate() {
    setBusy("reactivate");
    setError(null);
    try {
      await apiPost(`/api/v1/subscriptions/${subscriptionId}/reactivate`);
      router.refresh();
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : "That request did not reach the API.");
    } finally {
      setBusy(null);
    }
  }

  async function cancel() {
    setBusy("cancel");
    setError(null);
    try {
      await apiPost(`/api/v1/subscriptions/${subscriptionId}/cancel`, {
        at_period_end: timing === "period_end",
        ...(reason.trim() ? { reason: reason.trim() } : {}),
      });
      setOpen(false);
      router.refresh();
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : "That request did not reach the API.");
    } finally {
      setBusy(null);
    }
  }

  if (disabled) {
    return (
      <span className="font-mono text-xs text-muted-foreground">closed</span>
    );
  }

  if (cancelAtPeriodEnd) {
    return (
      <Button
        variant="outline"
        size="sm"
        onClick={reactivate}
        disabled={busy !== null}
        className="shrink-0"
      >
        {busy === "reactivate" ? (
          <Loader2 className="size-4 animate-spin" aria-hidden />
        ) : (
          <RefreshCw className="size-4" aria-hidden />
        )}
        Reactivate
      </Button>
    );
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        if (next) setError(null);
      }}
    >
      <DialogTrigger asChild>
        <Button variant="outline" size="sm" className="shrink-0" disabled={busy !== null}>
          {busy === "cancel" ? (
            <Loader2 className="size-4 animate-spin" aria-hidden />
          ) : (
            <Square className="size-4" aria-hidden />
          )}
          Cancel
        </Button>
      </DialogTrigger>

      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Cancel this subscription</DialogTitle>
          <DialogDescription>
            The customer keeps what they have paid for until the end of the current period unless
            you cancel immediately. Neither option refunds.
          </DialogDescription>
        </DialogHeader>

        <div className="flex flex-col gap-4">
          <RadioGroup
            value={timing}
            onValueChange={(value) => setTiming(value as "period_end" | "now")}
            className="gap-3"
          >
            <Label
              htmlFor="timing-period-end"
              className="flex cursor-pointer items-start gap-3 rounded-lg border border-border bg-paper p-3 has-data-[state=checked]:border-brand has-data-[state=checked]:bg-brand-tint"
            >
              <RadioGroupItem id="timing-period-end" value="period_end" className="mt-0.5" />
              <span>
                <span className="block text-sm font-medium">At the end of the period</span>
                <span className="mt-0.5 block text-[13px] text-muted-foreground">
                  Entitlement continues until the period they paid for runs out.
                </span>
              </span>
            </Label>

            <Label
              htmlFor="timing-now"
              className="flex cursor-pointer items-start gap-3 rounded-lg border border-border bg-paper p-3 has-data-[state=checked]:border-brand has-data-[state=checked]:bg-brand-tint"
            >
              <RadioGroupItem id="timing-now" value="now" className="mt-0.5" />
              <span>
                <span className="block text-sm font-medium">Immediately</span>
                <span className="mt-0.5 block text-[13px] text-muted-foreground">
                  Access stops now. No refund is issued.
                </span>
              </span>
            </Label>
          </RadioGroup>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="cancel-reason" className="text-sm">
              Reason <span className="text-muted-foreground">(optional)</span>
            </Label>
            <Input
              id="cancel-reason"
              value={reason}
              onChange={(event) => setReason(event.target.value)}
              placeholder="Recorded on the subscription"
            />
          </div>

          {error ? (
            <p role="alert" className="rounded-lg border border-danger-border bg-danger-wash px-3 py-2 text-sm text-destructive">
              {error}
            </p>
          ) : null}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={() => setOpen(false)} disabled={busy !== null}>
            Keep it
          </Button>
          <Button
            variant="destructive"
            onClick={cancel}
            disabled={busy !== null}
          >
            {busy === "cancel" ? "Cancelling…" : "Cancel subscription"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
