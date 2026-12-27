import { Directory, File, Paths } from 'expo-file-system';

// Pictures are files in the app's private documents folder. Web version: photoFiles.web.ts.

function fileOf(name: string): File {
  return new File(Paths.document, 'progress-photos', `${name}.jpg`);
}

/** Copies the picture at `uri` into permanent storage. */
export async function savePhotoFile(name: string, uri: string): Promise<void> {
  const folder = new Directory(Paths.document, 'progress-photos');
  if (!folder.exists) folder.create({ intermediates: true, idempotent: true });
  await new File(uri).copy(fileOf(name));
}

/** Address for <Image>, or null when the file is missing. */
export async function photoFileUri(name: string): Promise<string | null> {
  const file = fileOf(name);
  return file.exists ? file.uri : null;
}

export async function deletePhotoFile(name: string): Promise<void> {
  const file = fileOf(name);
  if (file.exists) file.delete();
}
