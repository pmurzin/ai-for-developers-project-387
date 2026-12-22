export const GUEST_NOTE_TEXT_STYLE = {
  whiteSpace: "pre-wrap",
  overflowWrap: "anywhere",
} as const;

export function normalizeGuestNote(value: string): string {
  return value.replace(/\r\n?/g, "\n").trim();
}
