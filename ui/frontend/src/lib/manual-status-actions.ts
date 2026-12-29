import type { TFunction } from 'i18next';
import type { GameStatusUpdateData } from '@/api/games';
import {
  COMPLETION_STATUSES,
  COMPLETION_TYPES,
  MASTERY_LEVELS,
  type GameStatusFields,
} from '@/types';

interface StatusAction {
  id: string;
  label: string;
  group: string;
  checked?: boolean;
  updates: GameStatusUpdateData;
}

/** Single-field updates shared by shortcut and bulk status actions. */
export function manualStatusActions(
  t: TFunction<'games'>,
  game?: GameStatusFields,
): StatusAction[] {
  const completionTypeGroup = t('engagement.completionType');
  const completionStatusGroup = t('engagement.completionStatus');
  const masteryGroup = t('engagement.mastery');
  const engagementGroup = t('engagement.engagement');
  return [
    ...COMPLETION_TYPES.map((value) => ({
      id: `completion-type:${value}`,
      label: t(`engagement.types.${value}`),
      group: completionTypeGroup,
      checked: game?.completion_type === value,
      updates: { completionType: value },
    })),
    ...COMPLETION_STATUSES.map((value) => ({
      id: `completion-status:${value}`,
      label: t(`engagement.outcome.${value}`),
      group: completionStatusGroup,
      checked: game?.completion_status === value,
      updates: { completionStatus: value },
    })),
    ...MASTERY_LEVELS.map((value) => ({
      id: `mastery:${value}`,
      label: t(`engagement.levels.${value}`),
      group: masteryGroup,
      checked: game?.mastery === value,
      updates: { mastery: value },
    })),
    {
      id: 'mastery:unset',
      label: t('engagement.unset'),
      group: masteryGroup,
      checked: game?.mastery == null,
      updates: { mastery: null },
    },
    {
      id: 'retire',
      label: t('engagement.retire'),
      group: engagementGroup,
      checked: game?.retired === true,
      updates: { retired: true },
    },
    {
      id: 'restore',
      label: t('engagement.restore'),
      group: engagementGroup,
      checked: game?.retired === false,
      updates: { retired: false },
    },
  ];
}
