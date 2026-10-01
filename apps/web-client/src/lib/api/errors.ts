/**
 * One error type for every API failure, on either side of the wire.
 *
 * The backend is specific about what went wrong and returns a stable `code`
 * alongside a human message; keeping both (plus the request id, which is
 * what you quote in a support request) is the difference between a useful
 * error state and a shrug.
 */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code?: string,
    readonly requestId?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }

  /** True when the credential is missing, expired or rejected. */
  get isUnauthorised(): boolean {
    return this.status === 401 || this.status === 403;
  }

  get isNotFound(): boolean {
    return this.status === 404;
  }
}

/** Turning a failed response into an ApiError, shared by both transports. */
export async function toApiError(response: Response): Promise<ApiError> {
  const requestId = response.headers.get("X-Request-Id") ?? undefined;
  const text = await response.text();

  let message = `Request failed with status ${response.status}.`;
  let code: string | undefined;

  if (text) {
    try {
      const parsed = JSON.parse(text) as { error?: { message?: string; code?: string } };
      if (parsed.error?.message) {
        message = parsed.error.message;
        code = parsed.error.code;
      }
    } catch {
      // Not JSON — a proxy or a crash page. Keep the status-based message.
    }
  }

  return new ApiError(message, response.status, code, requestId);
}
