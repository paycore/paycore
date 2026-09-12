"use client";

import { motion, useReducedMotion } from "motion/react";
import type { ReactNode } from "react";

/**
 * Scroll entrance.
 *
 * Motion rather than CSS because these need to fire once, on entry, with a
 * stagger between siblings — `animation-timeline` ties progress to scroll
 * position, which makes an element fade back out as it leaves. One thin client
 * component keeps the rest of the page on the server.
 *
 * `useReducedMotion` is honoured directly: no transform, no delay, just the
 * content.
 */
export function Reveal({
  children,
  delay = 0,
  className = "",
}: {
  children: ReactNode;
  delay?: number;
  className?: string;
}) {
  const reduced = useReducedMotion();

  if (reduced) {
    return <div className={className}>{children}</div>;
  }

  return (
    <motion.div
      className={className}
      initial={{ opacity: 0, y: 18 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-80px" }}
      transition={{ duration: 0.55, delay, ease: [0.16, 1, 0.3, 1] }}
    >
      {children}
    </motion.div>
  );
}
