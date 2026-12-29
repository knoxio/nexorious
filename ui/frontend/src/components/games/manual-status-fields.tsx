import { useTranslation } from 'react-i18next';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  COMPLETION_TYPES,
  COMPLETION_STATUSES,
  MASTERY_LEVELS,
  type GameStatusFields,
} from '@/types';
import type { ManualStatusState } from '@/lib/manual-status-form';
import { EngagementLabel } from './engagement-status-label';

interface ManualStatusFieldsProps {
  game: GameStatusFields;
  value: ManualStatusState;
  onChange: (value: ManualStatusState) => void;
}

/** Independent user choices, with the current computed engagement shown as read-only data. */
export function ManualStatusFields({ game, value, onChange }: ManualStatusFieldsProps) {
  const { t } = useTranslation('games');
  return (
    <>
      {game.engagement && (
        <div className="flex flex-col gap-2">
          <Label>{t('engagement.engagement')}</Label>
          <EngagementLabel status={game.engagement} />
          <p className="text-body-sm text-muted-foreground">{t('engagement.automatic')}</p>
        </div>
      )}
      <div className="grid grid-cols-1 gap-x-6 gap-y-4 md:grid-cols-2">
        <div className="flex flex-col gap-2">
          <Label htmlFor="completion-type">{t('engagement.completionType')}</Label>
          <Select
            value={value.completionType}
            onValueChange={(selected) => {
              const completionType = COMPLETION_TYPES.find((v) => v === selected);
              if (completionType) onChange({ ...value, completionType });
            }}
          >
            <SelectTrigger id="completion-type">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {COMPLETION_TYPES.map((type) => (
                <SelectItem key={type} value={type}>
                  {t(`engagement.types.${type}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="flex flex-col gap-2">
          <Label htmlFor="completion-status">{t('engagement.completionStatus')}</Label>
          <Select
            value={value.completionStatus}
            onValueChange={(selected) => {
              const completionStatus = COMPLETION_STATUSES.find((v) => v === selected);
              if (completionStatus)
                onChange({
                  ...value,
                  completionStatus,
                  completedDate: completionStatus === 'completed' ? value.completedDate : '',
                });
            }}
          >
            <SelectTrigger id="completion-status">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {COMPLETION_STATUSES.map((status) => (
                <SelectItem key={status} value={status}>
                  {t(`engagement.outcome.${status}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        {value.completionStatus === 'completed' && (
          <div className="flex flex-col gap-2">
            <Label htmlFor="completion-date">{t('engagement.completedAt')}</Label>
            <Input
              id="completion-date"
              type="date"
              value={value.completedDate}
              onChange={(e) => onChange({ ...value, completedDate: e.target.value })}
            />
          </div>
        )}
        <div className="flex flex-col gap-2">
          <Label htmlFor="mastery">{t('engagement.mastery')}</Label>
          <Select
            value={value.mastery ?? 'unset'}
            onValueChange={(selected) =>
              onChange({ ...value, mastery: MASTERY_LEVELS.find((v) => v === selected) ?? null })
            }
          >
            <SelectTrigger id="mastery">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="unset">{t('engagement.unset')}</SelectItem>
              {MASTERY_LEVELS.map((level) => (
                <SelectItem key={level} value={level}>
                  {t(`engagement.levels.${level}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="flex flex-col gap-2">
          <div className="flex items-center gap-2">
            <Checkbox
              id="retired"
              checked={value.retired}
              onCheckedChange={(checked) => onChange({ ...value, retired: checked === true })}
            />
            <Label htmlFor="retired">{t('engagement.retired')}</Label>
          </div>
          <p className="text-body-sm text-muted-foreground">{t('engagement.retiredHint')}</p>
        </div>
      </div>
    </>
  );
}
