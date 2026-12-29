import { Archive, Check, CircleDashed, Clock, EyeOff, Gamepad2, Play, Trophy } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { cn } from '@/lib/utils';
import { useDateFormat } from '@/hooks/use-date-format';
import { engagementColor } from '@/lib/engagement-colors';
import type { PlayStatus, EngagementStatus, GameStatusFields } from '@/types';
import { StatusLabel } from './status-label';

const icons = {
  playing: Play,
  active: Gamepad2,
  recently_played: Clock,
  parked: Archive,
  played_previously: Clock,
  unplayed: CircleDashed,
  unknown: CircleDashed,
  retired: EyeOff,
} satisfies Record<EngagementStatus, typeof Play>;

interface EngagementLabelProps {
  status: EngagementStatus;
  variant?: 'plain' | 'chip';
  className?: string;
}

/** The server-derived activity state, as a labelled and coloured icon. */
export function EngagementLabel({ status, variant = 'plain', className }: EngagementLabelProps) {
  const { t } = useTranslation('games');
  const Icon = icons[status];
  const color = engagementColor(status);
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1 text-body-sm font-medium',
        variant === 'chip' && 'whitespace-nowrap rounded-sm px-1.5 py-0.5',
        className,
      )}
      style={{
        color,
        ...(variant === 'chip' && {
          backgroundColor: `color-mix(in oklab, ${color} 12%, var(--card))`,
        }),
      }}
    >
      <Icon className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      {t(`engagement.status.${status}`)}
    </span>
  );
}

interface GameStatusLabelsProps {
  game: GameStatusFields & { play_status: PlayStatus | null };
  variant?: 'plain' | 'chip';
  className?: string;
}

/** Display activity and explicit milestones together. Older API responses retain their status. */
export function GameStatusLabels({ game, variant = 'plain', className }: GameStatusLabelsProps) {
  const { t } = useTranslation('games');
  if (!game.engagement) {
    return game.play_status ? (
      <StatusLabel status={game.play_status} variant={variant} className={className} />
    ) : null;
  }
  return (
    <span className={cn('inline-flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5', className)}>
      <EngagementLabel status={game.engagement} variant={variant} />
      {game.completion_status === 'completed' && (
        <span className="inline-flex items-center gap-1 text-body-sm font-medium">
          <Check className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          {t('engagement.outcome.completed')}
        </span>
      )}
      {game.completion_type === 'open_ended' && (
        <span className="text-body-sm text-muted-foreground">
          {t('engagement.types.open_ended')}
        </span>
      )}
      {game.mastery && (
        <span className="inline-flex items-center gap-1 text-body-sm text-muted-foreground">
          <Trophy className="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          {t('engagement.masterySummary', { level: t(`engagement.levels.${game.mastery}`) })}
        </span>
      )}
    </span>
  );
}

/** The latest credible play date, shown separately from the engagement label. */
export function LastPlayedLabel({ date }: { date: string }) {
  const { t } = useTranslation('games');
  const { formatDate } = useDateFormat();
  return (
    <span className="text-caption text-muted-foreground">
      {t('engagement.lastPlayedOn', { date: formatDate(date) })}
    </span>
  );
}
