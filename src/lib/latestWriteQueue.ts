type Write = (key: string, value: string | null) => Promise<unknown>;

/**
 * Background writer for frequently changing values. The first change is written right away; changes
 * made while a write is running are merged, so only the newest value of each key is written next.
 * null means "remove the key".
 */
export function createLatestWriteQueue(write: Write, onError: (error: unknown) => void) {
  const pending = new Map<string, string | null>();
  let running = false;

  async function run() {
    running = true;
    while (pending.size > 0) {
      const [key, value] = pending.entries().next().value!;
      pending.delete(key);
      try {
        await write(key, value);
      } catch (error) {
        onError(error);
      }
    }
    running = false;
  }

  return (key: string, value: string | null) => {
    pending.set(key, value);
    if (!running) void run();
  };
}
