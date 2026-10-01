/**
 * Seeds the local stack with data worth looking at.
 *
 * Everything here goes through the public API — there is no privileged path,
 * so what this script can do, any integration can do. Run it against a
 * database you are happy to fill:
 *
 *   bun run --filter web-client seed
 *
 * It is safe to re-run: customers are idempotent on `external_user_id`,
 * plans are looked up by name first, and every subscription carries a
 * deterministic `Idempotency-Key`, so a retry returns the original instead
 * of charging twice.
 *
 * Amount endings are meaningful — the Lipila stub picks its outcome from
 * them, which is how the unhappy paths below get produced without touching
 * configuration:
 *
 *   99  transient failure, scheduled for a retry
 *   98  permanent failure, no retry
 *   97  never confirmed, so it is still PROCESSING
 *
 * Two states cannot be produced this way, because they only exist while the
 * provider is not answering:
 *
 *   docker compose -f docker-compose.yml -f docker-compose.local.yml stop stub
 *   bun scripts/seed.ts --incomplete
 *   docker compose -f docker-compose.yml -f docker-compose.local.yml start stub
 *
 * The first run leaves one subscription INCOMPLETE, which is what a failed
 * *first* payment looks like — never PAST_DUE, because it was never active.
 */

const INCOMPLETE = process.argv.includes("--incomplete");

const API = process.env.PAYCORE_API_URL ?? "http://localhost:8090/api/v1";
const KEY = process.env.PAYCORE_API_KEY ?? "paycore-dev-key";

const log = (...args: unknown[]) => console.log(...args);

class SeedError extends Error {}

async function request<T>(
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("X-Api-Key", KEY);
  if (init.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(`${API}${path}`, { ...init, headers });
  const text = await response.text();
  const body = text ? (JSON.parse(text) as T) : (undefined as T);

  if (!response.ok) {
    const message =
      body && typeof body === "object" && "error" in body
        ? JSON.stringify((body as { error: unknown }).error)
        : text;
    throw new SeedError(`${init.method ?? "GET"} ${path} → ${response.status} ${message}`);
  }

  return body as T;
}

// ---------------------------------------------------------------------------
// Types, mirroring apps/backend-go/api/openapi/openapi.yaml
// ---------------------------------------------------------------------------

interface Customer {
  id: string;
  external_user_id: string;
  email?: string;
  phone?: string;
  country?: string;
  currency?: string;
  status: string;
  created_at: string;
}

interface Plan {
  id: string;
  name: string;
  description?: string;
  amount: number;
  currency: string;
  billing_interval: string;
  billing_interval_count: number;
  trial_days: number;
  active: boolean;
}

interface Subscription {
  id: string;
  customer_id: string;
  plan_id: string;
  status: string;
  entitled: boolean;
}

interface Payment {
  id: string;
  status: string;
  amount: number;
  attempt_count?: number;
}

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

// ---------------------------------------------------------------------------
// The catalogue
// ---------------------------------------------------------------------------

const PLANS: Array<Partial<Plan> & { name: string; amount: number; billing_interval: string }> = [
  {
    name: "Standard monthly",
    description: "The everyday package: one location, unlimited collections.",
    amount: 25000,
    currency: "ZMW",
    billing_interval: "MONTH",
    billing_interval_count: 1,
    active: true,
  },
  {
    name: "Premium monthly",
    description: "Everything in Standard plus reconciliation exports.",
    amount: 75000,
    currency: "ZMW",
    billing_interval: "MONTH",
    billing_interval_count: 1,
    active: true,
  },
  {
    name: "Business quarterly",
    description: "Billed every three months for established shops.",
    amount: 195000,
    currency: "ZMW",
    billing_interval: "MONTH",
    billing_interval_count: 3,
    active: true,
  },
  {
    name: "Annual — two months free",
    description: "Twelve months, paid once a year.",
    amount: 250000,
    currency: "ZMW",
    billing_interval: "YEAR",
    billing_interval_count: 1,
    active: true,
  },
  {
    name: "Market stall weekly",
    description: "For traders who bill by the week.",
    amount: 7500,
    currency: "ZMW",
    billing_interval: "WEEK",
    billing_interval_count: 1,
    active: true,
  },
  {
    name: "Day pass",
    description: "Bought once, never renews. Entitlement is granted outright.",
    amount: 5000,
    currency: "ZMW",
    billing_interval: "ONE_TIME",
    billing_interval_count: 1,
    active: true,
  },
  {
    name: "Enterprise — 14 day trial",
    description: "Trial converts to a paid subscription on day 15.",
    amount: 400000,
    currency: "ZMW",
    billing_interval: "MONTH",
    billing_interval_count: 1,
    trial_days: 14,
    active: true,
  },
  {
    name: "Weekend market",
    description: "Half-built: no description, not yet published.",
    amount: 12000,
    currency: "ZMW",
    billing_interval: "DAY",
    billing_interval_count: 2,
    active: false,
  },
];

const CUSTOMERS: Array<Partial<Customer> & { external_user_id: string; email: string }> = [
  { external_user_id: "user_01", email: "ada@example.com", phone: "+260970000001", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_02", email: "chanda@example.com", phone: "+260970000002", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_03", email: "mutinta@example.com", phone: "+260970000003", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_04", email: "natalie@example.com", phone: "+260970000004", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_05", email: "bemmy@example.com", phone: "+260970000005", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_06", email: "kondwani@example.com", phone: "+260970000006", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_07", email: "ruth@example.com", phone: "+260970000007", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_08", email: "fumo@example.com", phone: "+260970000008", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_09", email: "zulu@example.com", phone: "+260970000009", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_10", email: "kabwe@example.com", phone: "+260970000010", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_11", email: "ngosa@example.com", phone: "+260970000011", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_12", email: "lydia@example.com", phone: "+260970000012", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_13", email: "sampa@example.com", phone: "+260970000013", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_14", email: "wina@example.com", phone: "+260970000014", country: "ZM", currency: "ZMW" },
  { external_user_id: "user_15", email: "kenny@example.com", phone: "+260970000015", country: "ZM", currency: "ZMW" },
];

async function ensurePlans(): Promise<Map<string, Plan>> {
  const existing = await request<{ data: Plan[] }>("/plans?limit=100");
  const byName = new Map(existing.data.map((plan) => [plan.name, plan]));
  const result = new Map<string, Plan>();

  for (const plan of PLANS) {
    const found = byName.get(plan.name);
    if (found) {
      result.set(plan.name, found);
      continue;
    }
    const created = await request<Plan>("/plans", {
      method: "POST",
      body: JSON.stringify(plan),
    });
    result.set(plan.name, created);
    log(`  plan    ${created.name.padEnd(28)} ${created.amount} ${created.currency}`);
  }

  return result;
}

async function ensureCustomers(): Promise<Customer[]> {
  const existing = await request<{ data: Customer[] }>("/customers?limit=100");
  const byExternal = new Map(existing.data.map((c) => [c.external_user_id, c]));
  const result: Customer[] = [];

  for (const customer of CUSTOMERS) {
    const found = byExternal.get(customer.external_user_id);
    if (found) {
      result.push(found);
      continue;
    }
    const created = await request<Customer>("/customers", {
      method: "POST",
      body: JSON.stringify(customer),
    });
    result.push(created);
  }

  log(`  customers ${result.length} ready`);
  return result;
}

/**
 * (customer, plan) pairs that should end up subscribed. The plan decides
 * whether this is a recurring subscription or a one-off purchase, and the
 * trial plan never takes a payment up front.
 */
const SUBSCRIPTIONS: Array<{ customer: number; plan: string; key: string }> = [
  { customer: 0, plan: "Standard monthly", key: "seed-sub-01" },
  { customer: 1, plan: "Standard monthly", key: "seed-sub-02" },
  { customer: 2, plan: "Premium monthly", key: "seed-sub-03" },
  { customer: 3, plan: "Business quarterly", key: "seed-sub-04" },
  { customer: 4, plan: "Market stall weekly", key: "seed-sub-05" },
  { customer: 5, plan: "Standard monthly", key: "seed-sub-06" },
  { customer: 6, plan: "Annual — two months free", key: "seed-sub-07" },
  { customer: 7, plan: "Premium monthly", key: "seed-sub-08" },
  { customer: 8, plan: "Day pass", key: "seed-sub-09" },
  { customer: 9, plan: "Standard monthly", key: "seed-sub-10" },
  { customer: 10, plan: "Enterprise — 14 day trial", key: "seed-sub-11" },
  { customer: 11, plan: "Market stall weekly", key: "seed-sub-12" },
  { customer: 12, plan: "Business quarterly", key: "seed-sub-13" },
  { customer: 13, plan: "Premium monthly", key: "seed-sub-14" },
];

async function createSubscriptions(customers: Customer[], plans: Map<string, Plan>) {
  const wanted = INCOMPLETE
    ? [...SUBSCRIPTIONS, { customer: 14, plan: "Standard monthly", key: "seed-sub-15" }]
    : SUBSCRIPTIONS;
  let created = 0;

  for (const entry of wanted) {
    const customer = customers[entry.customer];
    const plan = plans.get(entry.plan);
    if (!customer || !plan) throw new SeedError(`missing seed data for ${entry.key}`);

    try {
      await request<{ subscription: Subscription; payment_id?: string }>(
        "/subscriptions",
        {
          method: "POST",
          headers: { "Idempotency-Key": entry.key },
          body: JSON.stringify({ customer_id: customer.id, plan_id: plan.id }),
        },
      );
      created += 1;
    } catch (error) {
      // A duplicate key is the script being re-run, not a failure.
      if (error instanceof SeedError && error.message.includes("idempotency")) continue;
      // With the provider stopped the API creates the subscription and then
      // fails to open the payment, which is exactly the state we asked for.
      if (INCOMPLETE) {
        log(`  ${entry.key}: provider unavailable, subscription left INCOMPLETE`);
        continue;
      }
      throw error;
    }
  }

  log(`  subscriptions ${created} created, waiting for the provider to confirm`);
  // The stub confirms after STUB_CONFIRM_DELAY (2s by default); the webhook
  // is what moves these out of INCOMPLETE.
  await wait(4000);
}

/**
 * One-off charges against the first customer. These are ordinary invoices,
 * which is why the amounts are ordinary — the stub reads their last two
 * digits to decide what happens, so three of them walk the unhappy paths.
 */
const ONE_OFFS: Array<{ amount: number; description: string }> = [
  { amount: 4995, description: "Invoice 1042 — POS rental, September" },
  { amount: 1498, description: "Invoice 1043 — installation" },
  { amount: 2397, description: "Invoice 1044 — training day" },
  { amount: 9999, description: "Invoice 1045 — annual licence" },
];

async function createOneOffs(customer: Customer) {
  for (const [index, charge] of ONE_OFFS.entries()) {
    try {
      const payment = await request<Payment>("/payments", {
        method: "POST",
        headers: { "Idempotency-Key": `seed-payment-${index + 1}` },
        body: JSON.stringify({
          customer_id: customer.id,
          amount: charge.amount,
          currency: "ZMW",
          payment_type: "ONE_TIME",
          description: charge.description,
        }),
      });
      log(`  payment  ${charge.description.padEnd(40)} ${payment.status}`);
    } catch (error) {
      if (error instanceof SeedError && error.message.includes("idempotency")) continue;
      throw error;
    }
  }
}

/**
 * One subscription cancelled outright, so the console has a row that is not
 * merely active. This does not refund the payment behind it.
 */
async function cancelOne(customers: Customer[]) {
  const target = await request<{ data: Subscription[] }>(
    `/customers/${customers[13].id}/subscriptions`,
  );
  const open = target.data.find((s) => s.status === "ACTIVE");
  if (!open) return;

  await request<Subscription>(`/subscriptions/${open.id}/cancel`, {
    method: "POST",
    body: JSON.stringify({ at_period_end: false, reason: "Customer moved abroad" }),
  });
  log("  cancelled one subscription");
}

async function main() {
  log(`Seeding ${API}${INCOMPLETE ? " (provider stopped — expecting INCOMPLETE)" : ""}`);

  const plans = await ensurePlans();
  const customers = await ensureCustomers();
  await createSubscriptions(customers, plans);

  if (INCOMPLETE) {
    log(
      "Done. The last subscription is INCOMPLETE with no confirmed payment; " +
        "start the stub again when you want live collections.",
    );
    return;
  }

  await createOneOffs(customers[0]);
  await cancelOne(customers);

  log("Done.");
}

main().catch((error) => {
  console.error(error instanceof Error ? error.message : error);
  process.exit(1);
});
