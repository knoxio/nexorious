import { useQuery } from '@tanstack/react-query';
import { getDiscovery } from '@/api/discovery';
import { gameKeys } from './use-games';

/** Fetch the recommendation groups under the common library cache prefix. */
export function useDiscovery() {
  return useQuery({
    queryKey: [...gameKeys.all, 'discovery'],
    queryFn: getDiscovery,
  });
}
