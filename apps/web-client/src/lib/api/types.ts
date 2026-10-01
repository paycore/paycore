/**
 * The wire contract, transcribed from
 * `apps/backend-go/api/openapi/openapi.yaml`.
 *
 * Two rules from that document are encoded in the types themselves rather
 * than left to a comment, because they are the ones a type-checker can
 * actually enforce:
 *
 *   - Money is an integer count of minor units plus a currency, and the two
 *     always travel together. `amount` is never a float.
 *   - Statuses are closed sets. The backend owns the transition table; this
 *     file only reflects it, so a status that does not exist fails to compile
 *     rather than silently rendering a blank badge.
 */

export type Currency = string;

/** Integer minor units. 25000 with currency ZMW is K250.00. */
export type MinorUnits = number;

export type CustomerStatus = "ACTIVE" | "INACTIVE" | "BLOCKED";

export interface Customer {
  id: string;
  external_user_id: string;
  email?: string;
  phone?: string;
  country?: string;
  currency?: Currency;
  status: CustomerStatus;
  metadata?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export type BillingInterval = "ONE_TIME" | "DAY" | "WEEK" | "MONTH" | "YEAR";

export interface Plan {
  id: string;
  name: string;
  description?: string;
  amount: MinorUnits;
  currency: Currency;
  billing_interval: BillingInterval;
  billing_interval_count: number;
  trial_days: number;
  active: boolean;
  metadata?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export type SubscriptionStatus =
  | "INCOMPLETE"
  | "TRIALING"
  | "ACTIVE"
  | "PAST_DUE"
  | "CANCELED"
  | "EXPIRED"
  | "PAUSED"
  | "UNPAID"
  | "SUSPENDED";

export interface Subscription {
  id: string;
  customer_id: string;
  plan_id: string;
  status: SubscriptionStatus;
  /** True for ACTIVE, TRIALING and PAST_DUE inside its grace period. */
  entitled: boolean;
  started_at?: string;
  current_period_start?: string;
  current_period_end?: string;
  next_billing_at?: string;
  trial_end_at?: string;
  cancel_at_period_end: boolean;
  canceled_at?: string;
  grace_ends_at?: string;
  metadata?: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export type PaymentStatus =
  | "PENDING"
  | "PROCESSING"
  | "SUCCEEDED"
  | "FAILED"
  | "CANCELED"
  | "EXPIRED"
  | "REFUNDED"
  | "PARTIALLY_REFUNDED";

export type PaymentType =
  | "INITIAL_SUBSCRIPTION"
  | "RENEWAL"
  | "ONE_TIME"
  | "UPGRADE"
  | "DOWNGRADE"
  | "MANUAL";

export interface Payment {
  id: string;
  customer_id: string;
  subscription_id?: string;
  amount: MinorUnits;
  currency: Currency;
  status: PaymentStatus;
  payment_type: PaymentType;
  provider?: string;
  provider_reference?: string;
  description?: string;
  failure_code?: string;
  failure_message?: string;
  attempt_count: number;
  next_retry_at?: string;
  metadata?: Record<string, string>;
  created_at: string;
  completed_at?: string;
  failed_at?: string;
}

export interface PaymentAttempt {
  id: string;
  payment_id: string;
  attempt_number: number;
  provider?: string;
  provider_reference?: string;
  status: string;
  failure_code?: string;
  failure_message?: string;
  requested_at: string;
  completed_at?: string;
}

/** `POST /subscriptions` answers with the pair, not the subscription alone. */
export interface CreateSubscriptionResponse {
  subscription: Subscription;
  payment_id?: string;
}

export interface Page<T> {
  data: T[];
}

export type ApiErrorType =
  | "invalid_request"
  | "not_found"
  | "conflict"
  | "unauthorized"
  | "forbidden"
  | "rate_limited"
  | "provider_error"
  | "unavailable"
  | "internal";

export interface ApiErrorBody {
  error: {
    type: ApiErrorType;
    code?: string;
    message: string;
    details?: Record<string, unknown>;
    request_id?: string;
  };
}

/** `/healthz` and `/readyz`, which live outside the versioned tree. */
export interface Health {
  status: string;
}

export interface Readiness {
  status: string;
  checks: Record<string, string>;
}
