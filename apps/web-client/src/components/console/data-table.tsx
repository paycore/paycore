"use client";

import { useMemo, useState, type ReactNode } from "react";
import { ChevronDown, ChevronUp, Search } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { EmptyState } from "@/components/console/states";
import { cn } from "@/lib/utils";

/**
 * The table every console list is built from.
 *
 * Filtering, sorting and paging happen on the client over rows the page
 * already fetched. That is the right split here: the API caps a page at 100
 * records and the console reads them all, so asking the server to re-filter
 * a list that is already in memory would add a round trip and gain nothing.
 */

export interface Column<T> {
  key: string;
  header: string;
  /** Text used to decide whether a row matches the search box. */
  search?: (row: T) => string;
  /** Present → the header can be clicked to sort by this column. */
  sort?: (a: T, b: T) => number;
  render: (row: T) => ReactNode;
  align?: "start" | "end";
  className?: string;
}

export interface FilterOption {
  value: string;
  label: string;
}

export function DataTable<T>({
  items,
  columns,
  rowKey,
  searchPlaceholder = "Search…",
  filter,
  empty,
  pageSize = 20,
  defaultSort,
}: {
  items: T[];
  columns: Array<Column<T>>;
  rowKey: (row: T) => string;
  searchPlaceholder?: string;
  filter?: { label: string; options: FilterOption[]; get: (row: T) => string };
  empty: { title: string; description: string; action?: ReactNode };
  pageSize?: number;
  defaultSort?: { key: string; direction: "asc" | "desc" };
}) {
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("all");
  const [page, setPage] = useState(0);
  const [sort, setSort] = useState(defaultSort ?? null);

  const searched = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) return items;

    const searchable = columns.filter((column) => column.search);
    return items.filter((row) =>
      searchable.some((column) => column.search!(row).toLowerCase().includes(needle)),
    );
  }, [items, columns, query]);

  const filtered = useMemo(() => {
    if (!filter || status === "all") return searched;
    return searched.filter((row) => filter.get(row) === status);
  }, [searched, filter, status]);

  const ordered = useMemo(() => {
    if (!sort) return filtered;
    const column = columns.find((candidate) => candidate.key === sort.key);
    if (!column?.sort) return filtered;
    const factor = sort.direction === "asc" ? 1 : -1;
    return [...filtered].sort((a, b) => column.sort!(a, b) * factor);
  }, [filtered, sort, columns]);

  const pageCount = Math.max(1, Math.ceil(ordered.length / pageSize));
  const currentPage = Math.min(page, pageCount - 1);
  const visible = ordered.slice(currentPage * pageSize, (currentPage + 1) * pageSize);

  function toggleSort(key: string) {
    setPage(0);
    setSort((current) => {
      if (current?.key !== key) return { key, direction: "asc" };
      return current.direction === "asc"
        ? { key, direction: "desc" }
        : null;
    });
  }

  if (items.length === 0) {
    return <EmptyState {...empty} />;
  }

  return (
    <div className="rounded-xl border border-border bg-card">
      <div className="flex flex-col gap-3 border-b border-border px-4 py-3.5 sm:flex-row sm:items-center">
        <div className="relative grow">
          <Search
            className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
            aria-hidden
          />
          <input
            type="search"
            value={query}
            onChange={(event) => {
              setQuery(event.target.value);
              setPage(0);
            }}
            placeholder={searchPlaceholder}
            aria-label={searchPlaceholder}
            className="h-8 w-full rounded-lg border border-input bg-background pr-2.5 pl-8 text-sm transition-colors outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          />
        </div>

        {filter ? (
          <div className="flex items-center gap-2">
            <Select
              value={status}
              onValueChange={(value) => {
                setStatus(value);
                setPage(0);
              }}
            >
              <SelectTrigger className="w-44" aria-label={filter.label}>
                <SelectValue placeholder={filter.label} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">All {filter.label.toLowerCase()}</SelectItem>
                {filter.options.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        ) : null}
      </div>

      {ordered.length === 0 ? (
        <EmptyState
          title="No matches"
          description="Nothing here matches the current search or filter. Clear it to see everything."
        />
      ) : (
        <>
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  {columns.map((column) => {
                    const active = sort?.key === column.key;
                    return (
                      <TableHead
                        key={column.key}
                        className={cn(column.align === "end" && "text-right", column.className)}
                        aria-sort={
                          active ? (sort!.direction === "asc" ? "ascending" : "descending") : undefined
                        }
                      >
                        {column.sort ? (
                          <button
                            type="button"
                            onClick={() => toggleSort(column.key)}
                            className="inline-flex items-center gap-1 rounded outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                          >
                            {column.header}
                            {active ? (
                              sort!.direction === "asc" ? (
                                <ChevronUp className="size-3.5" aria-hidden />
                              ) : (
                                <ChevronDown className="size-3.5" aria-hidden />
                              )
                            ) : null}
                          </button>
                        ) : (
                          column.header
                        )}
                      </TableHead>
                    );
                  })}
                </TableRow>
              </TableHeader>
              <TableBody>
                {visible.map((row) => (
                  <TableRow key={rowKey(row)}>
                    {columns.map((column) => (
                      <TableCell
                        key={column.key}
                        className={cn(
                          column.align === "end" && "text-right",
                          column.className,
                        )}
                      >
                        {column.render(row)}
                      </TableCell>
                    ))}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>

          <div className="flex flex-col gap-3 border-t border-border px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
            <p className="font-mono text-xs text-muted-foreground">
              {currentPage * pageSize + 1}–{Math.min(ordered.length, (currentPage + 1) * pageSize)}{" "}
              of {ordered.length}
            </p>
            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={currentPage === 0}
                onClick={() => setPage(currentPage - 1)}
              >
                Previous
              </Button>
              <span className="font-mono text-xs text-muted-foreground">
                {currentPage + 1} / {pageCount}
              </span>
              <Button
                variant="outline"
                size="sm"
                disabled={currentPage >= pageCount - 1}
                onClick={() => setPage(currentPage + 1)}
              >
                Next
              </Button>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
