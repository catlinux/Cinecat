import { redirect } from '@sveltejs/kit';
import { ApiError } from '$lib/api';
import { ConfigurationError, createApiClient } from '$lib/api-factory';
import { requireSessionToken } from '$lib/session';
import type { PageServerLoad } from './$types';

const LEGACY_CARTELERA_PARAMS = ['q', 'page', 'letter', 'genre', 'sort'];

async function fetchSeriesTotal(
	api: ReturnType<typeof createApiClient>,
	token: string
): Promise<number | null> {
	try {
		const series = await api.getSeries({ limit: 1 }, token);
		return series.total;
	} catch (error) {
		if (error instanceof ApiError && error.status === 401) {
			redirect(303, '/login');
		}
		return null;
	}
}

export const load: PageServerLoad = async ({ locals, fetch, url }) => {
	if (LEGACY_CARTELERA_PARAMS.some((param) => url.searchParams.has(param))) {
		redirect(308, `/movies${url.search}`);
	}

	const token = requireSessionToken(locals);
	const api = createApiClient(fetch);

	const [collectionsResult, homeResult] = await Promise.allSettled([
		api.getCollections({ limit: 1 }, token),
		api.getHome(token)
	]);

	if (collectionsResult.status === 'rejected') {
		if (collectionsResult.reason instanceof ApiError && collectionsResult.reason.status === 401) {
			redirect(303, '/login');
		}
	}
	const collectionsTotal =
		collectionsResult.status === 'fulfilled' ? collectionsResult.value.total : null;

	if (homeResult.status === 'fulfilled') {
		const home = homeResult.value;
		let seriesTotal: number | null = null;
		if (typeof home.counts.series === 'number' && Number.isFinite(home.counts.series)) {
			seriesTotal = home.counts.series;
		} else {
			seriesTotal = await fetchSeriesTotal(api, token);
		}
		return {
			moviesTotal: home.counts.movies,
			collectionsTotal,
			seriesTotal,
			hasClips: home.has_clips === true,
			hasMusic: home.has_music === true,
			continueWatching: home.continue ?? [],
			nextUp: home.next_up ?? [],
			recent: home.recent_movies ?? [],
			recentlyWatched: home.recently_watched ?? [],
			recentSeries: home.recent_series ?? [],
			watchlist: home.watchlist ?? [],
			favorites: home.favorites ?? [],
			errorMessage: null
		};
	}

	const error = homeResult.reason;
	if (error instanceof ApiError && error.status === 401) {
		redirect(303, '/login');
	}
	const seriesTotal = await fetchSeriesTotal(api, token);
	return {
		moviesTotal: 0,
		collectionsTotal,
		seriesTotal,
		hasClips: false,
		hasMusic: false,
		continueWatching: [],
		nextUp: [],
		recent: [],
		recentlyWatched: [],
		recentSeries: [],
		watchlist: [],
		favorites: [],
		errorMessage:
			error instanceof ConfigurationError
				? error.message
				: 'No se pudo cargar el portal. Inténtalo de nuevo en unos momentos.'
	};
};
