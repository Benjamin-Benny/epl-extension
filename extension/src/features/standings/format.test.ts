import { describe, expect, it } from 'vitest';
import { describeForm, formatGoalDifference, zoneFor } from './format';

describe('formatGoalDifference', () => {
  it.each([
    [5, '+5'],
    [0, '0'],
    [-3, '−3'],
    [-15, '−15'],
  ])('%i -> %s', (gd, want) => {
    expect(formatGoalDifference(gd)).toBe(want);
  });
});

describe('zoneFor', () => {
  it.each([
    [1, 'champions-league'],
    [4, 'champions-league'],
    [5, null],
    [17, null],
    [18, 'relegation'],
    [20, 'relegation'],
  ])('position %i of 20 -> %s', (position, want) => {
    expect(zoneFor(position, 20)).toBe(want);
  });
});

describe('describeForm', () => {
  it('reads the results oldest first', () => {
    expect(describeForm(['W', 'D', 'L'])).toBe(
      'Last 3, oldest first: won, drew, lost',
    );
  });
});
