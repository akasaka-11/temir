/** Error text with its causes: Drizzle's "Failed to run the query" hides the SQLite error in `cause`. */
export function describeError(error: unknown): string {
  const messages: string[] = [];
  let current = error;
  while (current instanceof Error && messages.length < 5) {
    if (!messages.includes(current.message)) messages.push(current.message);
    current = current.cause;
  }
  return messages.length > 0 ? messages.join('\n') : String(error);
}
