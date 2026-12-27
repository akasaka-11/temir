// Runs inside expo-sqlite's web worker. metro.config.js loads this file in place of the package's
// own AccessHandlePoolVFS module; it re-exports that module and fixes a deadlock in Safari.
//
// Safari lets an OPFS file grow only after asking the page's main thread for more space. The app
// calls SQLite synchronously, so the main thread is blocked waiting for this worker, while the worker
// waits for the main thread: the save hangs and then fails. So space is reserved up front, when the
// files are opened. The worker is loaded asynchronously (see index.js), so the page can answer then.
import { AccessHandlePoolVFS } from '../node_modules/expo-sqlite/web/wa-sqlite/AccessHandlePoolVFS.js';

// How much each file can grow until the app is restarted. A workout takes a few kilobytes.
const RESERVED_BYTES = 4 * 1024 * 1024;

if (typeof FileSystemFileHandle !== 'undefined') {
  const prototype = FileSystemFileHandle.prototype;
  const createSyncAccessHandle = prototype.createSyncAccessHandle;
  prototype.createSyncAccessHandle = async function (...args) {
    const handle = await createSyncAccessHandle.apply(this, args);
    try {
      // Growing asks for the space; shrinking back keeps it granted and leaves the data untouched.
      const size = handle.getSize();
      handle.truncate(size + RESERVED_BYTES);
      handle.truncate(size);
    } catch (error) {
      console.warn('Could not reserve space for the database', error); // e.g. the disk is full
    }
    return handle;
  };
}

export { AccessHandlePoolVFS };
