import { PageHeader } from "@/components/console/page-header";
import { PaymentsTable } from "@/components/console/payments-table";
import { NewChargeDialog } from "@/components/console/new-charge-dialog";
import { listAllPayments, listCustomers } from "@/lib/api/queries";

export const metadata = { title: "Payments" };

export default async function PaymentsPage() {
  const [payments, customers] = await Promise.all([listAllPayments(), listCustomers()]);

  return (
    <>
      <PageHeader
        title="Payments"
        description="Everything collected, failed or still in flight. Attempts are append-only — a payment that took three tries keeps all three."
        actions={<NewChargeDialog customers={customers.data} />}
      />

      <PaymentsTable payments={payments} customers={customers.data} />
    </>
  );
}
