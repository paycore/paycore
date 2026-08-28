// Package events defines the domain event envelope and the catalog of event
// types the platform publishes.
//
// The wire format is versioned JSON on a topic exchange, with the event type
// as the routing key. The schema of record lives in
// //shared/proto/paycore/events/v1 so non-Go consumers can generate types.
package events

// Type is a domain event name, used verbatim as the broker routing key.
type Type string

// The initial event catalog (DOCUMENTATION section 15).
const (
	PaymentCreated    Type = "payment.created"
	PaymentProcessing Type = "payment.processing"
	PaymentSucceeded  Type = "payment.succeeded"
	PaymentFailed     Type = "payment.failed"
	PaymentCanceled   Type = "payment.canceled"
	PaymentRefunded   Type = "payment.refunded"

	SubscriptionCreated       Type = "subscription.created"
	SubscriptionActivated     Type = "subscription.activated"
	SubscriptionRenewalDue    Type = "subscription.renewal_due"
	SubscriptionRenewed       Type = "subscription.renewed"
	SubscriptionPaymentFailed Type = "subscription.payment_failed"
	SubscriptionPastDue       Type = "subscription.past_due"
	SubscriptionCanceled      Type = "subscription.canceled"
	SubscriptionExpired       Type = "subscription.expired"
	// SubscriptionPlanChanged extends the initial catalog: entitlement
	// services need to know when a subscriber moves between plans.
	SubscriptionPlanChanged Type = "subscription.plan_changed"

	CustomerCreated Type = "customer.created"
	CustomerUpdated Type = "customer.updated"
)

// AggregateType names the kind of object an event is about.
type AggregateType string

const (
	AggregatePayment      AggregateType = "payment"
	AggregateSubscription AggregateType = "subscription"
	AggregateCustomer     AggregateType = "customer"
	AggregatePlan         AggregateType = "plan"
)

// CurrentVersion is the schema version new events are published with.
//
// Additive payload changes do not bump it — consumers must tolerate unknown
// fields. Removing or repurposing a field does (DOCUMENTATION section 39).
const CurrentVersion = 1

func (t Type) String() string { return string(t) }
