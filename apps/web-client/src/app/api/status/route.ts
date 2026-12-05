import { readSystemStatus } from "@/lib/system-status";

/**
 * The same status the admin page renders, as JSON. It exists so a client
 * component can refresh the panel without a full navigation — the page
 * itself reads `readSystemStatus` directly on the server.
 */
export const dynamic = "force-dynamic";

export async function GET(): Promise<Response> {
  return Response.json(await readSystemStatus());
}
