<script lang="ts">
	import CategoryArt from '$lib/components/CategoryArt.svelte';
	import PosterCard from '$lib/components/PosterCard.svelte';
	import PosterRow from '$lib/components/PosterRow.svelte';
	import RowScroller from '$lib/components/RowScroller.svelte';
	import SeriesCard from '$lib/components/SeriesCard.svelte';
	import SeriesRow from '$lib/components/SeriesRow.svelte';
	import VideoCard from '$lib/components/VideoCard.svelte';
	import type { MediaItem } from '$lib/api';
	import { episodeCardSubtitle, formatRating, formatRuntime } from '$lib/media';
	import { progressPercent } from '$lib/progress';
	import { DEFAULT_PORTAL_ROWS, DEFAULT_PUBLIC_UI } from '$lib/settings';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const continueEpisodes = $derived(data.continueWatching.filter((item) => item.kind === 'episode'));
	const continueMovies = $derived(data.continueWatching.filter((item) => item.kind !== 'episode'));
	const ui = $derived({ ...DEFAULT_PUBLIC_UI, ...(data.ui ?? {}) });
	const portalRows = $derived(
		ui.portal_rows?.length ? ui.portal_rows : DEFAULT_PORTAL_ROWS
	);
	const recentlyWatched = $derived(data.recentlyWatched ?? []);

	type Spotlight = { item: MediaItem; kicker: string };

	// Destacado de portada: lo que se está viendo manda, luego el siguiente
	// episodio y, si no hay nada, lo último añadido.
	const spotlight = $derived.by((): Spotlight | null => {
		const resumable =
			continueMovies.find((item) => item.progress) ??
			continueEpisodes.find((item) => item.progress);
		if (resumable) {
			// Espacio duro: el kicker de dos palabras no se parte en pantallas estrechas.
			return { item: resumable, kicker: 'Continuar viendo' };
		}
		if (data.nextUp.length > 0) {
			return { item: data.nextUp[0], kicker: 'Siguiente episodio' };
		}
		if (data.recent.length > 0) {
			return { item: data.recent[0], kicker: 'En cartel' };
		}
		return null;
	});

	function firstImage(item: MediaItem): string | null {
		const candidates = [
			item.backdrop_url,
			item.series_backdrop_url,
			item.poster_url,
			item.still_url,
			item.series_poster_url
		];
		for (const url of candidates) {
			if (url && url.trim()) {
				return url;
			}
		}
		return null;
	}

	const spotlightImage = $derived(spotlight ? firstImage(spotlight.item) : null);
	const spotlightTitle = $derived(spotlight?.item.title ?? '');
	const spotlightOverview = $derived(spotlight?.item.overview?.trim() ?? '');
	const spotlightCta = $derived(spotlight?.item.progress ? 'Continuar' : 'Reproducir');
	const spotlightMeta = $derived(
		spotlight
			? [
					spotlight.item.kind === 'episode' ? episodeCardSubtitle(spotlight.item) : '',
					spotlight.item.year && spotlight.item.year > 0 ? String(spotlight.item.year) : '',
					formatRuntime(spotlight.item.runtime_minutes),
					formatRating(spotlight.item.rating)
				].filter(Boolean)
			: []
	);
	const spotlightProgress = $derived(
		spotlight?.item.progress
			? progressPercent(
					spotlight.item.progress.position_seconds,
					spotlight.item.progress.duration_seconds
				)
			: 0
	);

	type PortalCategory = {
		id: string;
		title: string;
		description: string;
		kicker: string;
		href: string | null;
		art: 'movies' | 'collections' | 'series' | 'videos' | 'music';
		count: number | null;
	};

	// Para activar una categoría, dale href; para añadir Imágenes o Vídeos
	// musicales, añade otra entrada a este mismo array.
	const categories = $derived<PortalCategory[]>([
		...(data.hasVideo !== false
			? [
					{
						id: 'movies',
						title: 'Películas',
						description: 'La cartelera completa, con fichas, filtros y búsqueda por reparto o dirección.',
						kicker: 'En cartel',
						href: '/movies',
						art: 'movies' as const,
						count: data.errorMessage ? null : data.moviesTotal
					},
					...(ui.show_collections
						? [
								{
									id: 'collections',
									title: 'Colecciones',
									description: 'Sagas y ciclos reunidos en un mismo estante.',
									kicker: 'Sagas',
									href: '/collections',
									art: 'collections' as const,
									count: data.collectionsTotal
								}
							]
						: []),
					...(ui.show_series
						? [
								{
									id: 'series',
									title: 'Series',
									description: 'Temporadas, episodios y ese capítulo que siempre vuelve.',
									kicker: 'Series',
									href: '/series',
									art: 'series' as const,
									count: data.seriesTotal
								}
							]
						: [])
				]
			: []),
		...(data.hasClips
			? [
					{
						id: 'videos',
						title: 'Vídeos',
						description: 'Videoclips y conciertos, ordenados por carpetas.',
						kicker: 'Videoclips',
						href: '/videos',
						art: 'videos' as const,
						count: null
					}
				]
			: []),
		...(data.hasMusic
			? [
					{
						id: 'music',
						title: 'Música',
						description: 'Álbumes, artistas y la banda sonora de la casa.',
						kicker: 'Discoteca',
						href: '/music',
						art: 'music' as const,
						count: null
					}
				]
			: [])
	]);

	const movieCount = $derived(
		data.errorMessage
			? 'Abrir cartelera'
			: `${data.moviesTotal} ${data.moviesTotal === 1 ? 'película' : 'películas'}`
	);
	const collectionCount = $derived(
		data.collectionsTotal === null
			? 'Entrar'
			: `${data.collectionsTotal} ${data.collectionsTotal === 1 ? 'colección' : 'colecciones'}`
	);
	const seriesCount = $derived(
		data.seriesTotal == null
			? 'Entrar'
			: `${data.seriesTotal} ${data.seriesTotal === 1 ? 'serie' : 'series'}`
	);

	const watchlistEntries = $derived(
		(data.watchlist ?? []).filter((entry) =>
			entry.kind === 'series' ? ui.show_series && Boolean(entry.series) : Boolean(entry.item)
		)
	);
	const watchlistMovieEntries = $derived(
		watchlistEntries.filter((entry) => entry.kind === 'item')
	);
	const watchlistSeriesEntries = $derived(
		watchlistEntries.filter((entry) => entry.kind === 'series')
	);
	const favoriteEntries = $derived(
		(data.favorites ?? []).filter((entry) =>
			entry.kind === 'series' ? ui.show_series && Boolean(entry.series) : Boolean(entry.item)
		)
	);

	function categoryMeta(category: PortalCategory): string {
		if (category.id === 'movies') {
			return movieCount;
		}
		if (category.id === 'collections') {
			return collectionCount;
		}
		if (category.id === 'series') {
			return seriesCount;
		}
		return 'Entrar';
	}
</script>

<svelte:head>
	<title>{ui.portal_title} · {ui.server_name}</title>
</svelte:head>

<section class="portal">
	<div class="portal-hero">
		<p class="kicker">Bienvenido a la sala</p>
		<h1>{ui.portal_title}</h1>
		{#if ui.portal_intro}
			<p class="portal-lede">{ui.portal_intro}</p>
		{/if}
	</div>

	{#if data.errorMessage}
		<p class="error" role="alert">{data.errorMessage}</p>
	{/if}

	{#if data.hasAnyLibraryAccess === false}
		<div class="admin-card portal-empty" role="status">
			<h2>Todavía no tienes ninguna biblioteca asignada</h2>
			<p class="admin-note">Pídele acceso al administrador.</p>
		</div>
	{:else}
	{#if spotlight}
		<section class="portal-spotlight" aria-labelledby="spotlight-title">
			{#if spotlightImage}
				<img class="spotlight-image" src={spotlightImage} alt="" />
			{/if}
			<div class="spotlight-shade" aria-hidden="true"></div>
			<div class="spotlight-content">
				<p class="kicker spotlight-kicker">{spotlight.kicker}</p>
				<h2 id="spotlight-title">{spotlightTitle}</h2>
				{#if spotlightMeta.length > 0}
					<p class="spotlight-meta">
						{#each spotlightMeta as part, index (index)}
							{#if index > 0}<span aria-hidden="true">·</span>{/if}
							<span>{part}</span>
						{/each}
					</p>
				{/if}
				{#if spotlightOverview}
					<p class="spotlight-overview">{spotlightOverview}</p>
				{/if}
				<div class="spotlight-actions">
					<a class="spotlight-cta" href={`/items/${spotlight.item.id}/play`}>
						<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
							<path d="M8 5v14l11-7z" />
						</svg>
						{spotlightCta}
					</a>
					<a class="spotlight-secondary" href={`/items/${spotlight.item.id}`}>Ver ficha</a>
				</div>
				{#if spotlightProgress > 0}
					<div
						class="spotlight-progress"
						role="progressbar"
						aria-label={`Progreso de ${spotlightTitle}`}
						aria-valuemin="0"
						aria-valuemax="100"
						aria-valuenow={spotlightProgress}
					>
						<span style={`width: ${spotlightProgress}%`}></span>
					</div>
				{/if}
			</div>
		</section>
	{/if}

	<div class="portal-categories">
		{#each categories as category (category.id)}
			{#if category.href}
				<a class="portal-category" href={category.href}>
					<div class="portal-category-art" aria-hidden="true">
						<CategoryArt art={category.art} />
					</div>
					<div class="portal-category-copy">
						<p class="kicker">{category.kicker}</p>
						<h2>{category.title}</h2>
						<p>{category.description}</p>
						<span class="portal-category-meta">
							{categoryMeta(category)}
							<span aria-hidden="true">→</span>
						</span>
					</div>
				</a>
			{:else}
				<div class="portal-category portal-category--soon" aria-disabled="true">
					<div class="portal-category-art" aria-hidden="true">
						<CategoryArt art={category.art} />
					</div>
					<div class="portal-category-copy">
						<p class="kicker">{category.kicker}</p>
						<h2>{category.title}</h2>
						<p>{category.description}</p>
						<span class="soon-badge">Próximamente</span>
					</div>
				</div>
			{/if}
		{/each}
	</div>

	{#if !data.errorMessage}
		<div class="portal-rows">
			{#each portalRows as row (row.id)}
				{#if row.visible}
					{#if row.id === 'recent_movies' && data.recent.length > 0}
						<PosterRow
							title={row.title}
							kicker={row.kicker}
							items={data.recent}
							href="/movies?sort=added"
						/>
					{:else if row.id === 'continue_movies' && continueMovies.length > 0}
						<PosterRow title={row.title} kicker={row.kicker} items={continueMovies} />
					{:else if row.id === 'watchlist_movies' && watchlistMovieEntries.length > 0}
						<RowScroller title={row.title} kicker={row.kicker} href="/watchlist">
							{#snippet children()}
								{#each watchlistMovieEntries as entry, index (`watch-movie-${entry.item?.id ?? index}`)}
									<li class:row-wide={entry.item?.library_kind === 'clips'}>
										{#if entry.item}
											{#if entry.item.library_kind === 'clips'}
												<VideoCard item={entry.item} />
											{:else}
												<PosterCard item={entry.item} posterUrl={entry.item.poster_url} />
											{/if}
										{/if}
									</li>
								{/each}
							{/snippet}
						</RowScroller>
					{:else if row.id === 'watched_movies' && recentlyWatched.length > 0}
						<PosterRow title={row.title} kicker={row.kicker} items={recentlyWatched} />
					{:else if row.id === 'recent_series' && ui.show_series && data.recentSeries.length > 0}
						<SeriesRow
							title={row.title}
							kicker={row.kicker}
							items={data.recentSeries}
							href="/series?sort=added"
						/>
					{:else if row.id === 'continue_series' && continueEpisodes.length > 0}
						<PosterRow title={row.title} kicker={row.kicker} items={continueEpisodes} />
					{:else if row.id === 'next_up' && data.nextUp.length > 0}
						<PosterRow title={row.title} kicker={row.kicker} items={data.nextUp} />
					{:else if row.id === 'watchlist_series' && watchlistSeriesEntries.length > 0}
						<RowScroller title={row.title} kicker={row.kicker} href="/watchlist">
							{#snippet children()}
								{#each watchlistSeriesEntries as entry, index (`watch-series-${entry.series?.id ?? index}`)}
									<li>
										{#if entry.series}
											<SeriesCard series={entry.series} />
										{/if}
									</li>
								{/each}
							{/snippet}
						</RowScroller>
					{:else if row.id === 'favorites' && favoriteEntries.length > 0}
						<RowScroller title={row.title} kicker={row.kicker} href="/favorites">
							{#snippet children()}
								{#each favoriteEntries as entry, index (`favorite-${entry.kind}-${entry.item?.id ?? entry.series?.id ?? index}`)}
									<li class:row-wide={entry.kind === 'item' && entry.item?.library_kind === 'clips'}>
										{#if entry.kind === 'item' && entry.item}
											{#if entry.item.library_kind === 'clips'}
												<VideoCard item={entry.item} />
											{:else}
												<PosterCard item={entry.item} posterUrl={entry.item.poster_url} />
											{/if}
										{:else if entry.kind === 'series' && entry.series}
											<SeriesCard series={entry.series} />
										{/if}
									</li>
								{/each}
							{/snippet}
						</RowScroller>
					{/if}
				{/if}
			{/each}
		</div>
	{/if}
	{/if}

</section>

<style>
	.portal-spotlight {
		position: relative;
		display: flex;
		align-items: flex-end;
		min-height: 21rem;
		margin: 0 0 1.6rem;
		padding: clamp(1.4rem, 3vw, 2.4rem);
		overflow: hidden;
		border-radius: var(--radio-lg);
		background:
			linear-gradient(135deg, rgba(58, 16, 19, 0.96), rgba(28, 13, 15, 0.94)),
			repeating-linear-gradient(90deg, rgba(253, 247, 234, 0.04) 0 1px, transparent 1px 14px);
		box-shadow: 0 1.6rem 3rem -1.8rem var(--sombra);
		color: var(--texto-sobre-oscuro);
		isolation: isolate;
	}

	.spotlight-image {
		position: absolute;
		inset: 0;
		z-index: -2;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	.spotlight-shade {
		position: absolute;
		inset: 0;
		z-index: -1;
		background:
			linear-gradient(
				90deg,
				rgba(12, 6, 7, 0.94) 0%,
				rgba(12, 6, 7, 0.72) 42%,
				rgba(12, 6, 7, 0.26) 78%,
				rgba(12, 6, 7, 0.5) 100%
			),
			linear-gradient(0deg, rgba(12, 6, 7, 0.9) 0%, rgba(12, 6, 7, 0.1) 60%);
	}

	.spotlight-content {
		position: relative;
		z-index: 1;
		display: grid;
		gap: 0.55rem;
		max-width: min(34rem, 100%);
	}

	.spotlight-kicker {
		color: var(--dorado);
	}

	.spotlight-content h2 {
		margin: 0;
		overflow-wrap: anywhere;
		font-family: 'Fraunces', Georgia, serif;
		font-size: clamp(1.8rem, 4vw, 3rem);
		font-weight: 700;
		line-height: 1;
		color: var(--texto-sobre-oscuro);
		text-wrap: balance;
	}

	.spotlight-meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.3rem 0.55rem;
		margin: 0;
		color: rgba(253, 247, 234, 0.84);
		font-size: 0.82rem;
		font-weight: 600;
	}

	.spotlight-overview {
		display: -webkit-box;
		line-clamp: 3;
		-webkit-line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
		margin: 0;
		max-width: 32rem;
		color: rgba(253, 247, 234, 0.88);
		font-size: 0.92rem;
		line-height: 1.5;
	}

	.spotlight-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.6rem;
		margin-top: 0.35rem;
	}

	.spotlight-cta,
	.spotlight-secondary {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.62rem 1.15rem;
		border-radius: var(--radio-pill);
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.12em;
		text-decoration: none;
		text-transform: uppercase;
		transition:
			transform 0.18s ease,
			background 0.18s ease,
			border-color 0.18s ease;
	}

	.spotlight-cta {
		border: 1px solid transparent;
		background: var(--boton-fondo);
		color: var(--boton-texto);
	}

	.spotlight-cta:hover {
		background: var(--boton-hover);
		transform: translateY(-1px);
	}

	.spotlight-cta svg {
		width: 0.85rem;
		height: 0.85rem;
		fill: currentColor;
	}

	.spotlight-secondary {
		border: 1px solid rgba(253, 247, 234, 0.4);
		background: rgba(253, 247, 234, 0.12);
		color: var(--texto-sobre-oscuro);
		backdrop-filter: blur(4px);
		-webkit-backdrop-filter: blur(4px);
	}

	.spotlight-secondary:hover {
		border-color: var(--dorado);
		background: rgba(253, 247, 234, 0.2);
		transform: translateY(-1px);
	}

	.spotlight-progress {
		position: relative;
		width: min(18rem, 100%);
		height: 3px;
		margin-top: 0.5rem;
		overflow: hidden;
		border-radius: var(--radio-pill);
		background: rgba(253, 247, 234, 0.24);
	}

	.spotlight-progress span {
		display: block;
		height: 100%;
		background: var(--dorado);
	}

	@media (max-width: 640px) {
		.portal-spotlight {
			min-height: 17rem;
			padding: 1.2rem;
		}

		.spotlight-overview {
			line-clamp: 2;
			-webkit-line-clamp: 2;
			font-size: 0.85rem;
		}
	}

	.portal-empty {
		margin-top: 1.5rem;
	}
	.portal-empty h2 {
		margin-bottom: 0.5rem;
	}
</style>
