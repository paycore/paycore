import { API_BASE } from "@/lib/api/server";

/**
 * System status for the admin console: the API's own readiness report, plus
 * the broker's queue depth.
 *
 * `/healthz` and `/readyz` sit outside the versioned API tree, so the proxy
 * cannot reach them, and the RabbitMQ management API needs credentials that
 * have no business travelling to a browser. Both are read here, server-side.
 *
 * The broker half is optional by construction: no
 * `RABBITMQ_MANAGEMENT_URL` means the panel reports "not configured" rather
 * than the whole page failing.
 */

export interface Queue {
  name: string;
  messages: number;
  consumers: number;
  state: string;
}

export interface SystemStatus {
  api: { reachable: boolean; status?: string };
  readiness: { status: string; checks: Record<string, string> } | null;
  broker: {
    configured: boolean;
    available: boolean;
    queues: Queue[];
    error?: string;
  };
}

export async function readSystemStatus(): Promise<SystemStatus> {
  const [api, readiness, broker] = await Promise.all([
    probe(`${API_BASE}/healthz`),
    probeJson<SystemStatus["readiness"]>(`${API_BASE}/readyz`),
    readBroker(),
  ]);

  return { api, readiness, broker };
}

async function probe(url: string) {
  try {
    const response = await fetch(url, { cache: "no-store" });
    const body = (await response.json()) as { status?: string };
    return { reachable: response.ok, status: body.status };
  } catch {
    return { reachable: false };
  }
}

async function probeJson<T>(url: string): Promise<T | null> {
  try {
    const response = await fetch(url, { cache: "no-store" });
    if (!response.ok) return null;
    return (await response.json()) as T;
  } catch {
    return null;
  }
}

async function readBroker(): Promise<SystemStatus["broker"]> {
  const base = process.env.RABBITMQ_MANAGEMENT_URL;
  if (!base) return { configured: false, available: false, queues: [] };

  const user = process.env.RABBITMQ_MANAGEMENT_USER ?? "guest";
  const password = process.env.RABBITMQ_MANAGEMENT_PASSWORD ?? "guest";

  try {
    const response = await fetch(`${base.replace(/\/$/, "")}/api/queues`, {
      headers: {
        Authorization: `Basic ${Buffer.from(`${user}:${password}`).toString("base64")}`,
      },
      cache: "no-store",
    });

    if (!response.ok) {
      return {
        configured: true,
        available: false,
        queues: [],
        error: `The management API answered ${response.status}.`,
      };
    }

    const queues = (await response.json()) as Array<{
      name: string;
      messages?: number;
      consumers?: number;
      state?: string;
    }>;

    return {
      configured: true,
      available: true,
      queues: queues
        .map((queue) => ({
          name: queue.name,
          messages: queue.messages ?? 0,
          consumers: queue.consumers ?? 0,
          state: queue.state ?? "unknown",
        }))
        // The busiest queues first: the only ordering an operator reading
        // this panel actually wants.
        .sort((a, b) => b.messages - a.messages),
    };
  } catch (error) {
    return {
      configured: true,
      available: false,
      queues: [],
      error: error instanceof Error ? error.message : "The broker could not be reached.",
    };
  }
}
