import { redirect } from '@sveltejs/kit';
import { ApiError } from '$lib/api';
import type {
	GenreCount,
	GenresResponse,
	ItemsResponse,
	UploadTargetsResponse
} from '$lib/api';
import { ConfigurationError, createApiClient } from '$lib/api-factory';
import {
	clearFiltersHref,
	filterChips,
	movieApiQuery,
	readMovieFilters
} from '$lib/movies';
import { clampPage, pageCount, pageHref } from '$lib/pagination';
import { requireSessionToken } from '$lib/session';
import { DEFAULT_PUBLIC_UI, listPageSize } from '$lib/settings';
import type { PageServerLoad } from './$types';

const ERROR_MESSAGE = 'No se pudo cargar la cartelera. Inténtalo de nuevo en unos momentos.';

type Settled<T> = { ok: true; value: T } | { ok: false; error: unknown };

async function settle<T>(promise: Promise<T>): Promise<Settled<T>> {
	try {
		return { ok: true, value: await promise };
	} catch (error) {
		return { ok: false, error };
	}
}

function emptyPage(
	filters: ReturnType<typeof readMovieFilters>,
	currentUrl: string,
	isAdmin: boolean,
	pageSize: number,
	message: string
) {
	return {
		items: [],
		total: 0,
		page: 1,
		last: 1,
		pageSize,
		filters,
		genres: [] as GenreCount[],
		isAdmin,
		unmatchedCount: 0,
		filterChips: filterChips(filters, currentUrl),
		clearHref: clearFiltersHref(currentUrl),
		currentUrl,
		errorMessage: message,
		uploadTargets: null as UploadTargetsResponse | null
	};
}

export const load: PageServerLoad = async ({ locals, fetch, url, parent }) => {
	const token = requireSessionToken(locals);
	const layout =
		typeof parent === 'function' ? await parent() : { isAdmin: false, ui: DEFAULT_PUBLIC_UI };
	const isAdmin = layout.isAdmin;
	const pageSize = listPageSize(layout.ui);
	const filters = readMovieFilters(url, isAdmin);
	const currentUrl = `${url.pathname}${url.search}`;
	const requestedPage = clampPage(url.searchParams.get('page'), Number.MAX_SAFE_INTEGER);
	const api = createApiClient(fetch);

	const [itemsResult, genresResult, unmatchedResult, uploadTargetsResult] = await Promise.all([
		settle(
			api.get<ItemsResponse>(
				`/api/v1/items?${movieApiQuery(filters, requestedPage, pageSize)}`,
				token
			)
		),
		settle(api.get<GenresResponse>('/api/v1/genres?kind=movie', token)),
		isAdmin
			? settle(api.get<ItemsResponse>('/api/v1/items?kind=movie&limit=1&unmatched=true', token))
			: Promise.resolve(null),
		isAdmin ? settle(api.getUploadTargets(token)) : Promise.resolve(null)
	]);

	if (!itemsResult.ok) {
		const error = itemsResult.error;
		if (error instanceof ApiError && error.status === 401) {
			redirect(303, '/login');
		}
		return emptyPage(
			filters,
			currentUrl,
			isAdmin,
			pageSize,
			error instanceof ConfigurationError ? error.message : ERROR_MESSAGE
		);
	}

	const items = itemsResult.value;
	const last = pageCount(items.total, pageSize);
	const page = clampPage(requestedPage, last);
	if (page !== requestedPage) {
		redirect(303, pageHref(url, page));
	}

	const genresError = genresResult && !genresResult.ok ? genresResult.error : null;
	if (genresError instanceof ApiError && genresError.status === 401) {
		redirect(303, '/login');
	}
	const genres = genresResult?.ok ? (genresResult.value.genres ?? []) : [];

	const unmatchedError = unmatchedResult && !unmatchedResult.ok ? unmatchedResult.error : null;
	if (unmatchedError instanceof ApiError && unmatchedError.status === 401) {
		redirect(303, '/login');
	}
	const unmatchedCount = unmatchedResult?.ok ? unmatchedResult.value.total : 0;

	const uploadError =
		uploadTargetsResult && !uploadTargetsResult.ok ? uploadTargetsResult.error : null;
	if (uploadError instanceof ApiError && uploadError.status === 401) {
		redirect(303, '/login');
	}
	const uploadTargets = uploadTargetsResult?.ok ? uploadTargetsResult.value : null;

	return {
		items: items.items,
		total: items.total,
		page,
		last,
		pageSize,
		filters,
		genres,
		isAdmin,
		unmatchedCount,
		filterChips: filterChips(filters, currentUrl),
		clearHref: clearFiltersHref(currentUrl),
		currentUrl,
		errorMessage: null,
		uploadTargets
	};
};
