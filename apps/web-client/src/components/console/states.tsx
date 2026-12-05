import type { ReactNode } from "react";
import { CircleAlert, Inbox, RotateCw } from "lucide-react";

import { Button } from "@/components/ui/button";
import { ApiError } from "@/lib/api/errors";

/**
 * The three states a data screen has besides "here is the data".
 *
 * They are components rather than inline markup because the difference
 * between a usable console and a confusing one is almost entirely whether
 * these were designed at all: an empty table that says nothing, and an error
 * that says "something went wrong", are the two most common failures.
 */

export function EmptyState({
  title,
  description,
  action,
  icon,
}: {
  title: string;
  description: string;
  action?: ReactNode;
  icon?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 px-6 py-16 text-center">
      <span className="grid size-11 place-items-center rounded-full border border-border bg-paper text-muted-foreground">
        {icon ?? <Inbox className="size-5" aria-hidden />}
      </span>
      <div>
        <p className="text-[15px] font-medium">{title}</p>
        <p className="mx-auto mt-1 max-w-sm text-sm leading-6 text-muted-foreground">
          {description}
        </p>
      </div>
      {action ? <div className="mt-1">{action}</div> : null}
    </div>
  );
}

export function ErrorState({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  const message =
    error instanceof ApiError ? error.message : "The request did not reach the API.";
  const requestId = error instanceof ApiError ? error.requestId : undefined;

  return (
    <div className="flex flex-col items-center justify-center gap-3 px-6 py-16 text-center">
      <span className="grid size-11 place-items-center rounded-full border border-danger-border bg-danger-wash text-destructive">
        <CircleAlert className="size-5" aria-hidden />
      </span>
      <div>
        <p className="text-[15px] font-medium">Could not load this page</p>
        <p className="mx-auto mt-1 max-w-md text-sm leading-6 text-muted-foreground">{message}</p>
        {requestId ? (
          <p className="mt-2 font-mono text-xs text-muted-foreground">request {requestId}</p>
        ) : null}
      </div>
      {onRetry ? (
        <Button variant="outline" onClick={onRetry} className="mt-1">
          <RotateCw className="size-4" aria-hidden />
          Try again
        </Button>
      ) : null}
    </div>
  );
}

/** Row skeletons matched to the table they stand in for. */
export function TableSkeleton({ rows = 6, columns = 4 }: { rows?: number; columns?: number }) {
  return (
    <div aria-hidden className="divide-y divide-border">
      {Array.from({ length: rows }).map((_, row) => (
        <div key={row} className="flex items-center gap-4 px-4 py-3.5">
          {Array.from({ length: columns }).map((__, column) => (
            <div
              key={column}
              className="h-3 animate-pulse rounded bg-muted"
              style={{ width: column === 0 ? "22%" : `${28 - column * 4}%` }}
            />
          ))}
        </div>
      ))}
    </div>
  );
}
