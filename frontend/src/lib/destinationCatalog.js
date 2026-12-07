import { destinationsAPI } from '@/lib/api';
import { fetchAllSettings } from '@/utils/settings';

function readApiDestinations(response) {
  const data = response?.data;
  if (Array.isArray(data?.data?.destinations)) return data.data.destinations;
  if (Array.isArray(data?.destinations)) return data.destinations;
  return [];
}

function destinationKey(destination) {
  return String(destination?.slug || destination?.name || destination?.id || '')
    .trim()
    .toLowerCase();
}

export async function fetchDestinationCatalog() {
  const [settingsResult, apiResult] = await Promise.allSettled([
    fetchAllSettings(),
    destinationsAPI.getAll({ limit: 200 }),
  ]);
  const settings = settingsResult.status === 'fulfilled' ? settingsResult.value : null;
  const savedCatalog = Array.isArray(settings?.destinations_catalog)
    ? settings.destinations_catalog
    : [];
  const apiDestinations =
    apiResult.status === 'fulfilled' ? readApiDestinations(apiResult.value) : [];

  if (apiResult.status === 'rejected' && savedCatalog.length === 0) {
    throw apiResult.reason;
  }

  const merged = new Map();
  for (const destination of apiDestinations) {
    const key = destinationKey(destination);
    if (key) merged.set(key, destination);
  }
  for (const destination of savedCatalog) {
    const key = destinationKey(destination);
    if (key) merged.set(key, { ...merged.get(key), ...destination });
  }

  return Array.from(merged.values());
}
