// Monochrome (black & white) design tokens. Keep all colors/spacing here, never inline in components.
// Red means either a working muscle or a destructive action / error, nothing else.
export const colors = {
  background: '#000000',
  surface: '#151515',
  surfaceElevated: '#242424',
  border: '#2C2C2C',
  text: '#FFFFFF',
  textMuted: '#9A9A9A',
  primary: '#FFFFFF',
  primaryText: '#000000',
  success: '#FFFFFF',
  /** Background of a completed set row. */
  completedRow: 'rgba(255, 255, 255, 0.08)',
  danger: '#FF453A',
  /** Only for the celebration of a new record. */
  confetti: ['#FFFFFF', '#9A9A9A', '#FF453A', '#FFD60A'],
} as const;

export const spacing = {
  xs: 4,
  sm: 8,
  md: 12,
  lg: 16,
  xl: 24,
  xxl: 32,
} as const;

export const radius = {
  sm: 8,
  md: 14,
  lg: 22,
  /** Fully rounded buttons and chips. */
  pill: 999,
} as const;

export const typography = {
  title: { fontSize: 30, fontWeight: '800', letterSpacing: -0.6 },
  heading: { fontSize: 18, fontWeight: '700', letterSpacing: -0.2 },
  body: { fontSize: 16, fontWeight: '400' },
  caption: { fontSize: 13, fontWeight: '400' },
} as const;
