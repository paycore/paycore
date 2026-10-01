import { PageHeader } from "@/components/console/page-header";
import { SubscriptionsTable } from "@/components/console/subscriptions-table";
import { listAllSubscriptions, listCustomers, listPlans } from "@/lib/api/queries";

export const metadata = { title: "Subscriptions" };

/**
 * The API lists subscriptions per customer, so this page assembles the
 * platform-wide view here rather than in the client: one fan-out on the
 * server, rows to the table, nothing to fetch while you filter it.
 */
export default async function SubscriptionsPage() {
  const [subscriptions, customers, plans] = await Promise.all([
    listAllSubscriptions(),
    listCustomers(),
    listPlans(),
  ]);

  return (
    <>
      <PageHeader
        title="Subscriptions"
        description="Every agreement on the platform. Entitlement follows a confirmed payment — an INCOMPLETE row means the provider has not answered yet, not that something went wrong."
      />

      <SubscriptionsTable
        subscriptions={subscriptions}
        plans={plans.data}
        customers={customers.data}
      />
    </>
  );
}
