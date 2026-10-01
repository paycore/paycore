"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import {
  ArrowLeft,
  ArrowRight,
  Check,
  CircleAlert,
  Loader2,
  Package,
  RefreshCw,
  UserPlus,
} from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Progress } from "@/components/ui/progress";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { CredentialField, credentialSchema } from "@/components/auth/credential-field";
import { apiGet, apiPost, newIdempotencyKey, ApiError } from "@/lib/api/client";
import { formatMoney, formatInterval, parseMajorUnits } from "@/lib/format";
import type { CredentialKind } from "@/lib/api/session";
import type { Payment, Plan, Subscription } from "@/lib/api/types";

/**
 * The guided first run.
 *
 * Every step performs a real write against the API — there is no local
 * "setup state" that later has to be reconciled with the server, so a
 * wizard that gets halfway and is abandoned leaves behind exactly as much as
 * an integration that got halfway and was abandoned: a customer, maybe a
 * package, and nothing else.
 *
 * Two details are load-bearing:
 *
 *   - The idempotency key for the subscription is minted once, when the step
 *     is first attempted, and reused if it is retried. That is what stops a
 *     dropped connection from creating two subscriptions.
 *   - Nothing reports success on the client's say-so. The step polls the
 *     payment until the provider has answered, and only then says the
 *     customer is set up.
 */

type StepKey = "credential" | "business" | "package" | "customer" | "subscribe" | "done";

const ALL_STEPS: StepKey[] = ["credential", "business", "package", "customer", "subscribe", "done"];

const STEP_META: Record<StepKey, { title: string; blurb: string; icon: ReactNode }> = {
  credential: {
    title: "Bring a credential",
    blurb: "The API verifies what you already have; it does not create an account for you.",
    icon: <Check className="size-4" aria-hidden />,
  },
  business: {
    title: "Where you bill from",
    blurb: "Defaults for the package and the customer you are about to create.",
    icon: <Check className="size-4" aria-hidden />,
  },
  package: {
    title: "Your first package",
    blurb: "What you sell. Price and interval are fixed once it is created.",
    icon: <Package className="size-4" aria-hidden />,
  },
  customer: {
    title: "Your first customer",
    blurb: "The billing account. Creation is idempotent on external_user_id.",
    icon: <UserPlus className="size-4" aria-hidden />,
  },
  subscribe: {
    title: "Take the first payment",
    blurb: "One call creates the subscription and starts the collection.",
    icon: <RefreshCw className="size-4" aria-hidden />,
  },
  done: {
    title: "You are set up",
    blurb: "Everything below came back from the API.",
    icon: <Check className="size-4" aria-hidden />,
  },
};

interface Draft {
  currency: string;
  country: string;
  plan?: { id: string; name: string; amount: number; currency: string; interval: string; count: number };
  customer?: { id: string; label: string };
  subscription?: { id: string; status: string; entitled: boolean; paymentId?: string };
}

export function OnboardingWizard({
  hasSession,
  sessionLabel,
}: {
  hasSession: boolean;
  sessionLabel?: string;
}) {
  const steps = hasSession ? ALL_STEPS.filter((step) => step !== "credential") : ALL_STEPS;

  const [index, setIndex] = useState(0);
  const [draft, setDraft] = useState<Draft>({ currency: "ZMW", country: "ZM" });
  const [subscriptionKey] = useState(() => newIdempotencyKey("onboarding"));

  const step = steps[index];
  const meta = STEP_META[step];

  function next() {
    setIndex((current) => Math.min(steps.length - 1, current + 1));
  }

  function back() {
    setIndex((current) => Math.max(0, current - 1));
  }

  return (
    <div className="mx-auto flex min-h-screen w-full max-w-3xl flex-col px-5 py-8 sm:px-8">
      <header className="flex items-center justify-between gap-4">
        <Link
          href="/"
          className="flex items-center gap-2.5 text-lg font-semibold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <span
            aria-hidden
            className="grid size-8 place-items-center rounded-lg bg-brand text-sm font-bold text-white"
          >
            p
          </span>
          paycore
        </Link>
        <Link
          href="/docs"
          className="text-sm text-muted-foreground transition-colors hover:text-brand-ink"
        >
          Read the docs
        </Link>
      </header>

      <div className="mt-10">
        <div className="flex items-center justify-between gap-4">
          <p className="font-mono text-xs tracking-[0.16em] text-muted-foreground uppercase">
            Step {index + 1} of {steps.length}
          </p>
          <p className="font-mono text-xs text-muted-foreground">
            {Math.round(((index + 1) / steps.length) * 100)}%
          </p>
        </div>
        <Progress value={((index + 1) / steps.length) * 100} className="mt-3 h-1.5" />
      </div>

      <main id="main" className="grow py-10">
        <div className="flex items-start gap-3">
          <span className="mt-1 grid size-9 shrink-0 place-items-center rounded-lg bg-brand-tint text-brand-ink">
            {meta.icon}
          </span>
          <div>
            <h1 className="text-[1.75rem] leading-tight font-semibold tracking-[-0.025em] text-balance">
              {meta.title}
            </h1>
            <p className="mt-1.5 max-w-xl text-[15px] leading-7 text-muted-foreground">
              {meta.blurb}
            </p>
          </div>
        </div>

        <div className="mt-8">
          {step === "credential" ? (
            <CredentialStep onDone={next} />
          ) : step === "business" ? (
            <BusinessStep
              currency={draft.currency}
              country={draft.country}
              onDone={(values) => {
                setDraft((current) => ({ ...current, ...values }));
                next();
              }}
            />
          ) : step === "package" ? (
            <PackageStep
              currency={draft.currency}
              onDone={(plan) => {
                setDraft((current) => ({ ...current, plan }));
                next();
              }}
            />
          ) : step === "customer" ? (
            <CustomerStep
              country={draft.country}
              currency={draft.currency}
              onDone={(customer) => {
                setDraft((current) => ({ ...current, customer }));
                next();
              }}
            />
          ) : step === "subscribe" ? (
            <SubscribeStep
              plan={draft.plan!}
              customer={draft.customer!}
              idempotencyKey={subscriptionKey}
              onDone={(subscription) => {
                setDraft((current) => ({ ...current, subscription }));
                next();
              }}
            />
          ) : (
            <DoneStep draft={draft} sessionLabel={sessionLabel} />
          )}
        </div>
      </main>

      <footer className="flex items-center justify-between gap-4 border-t border-border pt-6">
        <Button
          variant="ghost"
          onClick={back}
          disabled={index === 0}
          className="text-muted-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          Back
        </Button>

        <div className="flex items-center gap-3">
          {step === "subscribe" ? (
            <span className="hidden font-mono text-xs text-muted-foreground sm:inline">
              idempotency key set
            </span>
          ) : null}
          <Button asChild variant="outline">
            <Link href="/dashboard">Skip to the console</Link>
          </Button>
        </div>
      </footer>
    </div>
  );
}

// ---------------------------------------------------------------------------

function ErrorAlert({ message }: { message?: string | null }) {
  if (!message) return null;
  return (
    <p
      role="alert"
      className="flex items-start gap-2 rounded-lg border border-danger-border bg-danger-wash px-3 py-2.5 text-sm text-destructive"
    >
      <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
      {message}
    </p>
  );
}

function Field({
  htmlFor,
  label,
  error,
  hint,
  children,
}: {
  htmlFor: string;
  label: string;
  error?: string;
  hint?: string;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={htmlFor} className="text-sm font-medium">
        {label}
      </Label>
      {children}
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

function Panel({ children }: { children: ReactNode }) {
  return (
    <div className="rounded-xl border border-border bg-card px-5 py-6 ring-1 ring-foreground/5">
      {children}
    </div>
  );
}

// ---------------------------------------------------------------------------

function CredentialStep({ onDone }: { onDone: () => void }) {
  const [kind, setKind] = useState<CredentialKind>("api_key");
  const [serverError, setServerError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<{ credential: string }>({
    resolver: zodResolver(credentialSchema),
    defaultValues: { credential: "" },
  });

  async function submit(values: { credential: string }) {
    setBusy(true);
    setServerError(null);
    try {
      const response = await fetch("/api/session", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ credential: values.credential, kind }),
      });

      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as
          | { error?: { message?: string } }
          | null;
        setServerError(body?.error?.message ?? "That credential was rejected.");
        return;
      }

      onDone();
    } catch {
      setServerError("The sign-in request did not reach the server.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel>
      <form onSubmit={handleSubmit(submit)} noValidate className="flex flex-col gap-5">
        <CredentialField
          kind={kind}
          onKindChange={setKind}
          registration={register("credential")}
          error={errors.credential?.message}
          autoFocus
        />
        <ErrorAlert message={serverError} />

        <div className="flex flex-wrap items-center gap-3">
          <Button type="submit" disabled={busy} className="h-10 px-5">
            {busy ? <Loader2 className="size-4 animate-spin" aria-hidden /> : null}
            {busy ? "Checking…" : "Use this credential"}
            {!busy ? <ArrowRight className="size-4" aria-hidden /> : null}
          </Button>

          {process.env.NODE_ENV === "development" ? (
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setKind("api_key");
                const input = document.getElementById("credential") as HTMLInputElement | null;
                if (input) {
                  input.value = "paycore-dev-key";
                  input.dispatchEvent(new Event("input", { bubbles: true }));
                }
              }}
            >
              Use the development key
            </Button>
          ) : null}
        </div>

        <p className="border-t border-border pt-4 text-[13px] leading-6 text-muted-foreground">
          There is no sign-up here because the API does not have one: it verifies credentials
          rather than issuing them.{" "}
          <Link href="/docs/authentication" className="text-brand-ink hover:underline">
            How credentials work
          </Link>
          .
        </p>
      </form>
    </Panel>
  );
}

// ---------------------------------------------------------------------------

const businessSchema = z.object({
  currency: z.enum(["ZMW", "USD", "EUR", "GBP", "ZAR"]),
  country: z.string().min(2).max(2),
  label: z.string().max(80, "Keep it under 80 characters."),
});

type BusinessValues = z.infer<typeof businessSchema>;

function BusinessStep({
  currency,
  country,
  onDone,
}: {
  currency: string;
  country: string;
  onDone: (values: { currency: string; country: string; label: string }) => void;
}) {
  const {
    register,
    handleSubmit,
    control,
    setValue,
    formState: { errors },
  } = useForm<BusinessValues>({
    resolver: zodResolver(businessSchema),
    defaultValues: {
      currency: currency as BusinessValues["currency"],
      country,
      label: "",
    },
    mode: "onBlur",
  });

  const businessCurrency = useWatch({ control, name: "currency" });

  return (
    <Panel>
      <form
        onSubmit={handleSubmit((values) => onDone(values))}
        noValidate
        className="flex flex-col gap-5"
      >
        <Field
          htmlFor="business-label"
          label="What do you call it?"
          error={errors.label?.message}
          hint="For your own reference. Nothing on the API carries it — a customer is the billing account, not your company."
        >
          <Input id="business-label" placeholder="Kusaka Traders" {...register("label")} />
        </Field>

        <div className="grid gap-5 sm:grid-cols-2">
          <Field htmlFor="business-currency" label="Currency" error={errors.currency?.message}>
            <Select
              value={businessCurrency}
              onValueChange={(value) =>
                setValue("currency", value as BusinessValues["currency"], {
                  shouldValidate: true,
                })
              }
            >
              <SelectTrigger id="business-currency" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {["ZMW", "USD", "EUR", "GBP", "ZAR"].map((code) => (
                  <SelectItem key={code} value={code}>
                    {code}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          <Field
            htmlFor="business-country"
            label="Country"
            error={errors.country?.message}
            hint="Two-letter ISO code."
          >
            <Input id="business-country" maxLength={2} placeholder="ZM" {...register("country")} />
          </Field>
        </div>

        <div className="flex justify-end">
          <Button type="submit" className="h-10 px-5">
            Continue
            <ArrowRight className="size-4" aria-hidden />
          </Button>
        </div>
      </form>
    </Panel>
  );
}

// ---------------------------------------------------------------------------

const packageSchema = z.object({
  name: z.string().trim().min(3, "Give it a name of at least 3 characters.").max(120),
  amount: z
    .string()
    .trim()
    .regex(/^\d+([.,]\d{1,3})?$/, "Enter an amount such as 250 or 250.50.")
    .refine((value) => (parseMajorUnits(value) ?? 0) > 0, "The amount must be more than zero."),
  interval: z.enum(["MONTH", "WEEK", "YEAR", "DAY"]),
  intervalCount: z.string().regex(/^\d{1,3}$/, "Whole numbers only."),
});

type PackageValues = z.infer<typeof packageSchema>;

function PackageStep({
  currency,
  onDone,
}: {
  currency: string;
  onDone: (plan: NonNullable<Draft["plan"]>) => void;
}) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const {
    register,
    handleSubmit,
    control,
    setValue,
    formState: { errors },
  } = useForm<PackageValues>({
    resolver: zodResolver(packageSchema),
    defaultValues: { name: "Standard monthly", amount: "250", interval: "MONTH", intervalCount: "1" },
    mode: "onBlur",
  });

  const interval = useWatch({ control, name: "interval" });
  const typedAmount = useWatch({ control, name: "amount" });
  const preview = parseMajorUnits(typedAmount, currency);

  async function submit(values: PackageValues) {
    setBusy(true);
    setServerError(null);

    const amount = parseMajorUnits(values.amount, currency);
    if (amount === null) {
      setServerError("That amount could not be read.");
      setBusy(false);
      return;
    }

    try {
      const plan = await apiPost<Plan>("/api/v1/plans", {
        name: values.name,
        amount,
        currency,
        billing_interval: values.interval,
        billing_interval_count: Number(values.intervalCount),
        active: true,
      });

      onDone({
        id: plan.id,
        name: plan.name,
        amount: plan.amount,
        currency: plan.currency,
        interval: plan.billing_interval,
        count: plan.billing_interval_count,
      });
    } catch (caught) {
      setServerError(caught instanceof ApiError ? caught.message : "The package was not created.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel>
      <form onSubmit={handleSubmit(submit)} noValidate className="flex flex-col gap-5">
        <Field htmlFor="package-name" label="Name" error={errors.name?.message}>
          <Input id="package-name" aria-invalid={!!errors.name} {...register("name")} />
        </Field>

        <div className="grid gap-5 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
          <Field
            htmlFor="package-amount"
            label={`Amount (${currency})`}
            error={errors.amount?.message}
            hint={
              preview !== null
                ? `That is ${formatMoney(preview, currency)}.`
                : "Kwacha and ngwee, as a person would write it."
            }
          >
            <Input
              id="package-amount"
              inputMode="decimal"
              aria-invalid={!!errors.amount}
              {...register("amount")}
            />
          </Field>

          <Field htmlFor="package-interval" label="Billed" error={errors.interval?.message}>
            <Select
              value={interval}
              onValueChange={(value) =>
                setValue("interval", value as PackageValues["interval"], {
                  shouldValidate: true,
                })
              }
            >
              <SelectTrigger id="package-interval" className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="MONTH">Monthly</SelectItem>
                <SelectItem value="WEEK">Weekly</SelectItem>
                <SelectItem value="YEAR">Yearly</SelectItem>
                <SelectItem value="DAY">Daily</SelectItem>
              </SelectContent>
            </Select>
          </Field>
        </div>

        <Field
          htmlFor="package-count"
          label="Every"
          error={errors.intervalCount?.message}
          hint="3 with monthly bills quarterly."
        >
          <Input
            id="package-count"
            type="number"
            min={1}
            max={60}
            aria-invalid={!!errors.intervalCount}
            {...register("intervalCount")}
          />
        </Field>

        <ErrorAlert message={serverError} />

        <div className="flex justify-end">
          <Button type="submit" disabled={busy} className="h-10 px-5">
            {busy ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <Package className="size-4" aria-hidden />}
            {busy ? "Creating…" : "Create package"}
            {!busy ? <ArrowRight className="size-4" aria-hidden /> : null}
          </Button>
        </div>
      </form>
    </Panel>
  );
}

// ---------------------------------------------------------------------------

const customerSchema = z
  .object({
    externalUserId: z
      .string()
      .trim()
      .min(3, "Use at least 3 characters — this is the join key.")
      .max(120),
    email: z.string().trim().email("That does not look like an email address.").or(z.literal("")),
    phone: z.string().trim().max(32),
  })
  .refine((values) => values.email !== "" || values.phone !== "", {
    message: "Give an email or a phone number — the collector dials the phone.",
    path: ["phone"],
  });

type CustomerValues = z.infer<typeof customerSchema>;

function CustomerStep({
  country,
  currency,
  onDone,
}: {
  country: string;
  currency: string;
  onDone: (customer: NonNullable<Draft["customer"]>) => void;
}) {
  const [serverError, setServerError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<CustomerValues>({
    resolver: zodResolver(customerSchema),
    defaultValues: {
      externalUserId: "",
      email: "",
      phone: "",
    },
    mode: "onBlur",
  });

  async function submit(values: CustomerValues) {
    setBusy(true);
    setServerError(null);

    try {
      const customer = await apiPost<{ id: string; email?: string; external_user_id: string }>(
        "/api/v1/customers",
        {
          external_user_id: values.externalUserId,
          email: values.email || undefined,
          phone: values.phone || undefined,
          country,
          currency,
        },
      );

      onDone({
        id: customer.id,
        label: customer.email ?? customer.external_user_id,
      });
    } catch (caught) {
      setServerError(caught instanceof ApiError ? caught.message : "The customer was not created.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <Panel>
      <form onSubmit={handleSubmit(submit)} noValidate className="flex flex-col gap-5">
        <Field
          htmlFor="customer-external"
          label="External user id"
          error={errors.externalUserId?.message}
          hint="Whatever your own system already calls this person — for example user_42. Creating twice on the same id returns the same customer."
        >
          <Input
            id="customer-external"
            className="font-mono"
            placeholder="user_42"
            aria-invalid={!!errors.externalUserId}
            {...register("externalUserId")}
          />
        </Field>

        <div className="grid gap-5 sm:grid-cols-2">
          <Field htmlFor="customer-email" label="Email" error={errors.email?.message}>
            <Input
              id="customer-email"
              type="email"
              placeholder="ada@example.com"
              aria-invalid={!!errors.email}
              {...register("email")}
            />
          </Field>

          <Field
            htmlFor="customer-phone"
            label="Phone"
            error={errors.phone?.message}
            hint="Required if there is no email."
          >
            <Input
              id="customer-phone"
              type="tel"
              placeholder="+260970000042"
              className="font-mono"
              aria-invalid={!!errors.phone}
              {...register("phone")}
            />
          </Field>
        </div>

        <ErrorAlert message={serverError} />

        <div className="flex justify-end">
          <Button type="submit" disabled={busy} className="h-10 px-5">
            {busy ? <Loader2 className="size-4 animate-spin" aria-hidden /> : <UserPlus className="size-4" aria-hidden />}
            {busy ? "Creating…" : "Create customer"}
            {!busy ? <ArrowRight className="size-4" aria-hidden /> : null}
          </Button>
        </div>
      </form>
    </Panel>
  );
}

// ---------------------------------------------------------------------------

const TERMINAL: Payment["status"][] = [
  "SUCCEEDED",
  "FAILED",
  "CANCELED",
  "EXPIRED",
  "REFUNDED",
  "PARTIALLY_REFUNDED",
];

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

function SubscribeStep({
  plan,
  customer,
  idempotencyKey,
  onDone,
}: {
  plan: NonNullable<Draft["plan"]>;
  customer: NonNullable<Draft["customer"]>;
  idempotencyKey: string;
  onDone: (subscription: NonNullable<Draft["subscription"]>) => void;
}) {
  const router = useRouter();
  const [phase, setPhase] = useState<"idle" | "creating" | "confirming" | "failed">("idle");
  const [error, setError] = useState<string | null>(null);
  const [attempts, setAttempts] = useState(0);

  async function run() {
    setPhase("creating");
    setError(null);

    let paymentId: string | undefined;

    try {
      const created = await apiPost<{
        subscription: Subscription;
        payment_id?: string;
      }>(
        "/api/v1/subscriptions",
        { customer_id: customer.id, plan_id: plan.id },
        idempotencyKey,
      );

      paymentId = created.payment_id;
      setPhase("confirming");

      // Nothing on the client decides this is done. The provider does.
      let payment: Payment | undefined;
      if (paymentId) {
        for (let poll = 0; poll < 25; poll += 1) {
          await sleep(1500);
          payment = await apiGet<Payment>(`/api/v1/payments/${paymentId}`);
          if (payment && TERMINAL.includes(payment.status)) break;
        }
      }

      const confirmed = await apiGet<Subscription>(
        `/api/v1/subscriptions/${created.subscription.id}`,
      );

      if (payment && payment.status !== "SUCCEEDED" && confirmed.status !== "ACTIVE") {
        setAttempts((count) => count + 1);
        setPhase("failed");
        setError(
          `The provider reported ${payment.status.toLowerCase()}${
            payment.failure_code ? ` (${payment.failure_code})` : ""
          }. The subscription is ${confirmed.status.toLowerCase()} — a failed first payment is incomplete, not past due.`,
        );
        return;
      }

      router.refresh();
      onDone({
        id: confirmed.id,
        status: confirmed.status,
        entitled: confirmed.entitled,
        paymentId,
      });
    } catch (caught) {
      setAttempts((count) => count + 1);
      setPhase("failed");
      setError(
        caught instanceof ApiError
          ? caught.message
          : "The request never reached the API. Retrying reuses the same idempotency key, so it cannot double-charge.",
      );
    }
  }

  return (
    <div className="flex flex-col gap-5">
      <Panel>
        <dl className="grid gap-4 sm:grid-cols-2">
          <Summary term="Package" value={plan.name} detail={`${formatMoney(plan.amount, plan.currency)} · ${formatInterval(plan.interval, plan.count)}`} />
          <Summary term="Customer" value={customer.label} detail={customer.id} />
        </dl>

        <p className="mt-5 border-t border-border pt-4 text-sm leading-6 text-muted-foreground">
          One call creates the subscription <em>and</em> starts the collection. It comes back{" "}
          <code className="rounded border border-border bg-paper px-1.5 py-0.5 font-mono text-[13px] text-brand-ink">
            INCOMPLETE
          </code>{" "}
          — that is correct, not a failure. Nobody is entitled to anything until the provider
          confirms the money moved.
        </p>

        <div className="mt-5 flex flex-wrap items-center gap-3">
          <Button
            onClick={run}
            disabled={phase === "creating" || phase === "confirming"}
            className="h-10 px-5"
          >
            {phase === "creating" || phase === "confirming" ? (
              <Loader2 className="size-4 animate-spin" aria-hidden />
            ) : (
              <RefreshCw className="size-4" aria-hidden />
            )}
            {phase === "creating"
              ? "Creating…"
              : phase === "confirming"
                ? "Waiting for the provider…"
                : attempts > 0
                  ? "Try again"
                  : "Take the first payment"}
          </Button>

          {phase === "confirming" ? (
            <span className="text-sm text-muted-foreground">
              Polling <code className="font-mono text-[13px]">GET /payments/&#123;id&#125;</code>{" "}
              until it is terminal…
            </span>
          ) : null}
        </div>

        <ErrorAlert message={error ?? undefined} />
      </Panel>

      <p className="font-mono text-xs text-muted-foreground">
        Idempotency-Key: {idempotencyKey}
        {attempts > 0 ? ` · reused on ${attempts} retr${attempts === 1 ? "y" : "ies"}` : ""}
      </p>
    </div>
  );
}

function Summary({ term, value, detail }: { term: string; value: string; detail: string }) {
  return (
    <div>
      <dt className="font-mono text-[11px] tracking-[0.14em] text-muted-foreground uppercase">
        {term}
      </dt>
      <dd className="mt-1">
        <span className="block text-[15px] font-medium">{value}</span>
        <span className="block font-mono text-xs break-all text-muted-foreground">{detail}</span>
      </dd>
    </div>
  );
}

// ---------------------------------------------------------------------------

function DoneStep({ draft, sessionLabel }: { draft: Draft; sessionLabel?: string }) {
  const status = draft.subscription?.status ?? "UNKNOWN";

  return (
    <div className="flex flex-col gap-5">
      <Panel>
        <div className="flex items-start gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-full bg-success-wash text-success">
            <Check className="size-5" aria-hidden />
          </span>
          <div>
            <p className="text-[15px] font-medium">The first subscription is {status}</p>
            <p className="mt-1 text-sm leading-6 text-muted-foreground">
              {draft.subscription?.entitled
                ? "The customer is entitled to the plan — the provider confirmed the money."
                : "Entitlement follows the provider's confirmation, not this screen."}
            </p>
          </div>
        </div>

        <dl className="mt-5 grid gap-4 border-t border-border pt-4 sm:grid-cols-2">
          <Summary term="Package" value={draft.plan?.name ?? "—"} detail={draft.plan?.id ?? ""} />
          <Summary term="Customer" value={draft.customer?.label ?? "—"} detail={draft.customer?.id ?? ""} />
          <Summary
            term="Subscription"
            value={draft.subscription?.status ?? "—"}
            detail={draft.subscription?.id ?? ""}
          />
          <Summary term="Signed in as" value={sessionLabel ?? "this session"} detail="/api/v1" />
        </dl>
      </Panel>

      <div className="flex flex-wrap gap-3">
        <Button asChild className="h-10 px-5">
          <Link href="/dashboard">
            Open the console
            <ArrowRight className="size-4" aria-hidden />
          </Link>
        </Button>
        <Button asChild variant="outline" className="h-10 px-5">
          <Link href="/dashboard/customers">See the customer</Link>
        </Button>
        <Button asChild variant="outline" className="h-10 px-5">
          <Link href="/docs/quickstart">Read the quickstart</Link>
        </Button>
      </div>
    </div>
  );
}
