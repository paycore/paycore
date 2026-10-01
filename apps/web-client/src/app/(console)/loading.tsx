import { Skeleton } from "@/components/ui/skeleton";

/**
 * Shown while a console page's data resolves. Deliberately shaped like the
 * page it stands in for — a title and a block — rather than a spinner, so
 * the layout does not jump when the real content arrives.
 */
export default function ConsoleLoading() {
  return (
    <div className="animate-pulse" aria-busy="true">
      <div className="mb-7 space-y-2.5">
        <Skeleton className="h-7 w-56" />
        <Skeleton className="h-4 w-80 max-w-full" />
      </div>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {Array.from({ length: 4 }).map((_, index) => (
          <Skeleton key={index} className="h-28 rounded-xl" />
        ))}
      </div>
      <Skeleton className="mt-6 h-72 rounded-xl" />
    </div>
  );
}
