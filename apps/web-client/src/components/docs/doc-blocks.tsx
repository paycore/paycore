import type { Block } from "./content";
import { CodeBlock } from "./code-block";

/**
 * Renders one documentation block.
 *
 * The inline parser understands backticks and nothing else: no HTML, no
 * nested markup, no attribute syntax. That is a feature — a docs renderer
 * that can only produce the handful of elements this list names cannot be
 * talked into producing anything else.
 */

function Inline({ text }: { text: string }) {
  const parts = text.split(/(`[^`]+`)/g);

  return (
    <>
      {parts.map((part, index) =>
        part.length > 2 && part.startsWith("`") && part.endsWith("`") ? (
          <code
            key={index}
            className="rounded border border-border bg-paper px-1.5 py-0.5 font-mono text-[0.85em] text-brand-ink"
          >
            {part.slice(1, -1)}
          </code>
        ) : (
          <span key={index}>{part}</span>
        ),
      )}
    </>
  );
}

function slugify(text: string): string {
  return text
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "");
}

export function headings(blocks: Block[]): Array<{ id: string; text: string }> {
  return blocks
    .filter((block): block is Extract<Block, { t: "h2" }> => block.t === "h2")
    .map((block) => ({ id: slugify(block.text), text: block.text }));
}

export function DocBlocks({ blocks }: { blocks: Block[] }) {
  return (
    <div className="flex flex-col gap-5">
      {blocks.map((block, index) => (
        <DocBlock key={index} block={block} />
      ))}
    </div>
  );
}

function DocBlock({ block }: { block: Block }) {
  switch (block.t) {
    case "p":
      return (
        <p className="text-[16px] leading-8 text-foreground/85">
          <Inline text={block.text} />
        </p>
      );

    case "h2":
      return (
        <h2
          id={slugify(block.text)}
          className="scroll-mt-24 pt-6 text-[1.4rem] leading-snug font-semibold tracking-[-0.02em] first:pt-0"
        >
          {block.text}
        </h2>
      );

    case "h3":
      return (
        <h3 className="scroll-mt-24 pt-2 text-lg font-semibold tracking-[-0.01em]">
          {block.text}
        </h3>
      );

    case "code":
      return <CodeBlock label={block.label} code={block.code} />;

    case "note":
      return (
        <aside
          className={
            block.tone === "caution"
              ? "rounded-xl border border-warning-border bg-warning-wash px-4 py-3.5"
              : "rounded-xl border border-border bg-paper px-4 py-3.5"
          }
        >
          <p
            className={
              block.tone === "caution"
                ? "text-sm font-semibold text-warning"
                : "text-sm font-semibold text-foreground"
            }
          >
            {block.title}
          </p>
          <p className="mt-1.5 text-[15px] leading-7 text-foreground/80">
            <Inline text={block.text} />
          </p>
        </aside>
      );

    case "list":
      return block.ordered ? (
        <ol className="flex list-decimal flex-col gap-2.5 pl-6 marker:font-mono marker:text-muted-foreground">
          {block.items.map((item, index) => (
            <li key={index} className="text-[16px] leading-8 text-foreground/85">
              <Inline text={item} />
            </li>
          ))}
        </ol>
      ) : (
        <ul className="flex list-disc flex-col gap-2.5 pl-6 marker:text-brand">
          {block.items.map((item, index) => (
            <li key={index} className="text-[16px] leading-8 text-foreground/85">
              <Inline text={item} />
            </li>
          ))}
        </ul>
      );

    case "definitions":
      return (
        <dl className="divide-y divide-border border-y border-border">
          {block.items.map((item) => (
            <div key={item.term} className="grid gap-1 py-3.5 sm:grid-cols-[15rem_minmax(0,1fr)] sm:gap-6">
              <dt className="font-mono text-[13px] leading-6 break-words text-brand-ink">
                <Inline text={item.term} />
              </dt>
              <dd className="text-[15px] leading-7 text-foreground/85">
                <Inline text={item.text} />
              </dd>
            </div>
          ))}
        </dl>
      );

    case "table":
      return (
        <div className="overflow-x-auto rounded-xl border border-border">
          <table className="w-full border-collapse text-left text-sm">
            <thead>
              <tr className="border-b border-border bg-paper">
                {block.head.map((cell) => (
                  <th
                    key={cell}
                    scope="col"
                    className="px-4 py-2.5 font-mono text-xs font-medium tracking-[0.08em] text-muted-foreground uppercase"
                  >
                    {cell}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {block.rows.map((row, rowIndex) => (
                <tr key={rowIndex}>
                  {row.map((cell, cellIndex) => (
                    <td
                      key={cellIndex}
                      className={
                        cellIndex === 0
                          ? "px-4 py-3 align-top font-medium"
                          : "px-4 py-3 align-top text-foreground/80"
                      }
                    >
                      <Inline text={cell} />
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );
  }
}
