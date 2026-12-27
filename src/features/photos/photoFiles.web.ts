// Web: pictures live in IndexedDB, the browser's storage for large files. They never leave the device.
// Same functions as photoFiles.ts.

const DATABASE = 'progress-photos';
const STORE = 'files';

let opening: Promise<IDBDatabase> | null = null;
const urls = new Map<string, string>();

function openDatabase(): Promise<IDBDatabase> {
  opening ??= new Promise<IDBDatabase>((resolve, reject) => {
    const request = indexedDB.open(DATABASE, 1);
    request.onupgradeneeded = () => request.result.createObjectStore(STORE);
    request.onsuccess = () => {
      // iOS may close the connection while the app is in the background: open it again next time.
      request.result.onclose = () => (opening = null);
      resolve(request.result);
    };
    request.onerror = () => reject(request.error);
  }).catch((error) => {
    opening = null;
    throw error;
  });
  return opening;
}

async function run<T>(mode: IDBTransactionMode, action: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const attempt = async () => {
    const database = await openDatabase();
    return new Promise<T>((resolve, reject) => {
      const transaction = database.transaction(STORE, mode);
      const request = action(transaction.objectStore(STORE));
      transaction.oncomplete = () => resolve(request.result);
      transaction.onerror = () => reject(transaction.error);
      transaction.onabort = () => reject(transaction.error);
    });
  };
  try {
    return await attempt();
  } catch (error) {
    if (!(error instanceof DOMException) || error.name !== 'InvalidStateError') throw error;
    opening = null; // the connection was closed
    return attempt();
  }
}

export async function savePhotoFile(name: string, uri: string): Promise<void> {
  const blob = await (await fetch(uri)).blob();
  await run('readwrite', (store) => store.put(blob, name));
}

export async function photoFileUri(name: string): Promise<string | null> {
  const known = urls.get(name);
  if (known) return known;
  const blob = await run<Blob | undefined>('readonly', (store) => store.get(name));
  if (!blob) return null;
  const url = urls.get(name) ?? URL.createObjectURL(blob);
  urls.set(name, url);
  return url;
}

export async function deletePhotoFile(name: string): Promise<void> {
  await run('readwrite', (store) => store.delete(name));
  const url = urls.get(name);
  if (url) URL.revokeObjectURL(url);
  urls.delete(name);
}
