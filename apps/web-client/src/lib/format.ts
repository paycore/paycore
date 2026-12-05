import type {
  CustomerStatus,
  MinorUnits,
  PaymentStatus,
  SubscriptionStatus,
} from "./api/types";

/**
 * Display formatting.
 *
 * The one rule that matters: money never passes through a float. An amount
 * arrives as an integer of minor units and is split into its digits with
 * string operations, so `2500001` cannot quietly become `25000.01` on the
 * way to the screen.
 */

const CURRENCY_SYMBOLS: Record<string, string> = {
  ZMW: "K",
  USD: "$",
  EUR: "€",
  GBP: "£",
  ZAR: "R",
  NGN: "₦",
  KES: "KSh",
  TZS: "TSh",
};

/** Minor units per major unit — 100 for almost everything, 1000 for KWD/BHD. */
const MINOR_DIGITS: Record<string, number> = {
  BHD: 3,
  IQD: 3,
  JOD: 3,
  KWD: 3,
  OMR: 3,
  TND: 3,
};

export function minorDigits(currency: string): number {
  return MINOR_DIGITS[currency.toUpperCase()] ?? 2;
}

/** `25000, ZMW` → `K250.00`. Exact, and locale-agnostic on purpose. */
export function formatMoney(amount: MinorUnits, currency = "ZMW"): string {
  const digits = minorDigits(currency);
  const symbol = CURRENCY_SYMBOLS[currency.toUpperCase()] ?? `${currency.toUpperCase()} `;

  const negative = amount < 0;
  const digitsOnly = String(Math.abs(amount)).padStart(digits + 1, "0");
  const major = digitsOnly.slice(0, digitsOnly.length - digits).replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  const minor = digitsOnly.slice(digitsOnly.length - digits);

  return `${negative ? "−" : ""}${symbol}${major}.${minor}`;
}

/** The same amount without a symbol, for a column that has one anyway. */
export function formatAmountOnly(amount: MinorUnits, currency = "ZMW"): string {
  return formatMoney(amount, currency).replace(/^[A-Za-z$€£₦]+\s*/, "");
}

/**
 * What a person types, back into minor units.
 *
 * `"250"` → `25000`, `"250.5"` → `25050`, `"250.55"` → `25055`. Split on
 * the separator and parse the two halves as integers: no `parseFloat`, no
 * `* 100`, and therefore no `250.01 * 100 === 25000.999999999996`.
 */
export function parseMajorUnits(value: string, currency = "ZMW"): MinorUnits | null {
  const cleaned = value.trim().replace(/\s/g, "").replace(",", ".");
  if (!/^\d+(\.\d{1,3})?$/.test(cleaned)) return null;

  const digits = minorDigits(currency);
  const [whole, fraction = ""] = cleaned.split(".");
  const padded = `${fraction}${"0".repeat(digits)}`.slice(0, digits);

  const major = Number.parseInt(whole, 10);
  const minor = padded ? Number.parseInt(padded, 10) : 0;
  if (!Number.isFinite(major) || !Number.isFinite(minor)) return null;

  return major * 10 ** digits + minor;
}

/** `K250.00` per month → `K250.00 / month`. */
const INTERVAL_LABEL: Record<string, string> = {
  ONE_TIME: "one-time",
  DAY: "day",
  WEEK: "week",
  MONTH: "month",
  YEAR: "year",
};

export function formatInterval(interval: string, count = 1): string {
  if (interval === "ONE_TIME") return INTERVAL_LABEL.ONE_TIME;
  if (count === 1) return `per ${INTERVAL_LABEL[interval] ?? interval.toLowerCase()}`;
  const plural =
    interval === "DAY" ? "days" : interval === "WEEK" ? "weeks" : interval === "MONTH" ? "months" : "years";
  return `every ${count} ${plural}`;
}

const DATE = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric" });
const TIME = new Intl.DateTimeFormat("en-GB", { hour: "2-digit", minute: "2-digit", hour12: false });

export function formatDate(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "—" : DATE.format(date);
}

export function formatDateTime(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";
  return `${DATE.format(date)}, ${TIME.format(date)}`;
}

const RELATIVE = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
const RELATIVE_UNITS: Array<[Intl.RelativeTimeFormatUnit, number]> = [
  ["second", 60],
  ["minute", 60],
  ["hour", 24],
  ["day", 7],
  ["week", 4.35],
  ["month", 12],
  ["year", Number.POSITIVE_INFINITY],
];

/** "3 minutes ago". Falls back to an absolute date past a year. */
export function formatRelative(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";

  let seconds = (date.getTime() - Date.now()) / 1000;
  for (const [unit, span] of RELATIVE_UNITS) {
    if (Math.abs(seconds) < span) return RELATIVE.format(Math.round(seconds), unit);
    seconds /= span;
  }
  return formatDate(value);
}

/** How long until a date, for `next_billing_at` and retry schedules. */
export function formatIn(value?: string | null): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";

  const days = Math.round((date.getTime() - Date.now()) / 86_400_000);
  if (days === 0) return "today";
  if (days === 1) return "tomorrow";
  if (days > 1) return `in ${days} days`;
  if (days === -1) return "yesterday";
  return `${Math.abs(days)} days ago`;
}

// ---------------------------------------------------------------------------
// Status
// ---------------------------------------------------------------------------

export type Tone = "success" | "warning" | "danger" | "neutral" | "brand";

export interface StatusAppearance {
  label: string;
  tone: Tone;
  /** One line explaining what the state means, for tooltips and empty states. */
  hint?: string;
}

const SUBSCRIPTION: Record<SubscriptionStatus, StatusAppearance> = {
  INCOMPLETE: {
    label: "Incomplete",
    tone: "warning",
    hint: "Waiting for the provider to confirm the first payment.",
  },
  TRIALING: { label: "Trialing", tone: "brand", hint: "In a trial; nothing has been collected yet." },
  ACTIVE: { label: "Active", tone: "success", hint: "Paid up and entitled." },
  PAST_DUE: {
    label: "Past due",
    tone: "warning",
    hint: "A renewal failed. Inside the grace period the customer keeps working.",
  },
  CANCELED: { label: "Canceled", tone: "neutral" },
  EXPIRED: { label: "Expired", tone: "neutral" },
  PAUSED: { label: "Paused", tone: "warning" },
  UNPAID: { label: "Unpaid", tone: "danger" },
  SUSPENDED: { label: "Suspended", tone: "danger" },
};

const PAYMENT: Record<PaymentStatus, StatusAppearance> = {
  PENDING: { label: "Pending", tone: "neutral" },
  PROCESSING: { label: "Processing", tone: "warning", hint: "Sent to the provider, no answer yet." },
  SUCCEEDED: { label: "Succeeded", tone: "success" },
  FAILED: { label: "Failed", tone: "danger" },
  CANCELED: { label: "Canceled", tone: "neutral" },
  EXPIRED: { label: "Expired", tone: "neutral" },
  REFUNDED: { label: "Refunded", tone: "neutral" },
  PARTIALLY_REFUNDED: { label: "Partially refunded", tone: "neutral" },
};

const CUSTOMER: Record<CustomerStatus, StatusAppearance> = {
  ACTIVE: { label: "Active", tone: "success" },
  INACTIVE: { label: "Inactive", tone: "neutral" },
  BLOCKED: { label: "Blocked", tone: "danger" },
};

export function subscriptionStatus(status: SubscriptionStatus): StatusAppearance {
  return SUBSCRIPTION[status] ?? { label: status, tone: "neutral" };
}

export function paymentStatus(status: PaymentStatus): StatusAppearance {
  return PAYMENT[status] ?? { label: status, tone: "neutral" };
}

export function customerStatus(status: CustomerStatus): StatusAppearance {
  return CUSTOMER[status] ?? { label: status, tone: "neutral" };
}

/** `INITIAL_SUBSCRIPTION` → `Initial subscription`, for column headings. */
export function humanize(value: string): string {
  return value
    .toLowerCase()
    .split("_")
    .map((word, index) => (index === 0 ? word[0].toUpperCase() + word.slice(1) : word))
    .join(" ");
}

/** `cus_01M3T…K7R3P` → `cus_01M3T…`, for tables where the id is context. */
export function shortenId(id: string, keep = 11): string {
  if (id.length <= keep + 4) return id;
  return `${id.slice(0, keep)}…`;
}

/**
 * How many payments have a retry scheduled inside the next window.
 *
 * Lives here rather than inline in a page because a component must be
 * idempotent, and "now" is the one thing it cannot compute for itself.
 */
export function countRetriesDueWithin(
  payments: Array<{ next_retry_at?: string }>,
  windowMs: number,
): number {
  const now = Date.now();
  return payments.filter((payment) => {
    if (!payment.next_retry_at) return false;
    const at = Date.parse(payment.next_retry_at);
    return Number.isFinite(at) && at >= now && at <= now + windowMs;
  }).length;
}
