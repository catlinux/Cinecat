import type { LayoutServerLoad } from './$types';
import { ApiError } from '$lib/api';
import type { SectionsResponse } from '$lib/api';
import { createApiClient } from '$lib/api-factory';
import { clearSessionCookie } from '$lib/session';
import { DEFAULT_PUBLIC_UI, parsePublicUI, type PublicUI } from '$lib/settings';
import { webVersion } from '$lib/version';

const ALL_SECTIONS: SectionsResponse = {
	movies: true,
	series: true,
	collections: true
};

// Expone en el layout si hay sesión y si el usuario es administrador. La
// consulta del rol solo se hace con sesión; si la API falla, se oculta la
// administración sin romper la página. La versión del servidor es pública y
// también se consulta sin sesión; si no responde, el pie usa la de la web.
export const load: LayoutServerLoad = async ({ locals, fetch, url, cookies }) => {
	const pathname = url?.pathname ?? '';
	const isHome = pathname === '/';
	const activeCategory:
		| 'movies'
		| 'collections'
		| 'series'
		| 'videos'
		| 'music'
		| 'photos'
		| 'favorites'
		| 'watchlist'
		| 'history'
		| null =
		pathname === '/favorites'
			? 'favorites'
			: pathname === '/watchlist'
				? 'watchlist'
				: pathname === '/history'
					? 'history'
				: pathname === '/music' || pathname.startsWith('/music/')
					? 'music'
					: pathname === '/photos' || pathname.startsWith('/photos/')
						? 'photos'
						: pathname === '/videos' || pathname.startsWith('/videos/')
						? 'videos'
						: pathname === '/movies' ||
							  pathname.startsWith('/movies/') ||
							  pathname.startsWith('/items/')
							? 'movies'
							: pathname === '/collections' || pathname.startsWith('/collections/')
								? 'collections'
								: pathname === '/series' || pathname.startsWith('/series/')
									? 'series'
									: null;

	const api = createApiClient(fetch);
	const versionPromise = api.getServerVersion();
	let serverVersion: string | null = null;
	let serverCommit: string | null = null;

	if (!locals.sessionToken) {
		try {
			const info = await versionPromise;
			serverVersion = info.server;
			serverCommit = info.commit || null;
		} catch {
			serverVersion = null;
		}

		locals.publicUI = DEFAULT_PUBLIC_UI;
		return {
			hasSession: false,
			isAdmin: false,
			hasVideo: true,
			hasClips: false,
			hasMusic: false,
			hasPhotos: false,
			hasAnyLibraryAccess: false,
			sections: ALL_SECTIONS,
			isHome,
			activeCategory,
			serverVersion,
			serverCommit,
			webVersion,
			ui: DEFAULT_PUBLIC_UI
		};
	}

	const token = locals.sessionToken;
	const [versionResult, settingsResult, userResult, librariesResult, sectionsResult] =
		await Promise.allSettled([
			versionPromise,
			api.getPublicSettings(token),
			api.getCurrentUser(token),
			api.listLibraries(token),
			api.getSections(token)
		]);

	if (versionResult.status === 'fulfilled') {
		serverVersion = versionResult.value.server;
		serverCommit = versionResult.value.commit || null;
	}

	let ui: PublicUI = DEFAULT_PUBLIC_UI;
	if (settingsResult.status === 'fulfilled') {
		try {
			ui = parsePublicUI(settingsResult.value);
		} catch {
			ui = DEFAULT_PUBLIC_UI;
		}
	}
	locals.publicUI = ui;

	let isAdmin = false;
	let allLibraries = false;
	if (userResult.status === 'fulfilled') {
		isAdmin = userResult.value.role === 'admin';
		allLibraries = userResult.value.all_libraries === true;
	} else if (userResult.reason instanceof ApiError && userResult.reason.status === 401) {
		// La sesión ya no vale en el servidor: se limpia la cookie para que el
		// menú y /login no sigan mostrando un estado autenticado.
		if (cookies) {
			clearSessionCookie(cookies, url.protocol === 'https:');
		}
		locals.sessionToken = null;
		return {
			hasSession: false,
			isAdmin: false,
			hasVideo: true,
			hasClips: false,
			hasMusic: false,
			hasPhotos: false,
			hasAnyLibraryAccess: false,
			sections: ALL_SECTIONS,
			isHome,
			activeCategory,
			serverVersion,
			serverCommit,
			webVersion,
			ui
		};
	}

	const unrestricted = isAdmin || allLibraries;
	let hasVideo = unrestricted;
	let hasClips = unrestricted;
	let hasMusic = unrestricted;
	let hasPhotos = false;
	let hasAnyLibraryAccess = unrestricted;
	if (librariesResult.status === 'fulfilled') {
		const visible = librariesResult.value.libraries ?? [];
		hasVideo = unrestricted || visible.some((library) => library.kind === 'video');
		hasClips = unrestricted || visible.some((library) => library.kind === 'clips');
		hasMusic = unrestricted || visible.some((library) => library.kind === 'music');
		// Fotos solo aparece si existe una biblioteca real, también para admin.
		hasPhotos = visible.some((library) => library.kind === 'photos');
		hasAnyLibraryAccess = unrestricted || visible.length > 0;
	}

	// Si las secciones no se pueden consultar, la navegación debe seguir
	// mostrando todo: un fallo de red no puede ocultar contenido al usuario.
	let sections: SectionsResponse = ALL_SECTIONS;
	if (sectionsResult.status === 'fulfilled') {
		sections = sectionsResult.value;
	}

	return {
		hasSession: true,
		isAdmin,
		hasVideo,
		hasClips,
		hasMusic,
		hasPhotos,
		hasAnyLibraryAccess,
		sections,
		isHome,
		activeCategory,
		serverVersion,
		serverCommit,
		webVersion,
		ui
	};
};
