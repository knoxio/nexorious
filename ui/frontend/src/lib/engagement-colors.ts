import { statusColor } from '@/lib/play-status';
import { PlayStatus, type EngagementStatus, type GameStatusFields } from '@/types';

const colors: Record<EngagementStatus, PlayStatus> = {
  playing: PlayStatus.IN_PROGRESS,
  active: PlayStatus.REPLAY,
  recently_played: PlayStatus.COMPLETED,
  parked: PlayStatus.SHELVED,
  played_previously: PlayStatus.SHELVED,
  unplayed: PlayStatus.NOT_STARTED,
  unknown: PlayStatus.NOT_STARTED,
  retired: PlayStatus.NOT_INTERESTED,
};

/** Colour used for an engagement marker, using the existing status tokens. */
export function engagementColor(status: EngagementStatus): string {
  return statusColor(colors[status]);
}

/** Returns the colour of the activity marker, retaining old data's legacy marker. */
export function gameStatusColor(game: GameStatusFields & { play_status: PlayStatus }): string {
  return game.engagement ? engagementColor(game.engagement) : statusColor(game.play_status);
}
