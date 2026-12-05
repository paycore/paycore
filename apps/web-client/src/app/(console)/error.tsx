"use client";

import { useEffect } from "react";

import { ErrorState } from "@/components/console/states";

/**
 * A console page that fails must not dump a stack trace at an operator.
 *
 * The message comes from the API wherever it can, because the API is
 * specific about what went wrong; `reset` re-runs the render, which is the
 * only honest retry available when the cause may have been transient.
 */
export default function ConsoleError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    console.error(error);
  }, [error]);

  return (
    <div className="mx-auto max-w-3xl">
      <ErrorState error={error} onRetry={reset} />
    </div>
  );
}
