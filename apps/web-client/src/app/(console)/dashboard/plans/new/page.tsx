import Link from "next/link";
import { ArrowLeft } from "lucide-react";

import { PageHeader } from "@/components/console/page-header";
import { PlanForm } from "@/components/console/plan-form";

export const metadata = { title: "New package" };

export default function NewPlanPage() {
  return (
    <div className="mx-auto max-w-3xl">
      <Link
        href="/dashboard/plans"
        className="mb-4 inline-flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden />
        Packages
      </Link>

      <PageHeader
        title="New package"
        description="Price and interval are fixed once this is saved. If you need to change them later, publish a new package and move subscribers to it."
      />

      <PlanForm />
    </div>
  );
}
