import type { Database } from './client';

type Transaction = Parameters<Parameters<Database['transaction']>[0]>[0];
type TransactionBody = (tx: Transaction) => void;

/**
 * Rolls back a transaction left open by a failed write. Otherwise every later write would join it,
 * look saved on screen, and disappear when the app restarts.
 */
function rollbackLeftover(db: Database): void {
  if (db.$client.isInTransactionSync()) db.$client.execSync('ROLLBACK');
}

/** db.transaction that never leaves the connection stuck inside an unfinished transaction. */
export function runTransaction(db: Database, body: TransactionBody): void {
  rollbackLeftover(db);
  let bodyError: unknown;
  try {
    db.transaction((tx) => {
      try {
        body(tx);
      } catch (error) {
        bodyError = error;
        throw error;
      }
    });
  } catch (error) {
    try {
      rollbackLeftover(db);
    } catch {
      // Keep the original error; the next write tries to clean up again.
    }
    // If the rollback failed too, Drizzle throws that error; the first one is the real cause.
    throw bodyError ?? error;
  }
}
