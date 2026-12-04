import { render } from 'svelte/server';
import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import { DEFAULT_PUBLIC_UI } from '$lib/settings';
import { webVersion } from '$lib/version';
import Layout from './+layout.svelte';
import { load } from './+layout.server';

const children = createRawSnippet(() => ({
	render: () => '<p>Contenido</p>'
}));

function jsonResponse(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json' }
	});
}

function layoutData(overrides: Record<string, unknown> = {}) {
	return {
		hasSession: true,
		isAdmin: false,
		hasVideo: true,
		hasClips: false,
		hasMusic: false,
		hasPhotos: false,
		hasAnyLibraryAccess: true,
		sections: { movies: true, series: true, collections: true },
		isHome: false,
		activeCategory: null,
		serverVersion: null,
		serverCommit: null,
		webVersion,
		ui: DEFAULT_PUBLIC_UI,
		...overrides
	};
}

function loadEvent(fetchImpl: typeof fetch, pathname = '/music') {
	return {
		locals: { sessionToken: 'token-123' },
		fetch: fetchImpl,
		url: new URL(`http://localhost${pathname}`)
	};
}

const ALL_SECTIONS = { movies: true, series: true, collections: true };
const NO_SECTIONS = { movies: false, series: false, collections: false };

function layoutFetch(
	libraries: unknown[] = [],
	role: 'admin' | 'user' = 'user',
	allLibraries = false,
	sections?: { movies: boolean; series: boolean; collections: boolean }
) {
	const hasVideo = libraries.some(
		(library) => (library as { kind?: string }).kind === 'video'
	);
	const available = sections ?? (role === 'admin' || hasVideo ? ALL_SECTIONS : NO_SECTIONS);
	return vi.fn(async (input: RequestInfo | URL) => {
		const url = String(input);
		if (url.endsWith('/api/v1/system/version')) {
			return jsonResponse({ server: webVersion, commit: '', built_at: '' });
		}
		if (url.endsWith('/api/v1/settings/public')) {
			return jsonResponse({});
		}
		if (url.endsWith('/api/v1/auth/me')) {
			return jsonResponse({ username: 'ana', role, all_libraries: allLibraries, library_ids: [] });
		}
		if (url.endsWith('/api/v1/libraries')) {
			return jsonResponse({ libraries });
		}
		if (url.endsWith('/api/v1/sections')) {
			return jsonResponse(available);
		}
		throw new Error(`URL inesperada: ${url}`);
	});
}

describe('menú de Música', () => {
	it('muestra Música en el menú lateral solo con hasMusic', () => {
		const withMusic = render(Layout, {
			props: {
				data: layoutData({ hasMusic: true, activeCategory: 'music' }),
				children
			}
		}).body;
		expect(withMusic).toContain('href="/music"');
		expect(withMusic).toContain('aria-current="page"');
		expect(withMusic).toContain('Música');

		const withoutMusic = render(Layout, {
			props: { data: layoutData(), children }
		}).body;
		expect(withoutMusic).not.toContain('href="/music"');
	});

	it('muestra Música en el menú superior solo con hasMusic', () => {
		const withMusic = render(Layout, {
			props: {
				data: layoutData({
					hasMusic: true,
					activeCategory: 'music',
					ui: { ...DEFAULT_PUBLIC_UI, nav_layout: 'top' }
				}),
				children
			}
		}).body;
		expect(withMusic).toContain('class="marquee"');
		expect(withMusic).toContain('href="/music"');
		expect(withMusic).toContain('aria-current="page"');

		const withoutMusic = render(Layout, {
			props: {
				data: layoutData({ ui: { ...DEFAULT_PUBLIC_UI, nav_layout: 'top' } }),
				children
			}
		}).body;
		expect(withoutMusic).not.toContain('href="/music"');
	});
});

describe('menú de Fotos', () => {
	it('muestra Fotos en el menú lateral solo con hasPhotos', () => {
		const withPhotos = render(Layout, {
			props: {
				data: layoutData({ hasPhotos: true, activeCategory: 'photos' }),
				children
			}
		}).body;
		expect(withPhotos).toContain('href="/photos"');
		expect(withPhotos).toContain('aria-current="page"');
		expect(withPhotos).toContain('Fotos');

		const withoutPhotos = render(Layout, {
			props: { data: layoutData(), children }
		}).body;
		expect(withoutPhotos).not.toContain('href="/photos"');
	});

	it('muestra Fotos en el menú superior solo con hasPhotos', () => {
		const withPhotos = render(Layout, {
			props: {
				data: layoutData({
					hasPhotos: true,
					activeCategory: 'photos',
					ui: { ...DEFAULT_PUBLIC_UI, nav_layout: 'top' }
				}),
				children
			}
		}).body;
		expect(withPhotos).toContain('class="marquee"');
		expect(withPhotos).toContain('href="/photos"');
		expect(withPhotos).toContain('aria-current="page"');

		const withoutPhotos = render(Layout, {
			props: {
				data: layoutData({ ui: { ...DEFAULT_PUBLIC_UI, nav_layout: 'top' } }),
				children
			}
		}).body;
		expect(withoutPhotos).not.toContain('href="/photos"');
	});
});

describe('load del layout', () => {
	it('calcula hasMusic y activeCategory para música', async () => {
		const result = (await load(
			loadEvent(
				layoutFetch([
					{ id: 1, kind: 'music', name: 'Música', path: '/m', paths: [], item_count: 4 },
					{ id: 2, kind: 'clips', name: 'Vídeos', path: '/v', paths: [], item_count: 0 }
				])
			) as never
		)) as any;
		expect(result.hasMusic).toBe(true);
		expect(result.hasClips).toBe(true);
		expect(result.activeCategory).toBe('music');
	});

	it('calcula hasPhotos y activeCategory para fotos incluso para admin', async () => {
		const result = (await load(
			loadEvent(
				layoutFetch([
					{ id: 3, kind: 'photos', name: 'Fotos', path: '/f', paths: [], item_count: 2 }
				]),
				'/photos/3'
			) as never
		)) as any;
		expect(result.hasPhotos).toBe(true);
		expect(result.activeCategory).toBe('photos');

		const adminWithoutPhotos = (await load(
			loadEvent(layoutFetch([], 'admin'), '/photos') as never
		)) as any;
		expect(adminWithoutPhotos.hasPhotos).toBe(false);
	});

	it('tolera que falle la lista de bibliotecas', async () => {
		const fetchMock = layoutFetch();
		fetchMock.mockImplementation(async (input: RequestInfo | URL) => {
			const url = String(input);
			if (url.endsWith('/api/v1/libraries')) {
				throw new Error('sin conexión');
			}
			return layoutFetch([])(input);
		});
		const result = (await load(loadEvent(fetchMock as never) as never)) as any;
		expect(result.hasMusic).toBe(false);
		expect(result.hasClips).toBe(false);
	});
});

describe('menú de listas personales', () => {
	it('muestra Historial solo con sesión', () => {
		const withSession = render(Layout, {
			props: {
				data: layoutData({ activeCategory: 'history' }),
				children
			}
		}).body;
		expect(withSession).toContain('href="/history"');
		expect(withSession).toContain('Historial');
		expect(withSession).toContain('aria-current="page"');

		const withoutSession = render(Layout, {
			props: { data: layoutData({ hasSession: false }), children }
		}).body;
		expect(withoutSession).not.toContain('href="/history"');
	});

	it('muestra Favoritos y Próximas a ver solo con sesión', () => {
		const withSession = render(Layout, {
			props: { data: layoutData({ activeCategory: 'favorites' }), children }
		}).body;
		expect(withSession).toContain('href="/favorites"');
		expect(withSession).toContain('href="/watchlist"');
		expect(withSession).toContain('aria-current="page"');
		expect(withSession).toContain('Favoritos');

		const withoutSession = render(Layout, {
			props: { data: layoutData({ hasSession: false }), children }
		}).body;
		expect(withoutSession).not.toContain('href="/favorites"');
		expect(withoutSession).not.toContain('href="/watchlist"');
	});

	it('marca la entrada activa en los dos layouts', () => {
		for (const nav_layout of ['side', 'top'] as const) {
			const body = render(Layout, {
				props: {
					data: layoutData({
						activeCategory: 'watchlist',
						ui: { ...DEFAULT_PUBLIC_UI, nav_layout }
					}),
					children
				}
			}).body;
			expect(body).toContain('href="/watchlist"');
			expect(body).toContain('aria-current="page"');
		}
	});
});

describe('load de listas en el layout', () => {
	it('marca favorites y watchlist en activeCategory', async () => {
		for (const [pathname, expected] of [
			['/favorites', 'favorites'],
			['/watchlist', 'watchlist']
		] as const) {
			const result = (await load(loadEvent(layoutFetch(), pathname) as never)) as any;
			expect(result.activeCategory).toBe(expected);
		}
	});
});


describe('sesión caducada en el layout', () => {
	it('borra la cookie y oculta la sesión si /auth/me responde 401', async () => {
		const fetchMock = layoutFetch();
		const fallback = fetchMock.getMockImplementation()!;
		fetchMock.mockImplementation(async (input: RequestInfo | URL) => {
			if (String(input).endsWith('/api/v1/auth/me')) {
				return jsonResponse({ error: 'sesión caducada' }, 401);
			}
			return fallback(input);
		});
		const cookies = {
			delete: vi.fn(),
			get: vi.fn(),
			set: vi.fn(),
			getAll: vi.fn(),
			serialize: vi.fn()
		};
		const event = { ...loadEvent(fetchMock as never), cookies };

		const result = (await load(event as never)) as any;

		expect(result.hasSession).toBe(false);
		expect(result.isAdmin).toBe(false);
		expect(result.hasAnyLibraryAccess).toBe(false);
		expect(result.sections).toEqual(ALL_SECTIONS);
		expect(cookies.delete).toHaveBeenCalledWith('cinecat_session', {
			path: '/',
			secure: false
		});
		expect(event.locals.sessionToken).toBeNull();
	});
});

describe('menú filtrado por bibliotecas visibles', () => {
	function renderedFor(result: Record<string, unknown>, nav_layout: 'side' | 'top' = 'side') {
		return render(Layout, {
			props: {
				data: layoutData({
					...result,
					ui: { ...DEFAULT_PUBLIC_UI, nav_layout }
				}),
				children
			}
		}).body;
	}

	it('un usuario con solo vídeos ve Vídeos y no las secciones de películas', async () => {
		const result = (await load(
			loadEvent(layoutFetch([{ id: 2, kind: 'clips', name: 'Vídeos', item_count: 1 }])) as never
		)) as any;
		expect(result.hasVideo).toBe(false);
		expect(result.hasClips).toBe(true);
		expect(result.hasMusic).toBe(false);
		for (const layout of ['side', 'top'] as const) {
			const body = renderedFor(result, layout);
			expect(body).toContain('href="/videos"');
			expect(body).not.toContain('href="/movies"');
			expect(body).not.toContain('href="/series"');
			expect(body).not.toContain('href="/collections"');
		}
	});

	it('un usuario con contenido de vídeo ve Películas, Series y Colecciones', async () => {
		const result = (await load(
			loadEvent(
				layoutFetch(
					[{ id: 1, kind: 'video', name: 'Pelis', item_count: 3 }],
					'user',
					false,
					ALL_SECTIONS
				)
			) as never
		)) as any;
		expect(result.hasVideo).toBe(true);
		expect(result.hasClips).toBe(false);
		expect(result.hasMusic).toBe(false);
		const body = renderedFor(result);
		expect(body).toContain('href="/movies"');
		expect(body).toContain('href="/series"');
		expect(body).toContain('href="/collections"');
		expect(body).not.toContain('href="/videos"');
		expect(body).not.toContain('href="/music"');
	});

	it('oculta las secciones de vídeo vacías aunque el usuario tenga la biblioteca', async () => {
		const result = (await load(
			loadEvent(
				layoutFetch(
					[{ id: 1, kind: 'video', name: 'Pelis', item_count: 0 }],
					'user',
					false,
					NO_SECTIONS
				)
			) as never
		)) as any;
		expect(result.sections).toEqual(NO_SECTIONS);
		for (const layout of ['side', 'top'] as const) {
			const body = renderedFor(result, layout);
			expect(body).not.toContain('href="/movies"');
			expect(body).not.toContain('href="/series"');
			expect(body).not.toContain('href="/collections"');
		}
	});

	it('mantiene Series si solo tiene series y oculta las demás secciones vacías', async () => {
		const sections = { movies: false, series: true, collections: false };
		const result = (await load(
			loadEvent(layoutFetch([{ id: 1, kind: 'video', name: 'Series', item_count: 1 }], 'user', false, sections)) as never
		)) as any;
		for (const layout of ['side', 'top'] as const) {
			const body = renderedFor(result, layout);
			expect(body).not.toContain('href="/movies"');
			expect(body).toContain('href="/series"');
			expect(body).not.toContain('href="/collections"');
		}
	});

	it('muestra todas las secciones si falla la consulta de secciones', async () => {
		const fetchMock = layoutFetch([], 'user', false, NO_SECTIONS);
		const implementation = fetchMock.getMockImplementation()!;
		fetchMock.mockImplementation(async (input: RequestInfo | URL) => {
			if (String(input).endsWith('/api/v1/sections')) {
				throw new Error('sin conexión');
			}
			return implementation(input);
		});
		const result = (await load(loadEvent(fetchMock as never) as never)) as any;
		expect(result.sections).toEqual(ALL_SECTIONS);
		const body = renderedFor(result);
		for (const href of ['/movies', '/series', '/collections']) {
			expect(body).toContain(`href="${href}"`);
		}
	});

	it('el administrador ve todas las secciones aunque no haya bibliotecas', async () => {
		const result = (await load(loadEvent(layoutFetch([], 'admin')) as never)) as any;
		expect(result.isAdmin).toBe(true);
		expect(result.hasVideo).toBe(true);
		expect(result.hasClips).toBe(true);
		expect(result.hasMusic).toBe(true);
		expect(result.sections).toEqual(ALL_SECTIONS);
		const body = renderedFor(result);
		for (const href of ['/movies', '/series', '/collections', '/videos', '/music']) {
			expect(body).toContain(`href="${href}"`);
		}
	});
});

describe('cerrar sesión desde el menú', () => {
	it('muestra el formulario de cierre en los menús superior y lateral con sesión', () => {
		for (const nav_layout of ['side', 'top'] as const) {
			const body = render(Layout, {
				props: {
					data: layoutData({ ui: { ...DEFAULT_PUBLIC_UI, nav_layout } }),
					children
				}
			}).body;
			expect(body).toContain('Cerrar sesión');
			expect(body).toContain('action="/login?/logout"');
			expect(body).toContain('method="POST"');
		}
	});

	it('no lo muestra sin sesión', () => {
		const body = render(Layout, {
			props: { data: layoutData({ hasSession: false }), children }
		}).body;
		expect(body).not.toContain('Cerrar sesión');
		expect(body).not.toContain('/login?/logout');
	});
});
