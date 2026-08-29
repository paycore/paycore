import Link from "next/link";
import type { ComponentProps } from "react";

type Variant = "primary" | "secondary";

const base =
  "inline-flex h-11 items-center justify-center gap-2 rounded-card px-5 text-sm font-medium transition-colors";

const variants: Record<Variant, string> = {
  // One dominant action per screen: the inverted block.
  primary:
    "bg-foreground text-background hover:opacity-90 active:opacity-80",
  secondary:
    "border border-border-strong text-foreground hover:bg-surface active:bg-surface",
};

export function ButtonLink({
  variant = "primary",
  className = "",
  ...props
}: ComponentProps<typeof Link> & { variant?: Variant }) {
  return (
    <Link className={`${base} ${variants[variant]} ${className}`} {...props} />
  );
}
