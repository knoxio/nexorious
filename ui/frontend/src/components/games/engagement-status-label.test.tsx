import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { PlayStatus } from '@/types';
import { GameStatusLabels } from './engagement-status-label';

describe('independent status display', () => {
  it('shows playing and completed together, with optional expert mastery', () => {
    render(
      <GameStatusLabels
        game={{
          play_status: PlayStatus.COMPLETED,
          engagement: 'playing',
          completion_type: 'completable',
          completion_status: 'completed',
          mastery: 'expert',
        }}
      />,
    );
    expect(screen.getByText('Playing')).toBeInTheDocument();
    expect(screen.getByText('Completed')).toBeInTheDocument();
    expect(screen.getByText('Mastery: Expert')).toBeInTheDocument();
  });

  it('shows parked open-ended mastery without assuming completion', () => {
    render(
      <GameStatusLabels
        game={{
          play_status: PlayStatus.IN_PROGRESS,
          engagement: 'parked',
          completion_type: 'open_ended',
          completion_status: 'unknown',
          mastery: 'expert',
        }}
      />,
    );
    expect(screen.getByText('Parked')).toBeInTheDocument();
    expect(screen.getByText('Open-ended')).toBeInTheDocument();
    expect(screen.queryByText('Completed')).not.toBeInTheDocument();
    expect(screen.queryByText('In Progress')).not.toBeInTheDocument();
  });
});
