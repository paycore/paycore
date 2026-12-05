import Link from "next/link";
import { Plus } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { PlansTable } from "@/components/console/plans-table";
import { Button } from "@/components/ui/button";
import { listPlans } from "@/lib/api/queries";

export const metadata = { title: "Packages" };

export default async function PlansPage() {
  const { data: plans } = await listPlans();

  return (
    <>
      <PageHeader
        title="Packages"
        description="What you sell. Price and interval are fixed once a plan exists — publish a new one rather than editing what subscribers agreed to."
        actions={
          <Button asChild>
            <Link href="/dashboard/plans/new">
              <Plus className="size-4" aria-hidden />
              New package
            </Link>
          </Button>
        }
      />

      <PlansTable plans={plans} />
    </>
  );
}
