import { bodyMassIndex, bodyWeightToInput, parseBodyWeight, parseHeight } from '../body';

describe('parseBodyWeight', () => {
  it('accepts a dot, a comma and pounds', () => {
    expect(parseBodyWeight('72.5', 'kg')).toBe(72.5);
    expect(parseBodyWeight('72,5', 'kg')).toBe(72.5);
    expect(parseBodyWeight('160', 'lb')).toBeCloseTo(72.57, 2);
  });

  it('rejects unrealistic and invalid values', () => {
    for (const text of ['', '7', '500', '-70', 'abc']) expect(parseBodyWeight(text, 'kg')).toBeNull();
  });

  it('round-trips through the input text', () => {
    expect(bodyWeightToInput(parseBodyWeight('160.4', 'lb')!, 'lb')).toBe('160.4');
  });
});

describe('parseHeight', () => {
  it('accepts centimetres only', () => {
    expect(parseHeight('180')).toBe(180);
    expect(parseHeight('180,5')).toBe(180.5);
    for (const text of ['', '1.8', '18', '300', 'x']) expect(parseHeight(text)).toBeNull();
  });
});

it('computes the body mass index', () => {
  expect(bodyMassIndex(80, 180)).toBe(24.7);
});
