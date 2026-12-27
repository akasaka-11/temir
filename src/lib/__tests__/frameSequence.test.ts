import { frameSequence } from '../frameSequence';

const order = (count: number, cyclic: boolean) => frameSequence(count, cyclic).map((step) => step.frame);

describe('frameSequence', () => {
  it('goes up and back down without repeating the ends', () => {
    expect(order(5, false)).toEqual([0, 1, 2, 3, 4, 3, 2, 1]);
  });

  it('repeats cyclic movements from the start', () => {
    expect(order(5, true)).toEqual([0, 1, 2, 3, 4]);
  });

  it('stops longer at both ends of a strength movement', () => {
    expect(frameSequence(5, false).map((step) => step.ms)).toEqual([450, 120, 120, 120, 450, 180, 180, 180]);
  });

  it('handles very short animations', () => {
    expect(order(0, false)).toEqual([]);
    expect(order(1, false)).toEqual([0]);
    expect(order(2, false)).toEqual([0, 1]);
  });
});
