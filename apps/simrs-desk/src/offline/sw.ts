import {
  CacheFirst,
  NetworkOnly,
  Serwist,
  StaleWhileRevalidate,
  type PrecacheEntry,
} from 'serwist';

declare const self: ServiceWorkerGlobalScope & {
  __SW_MANIFEST?: Array<PrecacheEntry | string>;
};

const PHI_AND_API_PATH = /^\/(?:api|fhir|patients|clinical|casemix|billing)\b/i;

/**
 * App Shell Service Worker:
 * - Strict NetworkOnly for all clinical/patient/API routes (never cache patient JSON in public HTTP Cache).
 * - CacheFirst for static App Shell bundles.
 * - StaleWhileRevalidate for public non-PHI reference dictionaries (ICD-10/ICD-9-CM/KFA).
 */
const serwist = new Serwist({
  precacheEntries: self.__SW_MANIFEST ?? [],
  skipWaiting: true,
  clientsClaim: true,
  runtimeCaching: [
    {
      matcher: ({ url }) => PHI_AND_API_PATH.test(url.pathname),
      handler: new NetworkOnly(),
    },
    {
      matcher: ({ url }) => url.pathname.startsWith('/dictionaries/'),
      handler: new StaleWhileRevalidate({
        cacheName: 'simrs-public-code-dictionaries-v1',
      }),
    },
    {
      matcher: ({ request }) =>
        request.destination === 'script' ||
        request.destination === 'style' ||
        request.destination === 'font' ||
        request.destination === 'image',
      handler: new CacheFirst({
        cacheName: 'simrs-app-shell-assets-v1',
      }),
    },
  ],
});

serwist.addEventListeners();
