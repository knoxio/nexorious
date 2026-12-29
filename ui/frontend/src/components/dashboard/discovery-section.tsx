import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { DiscoveryGroups, DiscoveryRecommendation } from '@/api/discovery';
import { RelatedGameCover } from '@/components/games/game-dlc-section';
import { useDiscovery } from '@/hooks/use-discovery';

const INTENTS = ['resume', 'rediscover', 'unplayed'] as const satisfies ReadonlyArray<
  keyof DiscoveryGroups
>;

function RecommendationTile({ recommendation }: { recommendation: DiscoveryRecommendation }) {
  const { t } = useTranslation('games');
  return (
    <li className="w-40 shrink-0 snap-start space-y-1">
      <Link
        to="/games/$id"
        params={{ id: recommendation.id }}
        className="group block space-y-2 rounded-lg focus-visible:outline-2 focus-visible:outline-ring"
      >
        <RelatedGameCover url={recommendation.cover_art_url} />
        <span className="line-clamp-2 text-sm font-semibold group-hover:underline">
          {recommendation.title}
        </span>
      </Link>
      <ul className="space-y-1 text-xs text-muted-foreground">
        {recommendation.reasons.map((reason) => (
          <li key={reason.code}>
            {reason.code === 'preferred_genre' || reason.code === 'related_expertise'
              ? t(`discovery.reason.${reason.code}`, { genre: reason.genre })
              : t(`discovery.reason.${reason.code}`)}
          </li>
        ))}
      </ul>
    </li>
  );
}

/** Personalized, explainable recommendations for distinct play intents. */
export function DiscoverySection() {
  const { t } = useTranslation('games');
  const { data } = useDiscovery();
  if (!data || INTENTS.every((intent) => data[intent].length === 0)) {
    return null;
  }

  return (
    <section className="space-y-6">
      <h2 className="text-heading-lg">{t('discovery.title')}</h2>
      {INTENTS.map((intent) =>
        data[intent].length > 0 ? (
          <section key={intent} className="space-y-2">
            <h3 className="text-heading-md">{t(`discovery.intent.${intent}`)}</h3>
            <ul className="flex snap-x snap-mandatory gap-4 overflow-x-auto overscroll-x-contain pb-3">
              {data[intent].map((recommendation) => (
                <RecommendationTile key={recommendation.id} recommendation={recommendation} />
              ))}
            </ul>
          </section>
        ) : null,
      )}
    </section>
  );
}
