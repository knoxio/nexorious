import { api } from './client';

/** Observed evidence supporting a discovery recommendation. */
type DiscoveryReason =
  | {
      code:
        | 'recent_activity'
        | 'parked'
        | 'unplayed'
        | 'loved'
        | 'rated_highly'
        | 'completed_goal'
        | 'unfinished_goal'
        | 'open_ended';
    }
  | { code: 'preferred_genre' | 'related_expertise'; genre: string };

/** A game with explainable reasons for appearing in a recommendation group. */
export interface DiscoveryRecommendation {
  id: string;
  title: string;
  cover_art_url: string | null;
  reasons: DiscoveryReason[];
}

/** The server ranks these independent groups using the user's available evidence. */
export interface DiscoveryGroups {
  resume: DiscoveryRecommendation[];
  rediscover: DiscoveryRecommendation[];
  unplayed: DiscoveryRecommendation[];
}

/** Recommendations from the signed-in user's playable collection. */
export function getDiscovery(): Promise<DiscoveryGroups> {
  return api.get<DiscoveryGroups>('/user-games/discovery');
}
