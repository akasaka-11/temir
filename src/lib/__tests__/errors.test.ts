import { describeError } from '../errors';

describe('describeError', () => {
  it('includes the causes', () => {
    const error = new Error('Failed to run the query', { cause: new Error('disk I/O error') });
    expect(describeError(error)).toBe('Failed to run the query\ndisk I/O error');
  });

  it('handles values that are not errors', () => {
    expect(describeError('oops')).toBe('oops');
  });
});
