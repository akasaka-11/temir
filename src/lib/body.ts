import { fromKg, parseWeight, toKg, type WeightUnit } from './units';

export const BODY_WEIGHT_KG = { min: 25, max: 350 } as const;
export const HEIGHT_CM = { min: 100, max: 250 } as const;

/** Body weight typed in the user's unit -> kg, or null when invalid or unrealistic. */
export function parseBodyWeight(text: string, unit: WeightUnit): number | null {
  const value = parseWeight(text, unit);
  if (value === null) return null;
  const kg = toKg(value, unit);
  return kg >= BODY_WEIGHT_KG.min && kg <= BODY_WEIGHT_KG.max ? kg : null;
}

/** Body weight as input text; one decimal is as precise as a scale. */
export function bodyWeightToInput(kg: number, unit: WeightUnit): string {
  return String(Math.round(fromKg(kg, unit) * 10) / 10);
}

/** Height in centimetres ("180", "180,5"), or null when invalid or unrealistic. */
export function parseHeight(text: string): number | null {
  const normalized = text.trim().replace(',', '.');
  if (!/^\d+(\.\d*)?$/.test(normalized)) return null;
  const cm = Number(normalized);
  return cm >= HEIGHT_CM.min && cm <= HEIGHT_CM.max ? cm : null;
}

export function bodyMassIndex(weightKg: number, heightCm: number): number {
  const meters = heightCm / 100;
  return Math.round((weightKg / (meters * meters)) * 10) / 10;
}
