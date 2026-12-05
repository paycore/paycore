"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { Loader2, Plus, Receipt } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { apiPost, newIdempotencyKey, ApiError } from "@/lib/api/client";
import { formatMoney, parseMajorUnits } from "@/lib/format";
import type { Customer, Payment } from "@/lib/api/types";

/**
 * A one-off charge.
 *
 * Two things this screen has to get right, and both come from the API's
 * contract rather than from taste:
 *
 *   - `Idempotency-Key` is required on `POST /payments`. It is minted once
 *     when the dialog opens and reused if the request is retried, which is
 *     the whole point of the header: a dropped connection must not collect
 *     twice.
 *   - A returned payment is not a completed payment. The dialog says so
 *     instead of implying the money arrived.
 */

const chargeSchema = z.object({
  customerId: z.string().min(1, "Choose who is being charged."),
  amount: z
    .string()
    .trim()
    .regex(/^\d+([.,]\d{1,3})?$/, "Enter an amount such as 1500 or 1500.50.")
    .refine((value) => (parseMajorUnits(value) ?? 0) > 0, "The amount must be more than zero."),
  description: z.string().max(200, "Keep the description under 200 characters."),
});

type ChargeFormValues = z.infer<typeof chargeSchema>;

export function NewChargeDialog({ customers }: { customers: Customer[] }) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [idempotencyKey, setIdempotencyKey] = useState(() => newIdempotencyKey("charge"));
  const [created, setCreated] = useState<Payment | null>(null);
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    control,
    setValue,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<ChargeFormValues>({
    resolver: zodResolver(chargeSchema),
    defaultValues: { customerId: "", amount: "", description: "" },
    mode: "onBlur",
  });

  const customerId = useWatch({ control, name: "customerId" });
  const currency = customers.find((customer) => customer.id === customerId)?.currency ?? "ZMW";

  function handleOpen(next: boolean) {
    setOpen(next);
    if (next) {
      // A fresh operation, so a fresh key. Retries inside this dialog reuse it.
      setIdempotencyKey(newIdempotencyKey("charge"));
      setCreated(null);
      setServerError(null);
      reset({ customerId: "", amount: "", description: "" });
    }
  }

  async function submit(values: ChargeFormValues) {
    setServerError(null);
    const amount = parseMajorUnits(values.amount, currency);
    if (amount === null) {
      setServerError("That amount could not be read.");
      return;
    }

    try {
      const payment = await apiPost<Payment>(
        "/api/v1/payments",
        {
          customer_id: values.customerId,
          amount,
          currency,
          payment_type: "ONE_TIME",
          description: values.description || undefined,
        },
        idempotencyKey,
      );
      setCreated(payment);
      router.refresh();
    } catch (caught) {
      setServerError(caught instanceof ApiError ? caught.message : "The charge was not created.");
    }
  }

  if (created) {
    return (
      <Dialog open={open} onOpenChange={handleOpen}>
        <DialogTrigger asChild>
          <Button variant="outline">
            <Receipt className="size-4" aria-hidden />
            Charge
          </Button>
        </DialogTrigger>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Payment created</DialogTitle>
            <DialogDescription>
              It is now with the provider. It becomes SUCCEEDED only when the provider says so —
              never because this screen believes it.
            </DialogDescription>
          </DialogHeader>

          <div className="rounded-lg border border-border bg-paper px-4 py-3.5">
            <p className="font-mono text-2xl font-medium tabular-nums">
              {formatMoney(created.amount, created.currency)}
            </p>
            <p className="mt-1 font-mono text-xs break-all text-muted-foreground">{created.id}</p>
            <p className="mt-2 text-sm text-muted-foreground">{created.description}</p>
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => handleOpen(false)}>
              Close
            </Button>
            <Button
              onClick={() => {
                handleOpen(false);
                router.push("/dashboard/payments");
              }}
            >
              See all payments
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    );
  }

  return (
    <Dialog open={open} onOpenChange={handleOpen}>
      <DialogTrigger asChild>
        <Button variant="outline">
          <Receipt className="size-4" aria-hidden />
          Charge
        </Button>
      </DialogTrigger>

      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>New one-off charge</DialogTitle>
          <DialogDescription>
            Sends a collection to the provider now. Subscriptions renew on their own — this is for
            an invoice or an ad-hoc purchase.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit(submit)} noValidate className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="charge-customer">Customer</Label>
            <Select
              value={customerId}
              onValueChange={(value) => setValue("customerId", value, { shouldValidate: true })}
            >
              <SelectTrigger id="charge-customer" className="w-full">
                <SelectValue placeholder="Choose a customer" />
              </SelectTrigger>
              <SelectContent>
                {customers.map((customer) => (
                  <SelectItem key={customer.id} value={customer.id}>
                    {customer.email ?? customer.external_user_id}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {errors.customerId ? (
              <p role="alert" className="text-sm text-destructive">
                {errors.customerId.message}
              </p>
            ) : null}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="charge-amount">Amount ({currency})</Label>
            <Input
              id="charge-amount"
              inputMode="decimal"
              placeholder="1500.00"
              aria-invalid={!!errors.amount}
              {...register("amount")}
            />
            {errors.amount ? (
              <p role="alert" className="text-sm text-destructive">
                {errors.amount.message}
              </p>
            ) : (
              <p className="text-[13px] text-muted-foreground">
                The last two digits choose the local stub&rsquo;s outcome: `97`, `98` and `99`
                produce the failure paths.
              </p>
            )}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="charge-description">Description</Label>
            <Input
              id="charge-description"
              placeholder="Invoice 1046 — installation"
              {...register("description")}
            />
            {errors.description ? (
              <p role="alert" className="text-sm text-destructive">
                {errors.description.message}
              </p>
            ) : null}
          </div>

          {serverError ? (
            <p role="alert" className="rounded-lg border border-danger-border bg-danger-wash px-3 py-2.5 text-sm text-destructive">
              {serverError}
            </p>
          ) : null}

          <DialogFooter className="sm:justify-between">
            <span className="font-mono text-[11px] break-all text-muted-foreground">
              key {idempotencyKey.slice(0, 18)}…
            </span>
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => handleOpen(false)}>
                Cancel
              </Button>
              <Button type="submit" disabled={isSubmitting}>
                {isSubmitting ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <Plus className="size-4" aria-hidden />}
                {isSubmitting ? "Sending…" : "Create payment"}
              </Button>
            </div>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
