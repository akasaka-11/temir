import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import type { WeightUnit } from '@/lib/units';

import { persistStorage } from './storage';

/** Decides which figure the muscle map shows. */
export type Sex = 'male' | 'female';

type SettingsState = {
  unit: WeightUnit;
  restSeconds: number;
  /** Always kg / cm; null until the user fills them in. */
  bodyWeightKg: number | null;
  heightCm: number | null;
  sex: Sex;
  setUnit: (unit: WeightUnit) => void;
  setRestSeconds: (seconds: number) => void;
  setBodyWeightKg: (kg: number | null) => void;
  setHeightCm: (cm: number | null) => void;
  setSex: (sex: Sex) => void;
};

export const useSettings = create<SettingsState>()(
  persist(
    (set) => ({
      unit: 'kg',
      restSeconds: 90,
      bodyWeightKg: null,
      heightCm: null,
      sex: 'male',
      setUnit: (unit) => set({ unit }),
      setRestSeconds: (restSeconds) => set({ restSeconds }),
      setBodyWeightKg: (bodyWeightKg) => set({ bodyWeightKg }),
      setHeightCm: (heightCm) => set({ heightCm }),
      setSex: (sex) => set({ sex }),
    }),
    { name: 'settings', storage: persistStorage },
  ),
);
