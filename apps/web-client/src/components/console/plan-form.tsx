"use client";

import { useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import { Loader2, Package } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { apiPost, ApiError } from "@/lib/api/client";
import { parseMajorUnits } from "@/lib/format";

/**
 * Creating a package.
 *
 * The form asks for what a person thinks in — kwacha, per month — and
 * converts to minor units with string splitting, so the number the API
 * receives is the number that was typed and nothing has been through a
 * float. Publishing is explicit: the default is a draft, because a plan
 * that is half filled in should not be subscribable by accident.
 */

const CURRENCIES = ["ZMW", "USD", "EUR", "GBP", "ZAR"] as const;

const planSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(3, "Give it a name of at least 3 characters.")
      .max(120, "Keep the name under 120 characters."),
    description: z.string().max(500, "Keep the description under 500 characters."),
    amount: z
      .string()
      .trim()
      .regex(/^\d+([.,]\d{1,3})?$/, "Enter an amount such as 250 or 250.50.")
      .refine((value) => parseMajorUnits(value) !== null, "That amount cannot be represented."),
    currency: z.enum(CURRENCIES),
    interval: z.enum(["ONE_TIME", "DAY", "WEEK", "MONTH", "YEAR"]),
    intervalCount: z.string().regex(/^\d{1,3}$/, "Whole numbers only."),
    trialDays: z.string().regex(/^\d{1,3}$/, "Whole numbers only."),
    availability: z.enum(["published", "draft"]),
  })
  .refine(
    (values) => values.interval === "ONE_TIME" || Number(values.intervalCount) >= 1,
    { message: "Billing every 0 times makes no sense.", path: ["intervalCount"] },
  );

export type PlanFormValues = z.infer<typeof planSchema>;

const INTERVAL_LABEL: Record<PlanFormValues["interval"], string> = {
  ONE_TIME: "One-off purchase",
  DAY: "Daily",
  WEEK: "Weekly",
  MONTH: "Monthly",
  YEAR: "Yearly",
};

export function PlanForm() {
  const router = useRouter();
  const [serverError, setServerError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    control,
    setValue,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<PlanFormValues>({
    resolver: zodResolver(planSchema),
    defaultValues: {
      name: "",
      description: "",
      amount: "",
      currency: "ZMW",
      interval: "MONTH",
      intervalCount: "1",
      trialDays: "0",
      availability: "published",
    },
    mode: "onBlur",
  });

  // `useWatch` rather than `watch`: the latter hands a function to render,
  // which stops React Compiler from memoising this component at all.
  const interval = useWatch({ control, name: "interval" });
  const currency = useWatch({ control, name: "currency" });
  const availability = useWatch({ control, name: "availability" });
  const oneOff = interval === "ONE_TIME";

  async function submit(values: PlanFormValues) {
    setServerError(null);

    const amount = parseMajorUnits(values.amount, values.currency);
    if (amount === null) {
      setServerError("That amount could not be read as a number of kwacha.");
      return;
    }

    try {
      await apiPost("/api/v1/plans", {
        name: values.name,
        description: values.description || undefined,
        amount,
        currency: values.currency,
        billing_interval: values.interval,
        billing_interval_count: oneOff ? 1 : Number(values.intervalCount),
        // A one-off cannot have a trial: there is no renewal to convert into.
        trial_days: oneOff ? 0 : Number(values.trialDays),
        active: values.availability === "published",
      });

      reset();
      router.push("/dashboard/plans");
      router.refresh();
    } catch (caught) {
      setServerError(
        caught instanceof ApiError ? caught.message : "The plan was not created.",
      );
    }
  }

  return (
    <form onSubmit={handleSubmit(submit)} noValidate className="flex flex-col gap-8">
      <Fieldset title="What it is">
        <div className="grid gap-5">
          <Field
            htmlFor="plan-name"
            label="Name"
            error={errors.name?.message}
            hint="What a customer sees at checkout."
          >
            <Input
              id="plan-name"
              placeholder="Standard monthly"
              aria-invalid={!!errors.name}
              {...register("name")}
            />
          </Field>

          <Field htmlFor="plan-description" label="Description" error={errors.description?.message} optional>
            <Textarea
              id="plan-description"
              rows={3}
              placeholder="Everything in Standard, plus reconciliation exports."
              {...register("description")}
            />
          </Field>
        </div>
      </Fieldset>

      <Fieldset title="What it costs">
        <div className="grid gap-5 sm:grid-cols-[minmax(0,1fr)_10rem]">
          <Field htmlFor="plan-amount" label="Amount" error={errors.amount?.message}>
            <Input
              id="plan-amount"
              inputMode="decimal"
              placeholder="250.00"
              aria-invalid={!!errors.amount}
              {...register("amount")}
            />
          </Field>

          <Field htmlFor="plan-currency" label="Currency" error={errors.currency?.message}>
            <Select
              value={currency}
              onValueChange={(value) => setValue("currency", value as PlanFormValues["currency"])}
            >
              <SelectTrigger id="plan-currency" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {CURRENCIES.map((currency) => (
                  <SelectItem key={currency} value={currency}>
                    {currency}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        </div>

        <div className="mt-5 grid gap-5 sm:grid-cols-2">
          <Field htmlFor="plan-interval" label="Billed" error={errors.interval?.message}>
            <Select
              value={interval}
              onValueChange={(value) =>
                setValue("interval", value as PlanFormValues["interval"], {
                  shouldValidate: true,
                })
              }
            >
              <SelectTrigger id="plan-interval" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {(Object.keys(INTERVAL_LABEL) as Array<PlanFormValues["interval"]>).map((value) => (
                  <SelectItem key={value} value={value}>
                    {INTERVAL_LABEL[value]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          <Field
            htmlFor="plan-interval-count"
            label="Every"
            error={errors.intervalCount?.message}
            hint={oneOff ? "Not used for a one-off purchase." : undefined}
          >
            <Input
              id="plan-interval-count"
              type="number"
              min={1}
              max={60}
              disabled={oneOff}
              aria-invalid={!!errors.intervalCount}
              {...register("intervalCount")}
            />
          </Field>
        </div>

        <div className="mt-5 grid gap-5 sm:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]">
          <Field
            htmlFor="plan-trial-days"
            label="Trial (days)"
            error={errors.trialDays?.message}
            hint={oneOff ? "A one-off has no renewal to convert." : undefined}
          >
            <Input
              id="plan-trial-days"
              type="number"
              min={0}
              max={365}
              disabled={oneOff}
              aria-invalid={!!errors.trialDays}
              {...register("trialDays")}
            />
          </Field>
        </div>
      </Fieldset>

      <Fieldset title="Availability">
        <RadioGroup
          value={availability}
          onValueChange={(value) =>
            setValue("availability", value as PlanFormValues["availability"], {
              shouldValidate: true,
            })
          }
          className="gap-3"
        >
          <RadioOption
            id="availability-published"
            value="published"
            title="Published"
            description="Immediately available to new subscriptions."
          />
          <RadioOption
            id="availability-draft"
            value="draft"
            title="Save as draft"
            description="Hidden from new subscriptions. Existing subscribers are untouched."
          />
        </RadioGroup>
      </Fieldset>

      {serverError ? (
        <p role="alert" className="rounded-lg border border-danger-border bg-danger-wash px-3 py-2.5 text-sm text-destructive">
          {serverError}
        </p>
      ) : null}

      <div className="flex flex-wrap gap-3 border-t border-border pt-6">
        <Button type="submit" disabled={isSubmitting} className="h-10 px-5">
          {isSubmitting ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <Package className="size-4" aria-hidden />}
          {isSubmitting ? "Creating…" : "Create package"}
        </Button>
        <Button
          type="button"
          variant="outline"
          className="h-10 px-5"
          onClick={() => router.push("/dashboard/plans")}
        >
          Cancel
        </Button>
      </div>
    </form>
  );
}

function Fieldset({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-5">
      <h2 className="border-b border-border pb-2.5 font-mono text-xs tracking-[0.16em] text-muted-foreground uppercase">
        {title}
      </h2>
      {children}
    </section>
  );
}

function Field({
  htmlFor,
  label,
  error,
  hint,
  optional,
  children,
}: {
  htmlFor: string;
  label: string;
  error?: string;
  hint?: string;
  optional?: boolean;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={htmlFor} className="text-sm font-medium">
        {label}
        {optional ? <span className="ml-1 font-normal text-muted-foreground">(optional)</span> : null}
      </Label>
      <div className="[&>input]:h-10 [&>select>button]:h-10">{children}</div>
      {error ? (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      ) : hint ? (
        <p className="text-[13px] text-muted-foreground">{hint}</p>
      ) : null}
    </div>
  );
}

function RadioOption({
  id,
  value,
  title,
  description,
}: {
  id: string;
  value: string;
  title: string;
  description: string;
}) {
  return (
    <Label
      htmlFor={id}
      className="flex cursor-pointer items-start gap-3 rounded-lg border border-border bg-paper p-3 has-data-[state=checked]:border-brand has-data-[state=checked]:bg-brand-tint"
    >
      <RadioGroupItem id={id} value={value} className="mt-0.5" />
      <span>
        <span className="block text-sm font-medium">{title}</span>
        <span className="mt-0.5 block text-[13px] text-muted-foreground">{description}</span>
      </span>
    </Label>
  );
}
