import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import type { WeightUnit } from '@/lib/units';

import { persistStorage } from './storage';

type SettingsState = {
  unit: WeightUnit;
  restSeconds: number;
  /** Always kg / cm; null until the user fills them in. */
  bodyWeightKg: number | null;
  heightCm: number | null;
  setUnit: (unit: WeightUnit) => void;
  setRestSeconds: (seconds: number) => void;
  setBodyWeightKg: (kg: number | null) => void;
  setHeightCm: (cm: number | null) => void;
};

export const useSettings = create<SettingsState>()(
  persist(
    (set) => ({
      unit: 'kg',
      restSeconds: 90,
      bodyWeightKg: null,
      heightCm: null,
      setUnit: (unit) => set({ unit }),
      setRestSeconds: (restSeconds) => set({ restSeconds }),
      setBodyWeightKg: (bodyWeightKg) => set({ bodyWeightKg }),
      setHeightCm: (heightCm) => set({ heightCm }),
    }),
    { name: 'settings', storage: persistStorage },
  ),
);
