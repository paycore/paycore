import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { redirect } from "next/navigation";
import { Suspense } from "react";

import { SignInForm } from "@/components/auth/sign-in-form";
import { Skeleton } from "@/components/ui/skeleton";
import { getSession } from "@/lib/api/server";

export const metadata: Metadata = {
  title: "Sign in",
  description:
    "Sign in to the paycore console with an API key or a bearer token — the same credentials the API accepts.",
};

/**
 * There is no account to create here. paycore verifies credentials rather
 * than issuing them (DOCUMENTATION section 5.1), so this screen is where
 * you hand over what you already have.
 */
export default async function SignInPage() {
  const session = await getSession();
  if (session.authenticated) redirect("/dashboard");

  return (
    <div className="grid min-h-screen lg:grid-cols-[1fr_0.8fr]">
      <div className="flex flex-col px-5 py-8 sm:px-10 lg:px-16">
        <Link
          href="/"
          className="flex w-fit items-center gap-2.5 text-lg font-semibold tracking-tight outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <span
            aria-hidden
            className="grid size-8 place-items-center rounded-lg bg-brand text-sm font-bold text-white"
          >
            p
          </span>
          paycore
        </Link>

        <div className="mx-auto flex w-full max-w-md grow flex-col justify-center py-12">
          <p className="font-mono text-xs tracking-[0.16em] text-brand-ink uppercase">
            Console
          </p>
          <h1 className="mt-3 text-3xl leading-tight font-semibold tracking-[-0.025em] text-balance sm:text-[2.25rem]">
            Sign in
          </h1>
          <p className="mt-3 text-[15px] leading-7 text-muted-foreground">
            Bring a credential the API already accepts. Nothing is created, and there is no
            password to forget.
          </p>

          <div className="mt-8">
            <Suspense fallback={<Skeleton className="h-72 rounded-xl" />}>
              <SignInForm />
            </Suspense>
          </div>

          <div className="mt-8 flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-border pt-6 text-sm text-muted-foreground">
            <Link href="/" className="transition-colors hover:text-brand-ink">
              &larr; Back to the site
            </Link>
            <Link href="/docs/authentication" className="transition-colors hover:text-brand-ink">
              How credentials work
            </Link>
          </div>
        </div>
      </div>

      {/* The other half is the product, not a marketing panel: what you get
          once you are in. */}
      <div className="relative hidden bg-ink lg:block">
        <Image
          src="/images/shopkeeper.jpg"
          alt="A shopkeeper behind her counter"
          fill
          sizes="40vw"
          className="object-cover opacity-70"
        />
        <div className="absolute inset-0 bg-gradient-to-t from-ink via-ink/70 to-ink/20" />
        <div className="absolute inset-x-0 bottom-0 p-12">
          <p className="max-w-sm text-2xl leading-snug font-medium tracking-[-0.02em] text-balance text-white">
            &ldquo;The console shows the same numbers the API does, because it asks the API.&rdquo;
          </p>
          <p className="mt-4 font-mono text-xs tracking-[0.14em] text-white/60 uppercase">
            Customers &middot; Packages &middot; Subscriptions &middot; Payments
          </p>
        </div>
      </div>
    </div>
  );
}
