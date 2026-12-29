import type { UserGamePlatform } from '@/types';
import { OwnershipStatus } from '@/types';
import type { PlatformSelection } from '@/components/ui/platform-selector';
import { knownCopyHours, toDateInputValue } from '@/lib/game-utils';

/** Per-row ownership/playtime state as edited in the form, keyed by row id. */
export interface PlatformDetailState {
  /** An explicit edit; absence leaves existing hours unchanged or new hours unknown. */
  hoursPlayed?: number;
  ownershipStatus: OwnershipStatus;
  lastPlayedDate?: string;
  acquiredDate: string; // '' when none
}

interface PlatformChangeSet {
  adds: {
    platform: string;
    storefront?: string;
    hoursPlayed?: number;
    ownershipStatus: OwnershipStatus;
    acquiredDate?: string;
    lastPlayedAt?: string;
  }[];
  removes: { id: string }[];
  updates: {
    id: string;
    platform: string;
    storefront?: string;
    hoursPlayed?: number;
    ownershipStatus: OwnershipStatus;
    acquiredDate?: string;
    lastPlayedAt?: string;
  }[];
}

/** Format a UTC timestamp for the local datetime input without changing stored precision. */
export function lastPlayedInputValue(timestamp?: string | null): string {
  if (!timestamp) return '';
  const date = new Date(timestamp);
  if (!Number.isFinite(date.valueOf())) return '';
  const local = new Date(date.valueOf() - date.getTimezoneOffset() * 60_000);
  return local.toISOString().slice(0, 16);
}

function lastPlayedTimestamp(value: string): string {
  return value ? new Date(value).toISOString() : '';
}

/**
 * Diffs the persisted platform rows against the edited selections by row id.
 * - selections without an `id` are adds, carrying their edited detail state
 * - original rows whose id is no longer selected are removes
 * - selected rows whose storefront (from the selection) or ownership/date/hours
 *   (from `details`) changed are updates
 *
 * `details` is keyed by the row's client `key` (present on every selection,
 * persisted or not), so both adds and updates resolve their detail state the
 * same way.
 */
export function planPlatformChanges(
  original: UserGamePlatform[],
  selections: PlatformSelection[],
  details: Record<string, PlatformDetailState>,
): PlatformChangeSet {
  const currentIds = new Set(selections.map((s) => s.id).filter((id): id is string => !!id));

  const adds = selections
    .filter((s) => !s.id)
    .map((s) => {
      const d = details[s.key] ?? {
        ownershipStatus: OwnershipStatus.OWNED,
        acquiredDate: '',
      };
      return {
        platform: s.platform,
        storefront: s.storefront,
        ...(d.hoursPlayed !== undefined && { hoursPlayed: d.hoursPlayed }),
        ownershipStatus: d.ownershipStatus,
        acquiredDate: d.acquiredDate || undefined,
        ...(d.lastPlayedDate && { lastPlayedAt: lastPlayedTimestamp(d.lastPlayedDate) }),
      };
    });

  const removes = original.filter((o) => !currentIds.has(o.id)).map((o) => ({ id: o.id }));

  const updates: PlatformChangeSet['updates'] = [];
  // Caller guarantees at most one selection per persisted id (one row -> one selection).
  for (const s of selections) {
    if (!s.id) continue;
    const o = original.find((p) => p.id === s.id);
    if (!o) continue;

    const d = details[s.key] ?? {
      ownershipStatus: o.ownership_status,
      acquiredDate: toDateInputValue(o.acquired_date),
    };

    const lastPlayedChanged =
      d.lastPlayedDate !== undefined && d.lastPlayedDate !== lastPlayedInputValue(o.last_played_at);
    const hoursChanged = d.hoursPlayed !== undefined && d.hoursPlayed !== knownCopyHours(o);
    const changed =
      lastPlayedChanged ||
      (o.storefront ?? '') !== (s.storefront ?? '') ||
      hoursChanged ||
      o.ownership_status !== d.ownershipStatus ||
      toDateInputValue(o.acquired_date) !== d.acquiredDate;

    if (changed) {
      updates.push({
        id: s.id,
        platform: o.platform ?? '',
        // '' is the explicit "clear to NULL" signal; undefined would be dropped
        // from the request and keep the old storefront (#1501).
        storefront: s.storefront ?? '',
        ...(hoursChanged && { hoursPlayed: d.hoursPlayed }),
        ownershipStatus: d.ownershipStatus,
        // Carry the value as-is: '' is the explicit "clear to NULL" signal the
        // backend needs; collapsing it to undefined would drop the field and
        // leave a previously-set date in place (#849).
        acquiredDate: d.acquiredDate,
        ...(lastPlayedChanged &&
          d.lastPlayedDate !== undefined && {
            lastPlayedAt: lastPlayedTimestamp(d.lastPlayedDate),
          }),
      });
    }
  }

  return { adds, removes, updates };
}
