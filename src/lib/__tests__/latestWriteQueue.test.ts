import { createLatestWriteQueue } from '../latestWriteQueue';

const tick = () => new Promise<void>((resolve) => setTimeout(resolve, 0));

describe('createLatestWriteQueue', () => {
  it('writes at once, then only the newest of the values set meanwhile', async () => {
    const written: [string, string | null][] = [];
    const finish: (() => void)[] = [];
    const push = createLatestWriteQueue((key, value) => {
      written.push([key, value]);
      return new Promise<void>((resolve) => finish.push(resolve));
    }, jest.fn());

    push('a', '1');
    expect(written).toEqual([['a', '1']]);
    push('a', '2');
    push('a', '3');
    push('b', null);
    finish.shift()!();
    await tick();
    finish.shift()!();
    await tick();
    expect(written).toEqual([['a', '1'], ['a', '3'], ['b', null]]);
  });

  it('reports a failed write and keeps going', async () => {
    const onError = jest.fn();
    const written: (string | null)[] = [];
    const push = createLatestWriteQueue(async (_key, value) => {
      if (value === 'bad') throw new Error('disk');
      written.push(value);
    }, onError);

    push('a', 'bad');
    push('a', 'good');
    await tick();
    expect(onError).toHaveBeenCalledTimes(1);
    expect(written).toEqual(['good']);
  });
});
