import { ImageManipulator, SaveFormat } from 'expo-image-manipulator';
import * as ImagePicker from 'expo-image-picker';

import { db } from '@/db/client';
import { deletePhotoRow, insertPhoto } from '@/db/repositories/photos';
import { newId } from '@/lib/id';
import { parseExifDate } from '@/lib/photoDates';

import { deletePhotoFile, savePhotoFile } from './photoFiles';

const FULL_SIZE = 1600;
const THUMB_SIZE = 360;

export const thumbName = (id: string) => `${id}-thumb`;

type Asset = ImagePicker.ImagePickerAsset;

/** A smaller copy: full camera pictures would soon take gigabytes. */
async function shrink(asset: Asset, longSide: number): Promise<string> {
  const context = ImageManipulator.manipulate(asset.uri);
  if (Math.max(asset.width, asset.height) > longSide) {
    context.resize(asset.width > asset.height ? { width: longSide } : { height: longSide });
  }
  const image = await context.renderAsync();
  const saved = await image.saveAsync({ format: SaveFormat.JPEG, compress: 0.85 });
  return saved.uri;
}

function dateOf(asset: Asset, source: 'camera' | 'library', now: number): number {
  if (source === 'camera') return now;
  const taken = parseExifDate(asset.exif?.DateTimeOriginal) ?? asset.file?.lastModified ?? now;
  return Math.min(taken, now);
}

/** Today's weight says nothing about an old picture from the gallery. */
function isSameWeight(takenAt: number, now: number): boolean {
  return now - takenAt < 3 * 24 * 60 * 60 * 1000;
}

export type AddPhotoResult = 'added' | 'canceled' | 'no-permission';

/** Lets the user take or choose a picture and saves it on the device. */
export async function addPhoto(source: 'camera' | 'library', bodyWeightKg: number | null): Promise<AddPhotoResult> {
  const options: ImagePicker.ImagePickerOptions = { mediaTypes: ['images'], exif: true, quality: 1 };
  let result: ImagePicker.ImagePickerResult;
  if (source === 'camera') {
    const permission = await ImagePicker.requestCameraPermissionsAsync();
    if (!permission.granted) return 'no-permission';
    result = await ImagePicker.launchCameraAsync(options);
  } else {
    result = await ImagePicker.launchImageLibraryAsync(options);
  }
  const asset = result.canceled ? undefined : result.assets[0];
  if (!asset) return 'canceled';

  const id = newId();
  try {
    await savePhotoFile(id, await shrink(asset, FULL_SIZE));
    await savePhotoFile(thumbName(id), await shrink(asset, THUMB_SIZE));
    // The row goes last, so a failed save never leaves a photo without a picture.
    const now = Date.now();
    const takenAt = dateOf(asset, source, now);
    insertPhoto(db, { id, takenAt, bodyWeightKg: isSameWeight(takenAt, now) ? bodyWeightKg : null });
  } catch (error) {
    await removeFiles(id).catch(() => {});
    throw error;
  }
  return 'added';
}

async function removeFiles(id: string): Promise<void> {
  await deletePhotoFile(id);
  await deletePhotoFile(thumbName(id));
}

export async function removePhoto(id: string): Promise<void> {
  await removeFiles(id);
  deletePhotoRow(db, id);
}
