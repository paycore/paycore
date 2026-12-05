"use client";

import { useState, useTransition } from "react";
import { RefreshCw } from "lucide-react";

import { Button } from "@/components/ui/button";

/**
 * Re-runs the server render rather than polling a client endpoint: the page
 * already reads the status directly, so a refresh is both simpler and
 * guaranteed to agree with what the page shows.
 */
export function RefreshStatusButton() {
  const [pending, startTransition] = useTransition();
  const [spinning, setSpinning] = useState(false);

  return (
    <Button
      variant="outline"
      disabled={pending}
      onClick={() => {
        setSpinning(true);
        startTransition(() => {
          window.location.reload();
        });
      }}
    >
      <RefreshCw className={`size-4 ${spinning ? "animate-spin" : ""}`} aria-hidden />
      {pending ? "Refreshing…" : "Refresh"}
    </Button>
  );
}
