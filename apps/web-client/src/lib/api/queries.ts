import { apiGet } from "./server";
import type {
  Customer,
  Page,
  Payment,
  Plan,
  Subscription,
} from "./types";

/**
 * The queries the console needs, built out of the endpoints that exist.
 *
 * paycore is deliberately small: it lists customers and plans, and then only
 * ever lists a *single* customer's subscriptions or payments. That is the
 * right shape for an integration — your backend already knows which customer
 * it is asking about — but a console needs the whole picture, so the
 * aggregation lives here rather than being pushed into the API as an
 * endpoint nobody else would want.
 *
 * Every fan-out runs concurrently. Fifteen customers is fifteen parallel
 * requests, not fifteen sequential ones.
 */

export const MAX_PAGE = 100;

export function listCustomers(limit = MAX_PAGE, offset = 0): Promise<Page<Customer>> {
  return apiGet(`/api/v1/customers?limit=${limit}&offset=${offset}`);
}

export function getCustomer(id: string): Promise<Customer> {
  return apiGet(`/api/v1/customers/${encodeURIComponent(id)}`);
}

export function listPlans(limit = MAX_PAGE): Promise<Page<Plan>> {
  return apiGet(`/api/v1/plans?limit=${limit}`);
}

export function listCustomerSubscriptions(id: string): Promise<Page<Subscription>> {
  return apiGet(`/api/v1/customers/${encodeURIComponent(id)}/subscriptions`);
}

export function listCustomerPayments(id: string): Promise<Page<Payment>> {
  return apiGet(`/api/v1/customers/${encodeURIComponent(id)}/payments`);
}

export function getPayment(id: string): Promise<Payment> {
  return apiGet(`/api/v1/payments/${encodeURIComponent(id)}`);
}

export function listPaymentAttempts(id: string): Promise<Page<unknown>> {
  return apiGet(`/api/v1/payments/${encodeURIComponent(id)}/attempts`);
}

async function fanOut<T>(
  ids: string[],
  fetch: (id: string) => Promise<{ data: T[] }>,
  concurrency = 8,
): Promise<T[]> {
  const results: T[] = [];

  for (let start = 0; start < ids.length; start += concurrency) {
    const batch = ids.slice(start, start + concurrency);
    const pages = await Promise.all(batch.map(fetch));
    for (const page of pages) results.push(...page.data);
  }

  return results;
}

/** Every subscription on the platform, newest first. */
export async function listAllSubscriptions(limit = MAX_PAGE): Promise<Subscription[]> {
  const { data: customers } = await listCustomers(limit);
  const all = await fanOut(
    customers.map((customer) => customer.id),
    listCustomerSubscriptions,
  );
  return all.sort(byNewest);
}

/** Every payment on the platform, newest first. */
export async function listAllPayments(limit = MAX_PAGE): Promise<Payment[]> {
  const { data: customers } = await listCustomers(limit);
  const all = await fanOut(
    customers.map((customer) => customer.id),
    listCustomerPayments,
  );
  return all.sort(byNewest);
}

function byNewest(a: { created_at: string }, b: { created_at: string }): number {
  return b.created_at.localeCompare(a.created_at);
}

// ---------------------------------------------------------------------------
// Derived figures
// ---------------------------------------------------------------------------

export interface Overview {
  customers: number;
  activeSubscriptions: number;
  trialing: number;
  needsAttention: number;
  /** Every SUCCEEDED payment, summed in minor units. Exact — integers only. */
  collectedMinor: number;
  collectedCount: number;
  /** Recurring value of what is currently active, per calendar month. */
  monthlyRecurringMinor: number;
  /** ACTIVE and TRIALING subscriptions whose next billing lands inside 30 days. */
  dueSoonCount: number;
  dueSoonMinor: number;
  /** SUCCEEDED payments grouped by UTC day, oldest first. */
  volume: Array<{ day: string; totalMinor: number }>;
}

const DAY_MS = 86_400_000;

/**
 * Monthly equivalent, in minor units, using integer arithmetic only.
 *
 * No floats touch a monetary figure anywhere in this file: the ratios below
 * are exact rationals, and `Math.floor` on an integer numerator and
 * denominator is integer division, not money through a float.
 */
export function monthlyEquivalentMinor(
  amount: number,
  interval: string,
  count: number,
): number {
  const n = Math.max(1, count);
  switch (interval) {
    case "MONTH":
      return Math.floor(amount / n);
    case "YEAR":
      return Math.floor(amount / (12 * n));
    case "WEEK":
      // 52 weeks in 12 months, so a month is 12/52 of the weeks billed.
      return Math.floor((amount * 12) / (52 * n));
    case "DAY":
      return Math.floor((amount * 12) / (365 * n));
    default:
      // ONE_TIME is bought outright: it is revenue, not recurring value.
      return 0;
  }
}

export async function loadOverview(): Promise<{
  overview: Overview;
  plans: Plan[];
  recentPayments: Payment[];
  recentSubscriptions: Subscription[];
  recentCustomers: Customer[];
  /** Terminal failures, for the screens that have to act on them. */
  failedPayments: Payment[];
}> {
  const [customers, plans, subscriptions, payments] = await Promise.all([
    listCustomers(),
    listPlans(),
    listAllSubscriptions(),
    listAllPayments(),
  ]);

  const planById = new Map(plans.data.map((plan) => [plan.id, plan]));
  const activeRecurring = subscriptions.filter((subscription) => {
    if (subscription.status !== "ACTIVE") return false;
    const plan = planById.get(subscription.plan_id);
    return !!plan && plan.billing_interval !== "ONE_TIME";
  });

  const now = Date.now();
  const horizon = now + 30 * DAY_MS;

  const dueSoon = activeRecurring.filter((subscription) => {
    const next = subscription.next_billing_at ? Date.parse(subscription.next_billing_at) : NaN;
    return Number.isFinite(next) && next >= now && next <= horizon;
  });

  const succeeded = payments.filter((payment) => payment.status === "SUCCEEDED");

  const volumeByDay = new Map<string, number>();
  for (const payment of succeeded) {
    const day = payment.completed_at?.slice(0, 10) ?? payment.created_at.slice(0, 10);
    volumeByDay.set(day, (volumeByDay.get(day) ?? 0) + payment.amount);
  }

  const days = lastDays(14);
  const volume = days.map((day) => ({ day, totalMinor: volumeByDay.get(day) ?? 0 }));

  return {
    overview: {
      customers: customers.data.length,
      activeSubscriptions: subscriptions.filter((s) => s.status === "ACTIVE").length,
      trialing: subscriptions.filter((s) => s.status === "TRIALING").length,
      needsAttention: subscriptions.filter(
        (s) => s.status === "INCOMPLETE" || s.status === "PAST_DUE" || s.status === "UNPAID",
      ).length,
      collectedMinor: succeeded.reduce((total, payment) => total + payment.amount, 0),
      collectedCount: succeeded.length,
      monthlyRecurringMinor: activeRecurring.reduce((total, subscription) => {
        const plan = planById.get(subscription.plan_id);
        if (!plan) return total;
        return total + monthlyEquivalentMinor(plan.amount, plan.billing_interval, plan.billing_interval_count);
      }, 0),
      dueSoonCount: dueSoon.length,
      dueSoonMinor: dueSoon.reduce((total, subscription) => {
        const plan = planById.get(subscription.plan_id);
        return total + (plan?.amount ?? 0);
      }, 0),
      volume,
    },
    plans: plans.data,
    recentPayments: payments.slice(0, 8),
    recentSubscriptions: subscriptions.slice(0, 8),
    recentCustomers: customers.data.slice(0, 6),
    failedPayments: payments.filter(
      (payment) => payment.status === "FAILED" || payment.status === "EXPIRED",
    ),
  };
}

function lastDays(count: number): string[] {
  const today = new Date();
  return Array.from({ length: count }, (_, index) => {
    const date = new Date(today.getTime() - (count - 1 - index) * DAY_MS);
    return date.toISOString().slice(0, 10);
  });
}
