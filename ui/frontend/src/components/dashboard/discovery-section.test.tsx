import { describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@/test/test-utils';
import { DiscoverySection } from './discovery-section';
import { getDiscovery } from '@/api/discovery';
import { gameKeys } from '@/hooks/use-games';

vi.mock('@/api/discovery', () => ({ getDiscovery: vi.fn() }));

const mockGetDiscovery = vi.mocked(getDiscovery);

describe('DiscoverySection', () => {
  it('hides empty groups and renders no shelf when none are available', async () => {
    mockGetDiscovery.mockResolvedValue({ resume: [], rediscover: [], unplayed: [] });
    const { container, queryClient } = render(<DiscoverySection />);
    await waitFor(() =>
      expect(queryClient.getQueryState([...gameKeys.all, 'discovery'])?.status).toBe('success'),
    );
    expect(container.firstChild).toBeNull();
  });

  it('shows recommendations with truthful evidence and keeps empty intents hidden', async () => {
    mockGetDiscovery.mockResolvedValue({
      resume: [
        {
          id: '1',
          title: 'A replayed game',
          cover_art_url: null,
          reasons: [
            { code: 'recent_activity' },
            { code: 'rated_highly' },
            { code: 'completed_goal' },
          ],
        },
      ],
      rediscover: [],
      unplayed: [
        {
          id: '2',
          title: 'A new game',
          cover_art_url: null,
          reasons: [{ code: 'unplayed' }, { code: 'related_expertise', genre: 'Puzzle' }],
        },
      ],
    });
    render(<DiscoverySection />);
    expect(await screen.findByRole('heading', { name: 'Resume playing' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Try an unplayed game' })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Rediscover games' })).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'A replayed game' })).toBeInTheDocument();
    expect(screen.getByText('You rated this game highly')).toBeInTheDocument();
    expect(screen.getByText('Previously completed a goal')).toBeInTheDocument();
    expect(screen.getByText('You have expertise in another Puzzle game')).toBeInTheDocument();
  });
});
