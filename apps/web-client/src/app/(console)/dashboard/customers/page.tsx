import Link from "next/link";
import { Plus } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { CustomersTable } from "@/components/console/customers-table";
import { Button } from "@/components/ui/button";
import { listCustomers } from "@/lib/api/queries";

export const metadata = { title: "Customers" };

/**
 * Customers are fetched on the server and handed to the table as rows, so
 * searching and filtering cost no request at all.
 */
export default async function CustomersPage() {
  const { data: customers } = await listCustomers();

  return (
    <>
      <PageHeader
        title="Customers"
        description="Every billing account on the platform, newest first. One per identity subject, joined by external_user_id."
        actions={
          <Button asChild>
            <Link href="/onboarding?step=customer">
              <Plus className="size-4" aria-hidden />
              Add customer
            </Link>
          </Button>
        }
      />

      <CustomersTable customers={customers} />
    </>
  );
}
