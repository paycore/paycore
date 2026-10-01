import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, ArrowRight } from "lucide-react";

import { DocBlocks, headings } from "@/components/docs/doc-blocks";
import { docSlugs, docsBySlug, neighbours } from "@/components/docs/content";

export function generateStaticParams() {
  return docSlugs().map((slug) => ({ slug }));
}

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const doc = docsBySlug.get(slug);
  if (!doc) return {};
  return { title: doc.title, description: doc.summary };
}

export default async function DocPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const doc = docsBySlug.get(slug);
  if (!doc) notFound();

  const toc = headings(doc.blocks);
  const { previous, next } = neighbours(slug);

  return (
    <article className="xl:grid xl:grid-cols-[minmax(0,1fr)_13rem] xl:gap-12">
      <div className="min-w-0">
        <p className="font-mono text-xs tracking-[0.16em] text-brand-ink uppercase">
          Documentation
        </p>
        <h1 className="mt-3 text-3xl leading-tight font-semibold tracking-[-0.025em] text-balance sm:text-[2.25rem]">
          {doc.title}
        </h1>
        <p className="mt-3 max-w-2xl text-[17px] leading-8 text-muted-foreground">
          {doc.summary}
        </p>

        <div className="mt-8 border-t border-border pt-8">
          <DocBlocks blocks={doc.blocks} />
        </div>

        <nav aria-label="Documentation pages" className="mt-12 grid gap-3 border-t border-border pt-6 sm:grid-cols-2">
          {previous ? (
            <Link
              href={`/docs/${previous.slug}`}
              className="group flex flex-col gap-1 rounded-xl border border-border px-4 py-3 transition-colors hover:border-border-strong hover:bg-paper"
            >
              <span className="flex items-center gap-1.5 font-mono text-xs text-muted-foreground">
                <ArrowLeft className="size-3.5 transition-transform group-hover:-translate-x-0.5" aria-hidden />
                Previous
              </span>
              <span className="text-sm font-medium">{previous.title}</span>
            </Link>
          ) : (
            <span />
          )}
          {next ? (
            <Link
              href={`/docs/${next.slug}`}
              className="group flex flex-col gap-1 rounded-xl border border-border px-4 py-3 transition-colors hover:border-border-strong hover:bg-paper sm:items-end sm:text-right"
            >
              <span className="flex items-center gap-1.5 font-mono text-xs text-muted-foreground">
                Next
                <ArrowRight className="size-3.5 transition-transform group-hover:translate-x-0.5" aria-hidden />
              </span>
              <span className="text-sm font-medium">{next.title}</span>
            </Link>
          ) : null}
        </nav>
      </div>

      {toc.length > 1 ? (
        <aside className="hidden xl:block">
          <nav aria-label="On this page" className="sticky top-24">
            <h2 className="font-mono text-[11px] tracking-[0.16em] text-muted-foreground uppercase">
              On this page
            </h2>
            <ul className="mt-3 flex flex-col gap-2 border-l border-border">
              {toc.map((heading) => (
                <li key={heading.id}>
                  <a
                    href={`#${heading.id}`}
                    className="-ml-px block border-l border-transparent py-0.5 pl-3 text-sm text-muted-foreground transition-colors hover:border-brand hover:text-foreground"
                  >
                    {heading.text}
                  </a>
                </li>
              ))}
            </ul>
          </nav>
        </aside>
      ) : null}
    </article>
  );
}
