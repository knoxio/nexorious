import { useStatusLabels } from '@/hooks/use-status-labels';
import { useTranslation } from 'react-i18next';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { StatusLabel } from '@/components/games/status-label';
import { formatHoursPlayed } from '@/lib/game-utils';
import { statusColor } from '@/lib/play-status';
import { cn } from '@/lib/utils';
import {
  PlayStatus,
  ENGAGEMENT_STATUSES,
  COMPLETION_STATUSES,
  COMPLETION_TYPES,
  type EngagementStatus,
  type CompletionStatus,
  type CompletionType,
} from '@/types';
import { EngagementLabel } from '@/components/games/engagement-status-label';
import { Link } from '@tanstack/react-router';
import { engagementColor } from '@/lib/engagement-colors';

interface CollectionStats {
  totalGames: number;
  completionStats: Record<PlayStatus, number>;
  engagementStats?: Partial<Record<EngagementStatus, number>>;
  completionOutcomeStats?: Partial<Record<CompletionStatus, number>>;
  completionTypeStats?: Partial<Record<CompletionType, number>>;
  completionOutcomeRate?: number;
  ownershipStats: Record<string, number>;
  platformStats: Record<string, number>;
  genreStats: Record<string, number>;
  pileOfShame: number;
  completionRate: number;
  averageRating: number | null;
  totalHoursPlayed: number;
}

interface StatsProps {
  stats: CollectionStats;
}

// Order of play statuses in the bar and its legend
const statusOrder: PlayStatus[] = [
  PlayStatus.NOT_STARTED,
  PlayStatus.IN_PROGRESS,
  PlayStatus.COMPLETED,
  PlayStatus.MASTERED,
  PlayStatus.DOMINATED,
  PlayStatus.SHELVED,
  PlayStatus.DROPPED,
  PlayStatus.NOT_INTERESTED,
  PlayStatus.REPLAY,
];

/** The collection's totals, as big figures. */
export function DashboardFigures({ stats }: StatsProps) {
  const { t } = useTranslation('games');
  const { totalGames, completionStats, completionRate, totalHoursPlayed, pileOfShame } = stats;

  // Calculate active games (in progress + replay)
  const activeGames = stats.engagementStats
    ? (stats.engagementStats.playing ?? 0) + (stats.engagementStats.active ?? 0)
    : (completionStats[PlayStatus.IN_PROGRESS] || 0) + (completionStats[PlayStatus.REPLAY] || 0);

  const figures: Array<{ label: string; value: string | number }> = [
    { label: t('dashboard.totalGames'), value: totalGames },
    {
      label: t('dashboard.completionRate'),
      value: t('dashboard.percent', {
        value: (stats.completionOutcomeRate ?? completionRate).toFixed(1),
      }),
    },
    { label: t('dashboard.totalHours'), value: formatHoursPlayed(totalHoursPlayed) },
    { label: t('dashboard.activeGames'), value: activeGames },
    {
      label: t(stats.engagementStats ? 'engagement.playedCount' : 'dashboard.pileOfShame'),
      value: stats.engagementStats ? (stats.engagementStats.unplayed ?? 0) : pileOfShame,
    },
  ];

  return (
    <Card>
      <CardContent className="p-6">
        <dl className="grid grid-cols-2 gap-x-6 gap-y-5 sm:grid-cols-3 lg:grid-cols-5">
          {figures.map(({ label, value }) => (
            <div key={label} className="flex min-w-0 flex-col-reverse gap-1">
              <dt className="text-caption text-muted-foreground">{label}</dt>
              {/* Numbers in the foreground colour, never coloured. */}
              <dd className="truncate text-display text-foreground tabular-nums">{value}</dd>
            </div>
          ))}
        </dl>
      </CardContent>
    </Card>
  );
}

/** How the games are spread over the play statuses: a bar and its legend. */
export function StatusBreakdown({ stats }: StatsProps) {
  const { t } = useTranslation('games');
  const { playStatusLabel } = useStatusLabels();
  const { totalGames, completionStats } = stats;

  if (stats.engagementStats) return <EngagementBreakdown stats={stats} />;

  const counts = statusOrder.map((status) => ({
    status,
    count: completionStats[status] || 0,
  }));
  const segments = counts.filter(({ count }) => count > 0);
  const barLabel = t('dashboard.statusBarLabel', {
    list: counts
      .map(({ status, count }) =>
        t('dashboard.statusBarItem', { status: playStatusLabel(status), count }),
      )
      .join(', '),
  });

  return (
    <Card>
      <CardHeader>
        <h2 className="text-heading-lg">{t('dashboard.progressBreakdown')}</h2>
      </CardHeader>
      <CardContent className="space-y-5">
        <div
          role="img"
          aria-label={barLabel}
          className={cn(
            'flex h-3 w-full gap-px overflow-hidden rounded-sm',
            segments.length === 0 ? 'bg-muted' : 'bg-card',
          )}
        >
          {segments.map(({ status, count }) => (
            <span
              key={status}
              className="h-full min-w-[3px]"
              style={{ flexGrow: count, flexBasis: 0, backgroundColor: statusColor(status) }}
            />
          ))}
        </div>

        <ul className="grid grid-cols-1 gap-x-6 gap-y-2 sm:grid-cols-2 lg:grid-cols-4">
          {counts.map(({ status, count }) => (
            <li key={status} className="flex min-w-0 flex-col">
              <StatusLabel status={status} />
              <span className="text-body-sm text-muted-foreground tabular-nums">
                {t('dashboard.statusShare', {
                  count,
                  percent: (totalGames > 0 ? (count / totalGames) * 100 : 0).toFixed(1),
                })}
              </span>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}

function EngagementBreakdown({ stats }: StatsProps) {
  const { t } = useTranslation('games');
  const counts = ENGAGEMENT_STATUSES.map((status) => ({
    status,
    count: stats.engagementStats?.[status] ?? 0,
  }));
  const segments = counts.filter(({ count }) => count > 0);
  const engagementTotal = counts.reduce((sum, { count }) => sum + count, 0);
  const active = (stats.engagementStats?.playing ?? 0) + (stats.engagementStats?.active ?? 0);
  const groups = [
    {
      title: t('engagement.current'),
      values: ['playing'],
      count: stats.engagementStats?.playing ?? 0,
    },
    { title: t('engagement.activeLibrary'), values: ['playing', 'active'], count: active },
    {
      title: t('engagement.recent'),
      values: ['recently_played'],
      count: stats.engagementStats?.recently_played ?? 0,
    },
    {
      title: t('engagement.rediscover'),
      values: ['parked'],
      count: stats.engagementStats?.parked ?? 0,
    },
  ];
  return (
    <Card>
      <CardHeader>
        <h2 className="text-heading-lg">{t('engagement.breakdown')}</h2>
      </CardHeader>
      <CardContent className="space-y-5">
        <div className="grid grid-cols-2 gap-3 md:grid-cols-4">
          {groups.map(({ title, values, count }) => (
            <Link
              key={title}
              to="/games"
              search={{ engagement: values, sort: 'last_played', order: 'desc' }}
              className="rounded-md border p-3 hover:bg-muted/50"
            >
              <div className="text-heading-lg tabular-nums">{count}</div>
              <div className="text-body-sm text-muted-foreground">{title}</div>
            </Link>
          ))}
        </div>
        <div
          role="img"
          aria-label={t('dashboard.statusBarLabel', {
            list: counts
              .map(({ status, count }) =>
                t('dashboard.statusBarItem', { status: t(`engagement.status.${status}`), count }),
              )
              .join(', '),
          })}
          className={cn(
            'flex h-3 w-full gap-px overflow-hidden rounded-sm',
            segments.length === 0 ? 'bg-muted' : 'bg-card',
          )}
        >
          {segments.map(({ status, count }) => (
            <span
              key={status}
              className="h-full min-w-[3px]"
              style={{ flexGrow: count, flexBasis: 0, backgroundColor: engagementColor(status) }}
            />
          ))}
        </div>
        <ul className="grid grid-cols-1 gap-x-6 gap-y-2 sm:grid-cols-2 lg:grid-cols-4">
          {counts.map(({ status, count }) => (
            <li key={status}>
              <Link
                to="/games"
                search={{ engagement: [status] }}
                aria-label={t('dashboard.statusBarItem', {
                  status: t(`engagement.status.${status}`),
                  count,
                })}
                className="flex flex-col hover:underline"
              >
                <EngagementLabel status={status} />
                <span className="text-body-sm text-muted-foreground tabular-nums">
                  {t('dashboard.statusShare', {
                    count,
                    percent: (engagementTotal > 0 ? (count / engagementTotal) * 100 : 0).toFixed(1),
                  })}
                </span>
              </Link>
            </li>
          ))}
        </ul>
        {stats.completionOutcomeStats && (
          <div className="space-y-2 border-t pt-4">
            <h3 className="text-heading-md">{t('engagement.completionBreakdown')}</h3>
            <ul className="grid grid-cols-3 gap-3">
              {COMPLETION_STATUSES.map((status) => (
                <li key={status}>
                  <Link
                    to="/games"
                    search={{ completionStatus: [status] }}
                    aria-label={t('dashboard.statusBarItem', {
                      status: t(`engagement.outcome.${status}`),
                      count: stats.completionOutcomeStats?.[status] ?? 0,
                    })}
                    className="hover:underline"
                  >
                    <span className="block text-body-sm text-muted-foreground">
                      {t(`engagement.outcome.${status}`)}
                    </span>
                    <span className="font-medium tabular-nums">
                      {stats.completionOutcomeStats?.[status] ?? 0}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        )}
        {stats.completionTypeStats && (
          <div className="space-y-2 border-t pt-4">
            <h3 className="text-heading-md">{t('engagement.completionTypeBreakdown')}</h3>
            <ul className="grid grid-cols-3 gap-3">
              {COMPLETION_TYPES.map((type) => (
                <li key={type}>
                  <Link
                    to="/games"
                    search={{ completionType: [type] }}
                    aria-label={t('dashboard.statusBarItem', {
                      status: t(`engagement.types.${type}`),
                      count: stats.completionTypeStats?.[type] ?? 0,
                    })}
                    className="hover:underline"
                  >
                    <span className="block text-body-sm text-muted-foreground">
                      {t(`engagement.types.${type}`)}
                    </span>
                    <span className="font-medium tabular-nums">
                      {stats.completionTypeStats?.[type] ?? 0}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
            <Link
              to="/games"
              search={{ completionType: ['unclassified'] }}
              className="text-body-sm text-primary hover:underline"
            >
              {t('engagement.review')}
            </Link>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
