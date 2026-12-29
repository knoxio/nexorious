import { describe, expect, it } from 'vitest';
import { copiesToSave } from './new-copies';
import { OwnershipStatus } from '@/types';

describe('copiesToSave', () => {
  it('keeps explicitly entered zero distinct from an untouched copy', () => {
    const selections = [
      { key: 'explicit', platform: 'pc' },
      { key: 'untouched', platform: 'ps5' },
    ];
    const saved = copiesToSave(selections, {
      explicit: { ownershipStatus: OwnershipStatus.OWNED, acquiredDate: '', hoursPlayed: 0 },
    });
    expect(saved[0].hoursPlayed).toBe(0);
    expect(saved[1].hoursPlayed).toBeUndefined();
  });
});
