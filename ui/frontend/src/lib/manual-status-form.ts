import type { CompletionType, CompletionStatus, MasteryLevel, GameStatusFields } from '@/types';
import type { GameStatusUpdateData } from '@/api/games';
import { toDateInputValue } from '@/lib/game-utils';

/** Editable independently managed fields. */
export interface ManualStatusState {
  completionType: CompletionType;
  completionStatus: CompletionStatus;
  completedDate: string;
  mastery: MasteryLevel | null;
  retired: boolean;
}

/** Initialize an editable form without inferring any historical outcomes. */
export function statusFormState(game: GameStatusFields): ManualStatusState {
  return {
    completionType: game.completion_type ?? 'unclassified',
    completionStatus: game.completion_status ?? 'unknown',
    completedDate: toDateInputValue(game.completed_at ?? undefined),
    mastery: game.mastery ?? null,
    retired: game.retired ?? false,
  };
}

/** Only explicitly edited fields are submitted, preserving independent values during sync. */
export function statusFormUpdate(
  original: ManualStatusState,
  state: ManualStatusState,
): GameStatusUpdateData {
  const patch: GameStatusUpdateData = {};
  if (state.completionType !== original.completionType) patch.completionType = state.completionType;
  if (state.completionStatus !== original.completionStatus)
    patch.completionStatus = state.completionStatus;
  if (state.completedDate !== original.completedDate) {
    patch.completedAt = state.completedDate ? `${state.completedDate}T00:00:00Z` : null;
  }
  if (state.mastery !== original.mastery) patch.mastery = state.mastery;
  if (state.retired !== original.retired) patch.retired = state.retired;
  return patch;
}
