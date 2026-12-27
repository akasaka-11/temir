import type { Database } from './client';

type TransactionBody = Parameters<Database['transaction']>[0];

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
  try {
    db.transaction(body);
  } catch (error) {
    try {
      rollbackLeftover(db);
    } catch {
      // Keep the original error; the next write tries to clean up again.
    }
    throw error;
  }
}
