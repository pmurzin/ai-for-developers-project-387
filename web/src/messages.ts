import type { ErrorCode } from "./api/generated";

export const LOAD_ERROR_MESSAGE = "Не удалось выполнить запрос. Попробуйте ещё раз";

const KNOWN_ERROR_CODES: ReadonlySet<string> = new Set<ErrorCode>([
  "VALIDATION_ERROR",
  "SLOT_OUT_OF_WINDOW",
  "MEETING_TYPE_NOT_FOUND",
  "SLOT_TAKEN",
  "NOT_FOUND",
]);

export function extractApiErrorMessage(error: unknown): string {
  if (error && typeof error === "object" && "code" in error && "message" in error) {
    const { code, message } = error as { code?: unknown; message?: unknown };
    if (
      typeof code === "string" &&
      KNOWN_ERROR_CODES.has(code) &&
      typeof message === "string" &&
      message.length > 0
    ) {
      return message;
    }
  }
  return LOAD_ERROR_MESSAGE;
}
