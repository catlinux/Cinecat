<script lang="ts">
	import { enhance } from '$app/forms';
	import type { Candidate, ImageKind, ImageOptions, Series } from '$lib/api';
	import CastRow from '$lib/components/CastRow.svelte';
	import EpisodeUploadDialog from '$lib/components/EpisodeUploadDialog.svelte';
	import EpisodeRow from '$lib/components/EpisodeRow.svelte';
	import ListToggle from '$lib/components/ListToggle.svelte';
	import ImagePanel from '$lib/components/ImagePanel.svelte';
	import MatchDialog from '$lib/components/MatchDialog.svelte';
	import RowScroller from '$lib/components/RowScroller.svelte';
	import SeasonTabs from '$lib/components/SeasonTabs.svelte';
	import SeriesCard from '$lib/components/SeriesCard.svelte';
	import { formatGenres, formatRating, overviewInSpanish } from '$lib/media';
	import { posterColors } from '$lib/poster-color';
	import {
		formatSeriesCounts,
		seasonWatched,
		seriesPlayChoice,
		seriesWatched
	} from '$lib/series';
	import type { PageData } from './$types';

	interface MatchSearch {
		q: string;
		year: number | null;
	}

	interface ActionForm {
		success?: boolean;
		panel?: boolean;
		imagePanel?: boolean;
		imageKind?: ImageKind;
		imageOptions?: ImageOptions;
		autoplay?: boolean;
		message?: string;
		candidates?: Candidate[];
		search?: MatchSearch;
	}

	let { data, form }: { data: PageData; form?: ActionForm | null } = $props();

	const series = $derived(data.series);
	const colors = $derived(posterColors(series.title));
	const firstAvailable = $derived(data.firstEpisode ?? data.season?.items[0] ?? null);
	const playChoice = $derived(seriesPlayChoice(series, series.next_episode, firstAvailable));
	const allWatched = $derived(seriesWatched(series));
	const actionForm = $derived((form ?? null) as ActionForm | null);
	const autoplayNext = $derived(actionForm?.autoplay ?? series.autoplay_next ?? true);
	const candidates = $derived(actionForm?.candidates ?? []);
	const search = $derived(actionForm?.search ?? null);
	const panelOpen = $derived(Boolean(data.corregir || actionForm?.panel));
	const imageOptions = $derived(actionForm?.imageOptions ?? null);
	const imageListKind = $derived(actionForm?.imageKind ?? null);
	const imagePanelOpen = $derived(Boolean(data.imagenes || actionForm?.imagePanel));
	const originalTitle = $derived(
		series.original_title &&
			series.original_title.trim() !== '' &&
			series.original_title !== series.title
			? series.original_title
			: ''
	);
	const meta = $derived(
		[
			series.year !== null ? String(series.year) : '',
			formatGenres(series.genres),
			formatRating(series.rating),
			formatSeriesCounts(series.season_count, series.episode_count)
		]
			.filter(Boolean)
			.join(' · ')
	);
	const languageWarning = $derived(
		Boolean(series.overview) && !overviewInSpanish(series.overview_language)
	);
	const unidentified = $derived(series.match_status === null || series.match_status === 'none');
	const similarSeries = $derived(
		data.similarSeries as Promise<Series[]> | Series[] | null | undefined
	);
	const currentSeason = $derived(
		series.seasons.find((season) => season.season === data.selectedSeason) ?? null
	);
	const currentSeasonWatched = $derived(currentSeason ? seasonWatched(currentSeason) : false);
	const currentSeasonPoster = $derived(
		data.season?.poster_url || series.poster_url || null
	);
	const nextSeason = $derived(
		Math.min(99, Math.max(0, ...series.seasons.map((item) => item.season)) + 1)
	);
	const nextEpisode = $derived(
		data.season
			? Math.min(
					999,
					Math.max(0, ...data.season.items.map((item) => item.episode ?? 0)) + 1
				)
			: 1
	);
</script>

<svelte:head>
	<title>{series.title} · {data.ui?.server_name ?? 'Cinecat'}</title>
</svelte:head>

<a class="back" href="/series">← Series</a>

<section class="detail detail-movie series-detail">
	{#if series.backdrop_url}
		<div class="detail-backdrop" aria-hidden="true">
			<img src={series.backdrop_url} alt="" loading="lazy" />
		</div>
	{/if}

	<div
		class="detail-poster"
		class:detail-poster--image={Boolean(series.poster_url)}
		style={`--poster-a: ${colors.from}; --poster-b: ${colors.to};`}
		aria-hidden="true"
	>
		<span class="poster-kind">Serie</span>
		{#if series.poster_url}
			<img
				class="detail-poster-img"
				src={series.poster_url}
				alt={`Cartel de ${series.title}`}
				loading="lazy"
			/>
		{:else}
			<span class="detail-poster-title">{series.title}</span>
		{/if}
	</div>

	<div class="detail-info">
		<p class="kicker">Serie</p>
		<h1>{series.title}</h1>

		{#if originalTitle}
			<p class="detail-original-title"><em>{originalTitle}</em></p>
		{/if}

		{#if meta}
			<p class="detail-meta">{meta}</p>
		{/if}

		{#if unidentified}
			<p class="detail-status">Sin identificar</p>
		{/if}

		{#if series.tagline}
			<blockquote class="detail-tagline">
				<p>«{series.tagline}»</p>
			</blockquote>
		{/if}

		{#if series.overview}
			<p class="detail-overview">{series.overview}</p>
		{/if}

		{#if languageWarning}
			<p class="detail-note">Sinopsis no disponible en castellano.</p>
		{/if}

		{#if series.tmdb_id}
			<div class="detail-links-row">
				<a
					class="detail-chip"
					href={`https://www.themoviedb.org/tv/${series.tmdb_id}`}
					target="_blank"
					rel="noreferrer"
				>
					Ver en TMDB
					<span class="detail-chip-arrow" aria-hidden="true">↗</span>
				</a>
			</div>
		{/if}

		<div class="detail-actions">
			{#if playChoice}
				<a class="button" href={`/items/${playChoice.item.id}/play`}>{playChoice.label}</a>
			{/if}
			{#if series.trailer_url}
				<a
					class="button button-secondary"
					href={series.trailer_url}
					target="_blank"
					rel="noopener noreferrer"
				>
					{series.trailer_language === 'en' ? 'Ver tráiler (en inglés)' : 'Ver tráiler'}
				</a>
			{/if}
			{#if series.episode_count > 0}
				<form method="POST" action="?/watchedSeries" use:enhance>
					<input type="hidden" name="watched" value={allWatched ? '0' : '1'} />
					<button class="button button-secondary" type="submit" aria-pressed={allWatched}>
						{allWatched ? 'Marcar serie como no vista' : 'Marcar serie como vista'}
					</button>
				</form>
			{/if}
			{#if series.favorite !== undefined || series.watchlist !== undefined}
				<ListToggle kind="series" id={series.id} list="favorite" active={series.favorite ?? false} label="Favorito" />
				<ListToggle
					kind="series"
					id={series.id}
					list="watchlist"
					active={series.watchlist ?? false}
					label="Próximas a ver"
				/>
			{/if}
		</div>

		<form method="POST" action="?/autoplay" use:enhance class="autoplay-form">
			<input type="hidden" name="enabled" value={autoplayNext ? '0' : '1'} />
			<button
				type="submit"
				class="autoplay-switch"
				class:on={autoplayNext}
				role="switch"
				aria-checked={autoplayNext}
				aria-label="Reproducir el siguiente episodio automáticamente"
			>
				<span class="autoplay-switch-track" aria-hidden="true"><span></span></span>
				<span class="autoplay-switch-copy">
					<span class="autoplay-switch-label">Reproducir el siguiente episodio automáticamente</span>
					<span class="autoplay-switch-state">{autoplayNext ? 'Activado' : 'Desactivado'}</span>
				</span>
			</button>
		</form>

		{#if actionForm?.message}
			<p
				class={actionForm.success ? 'success' : 'error'}
				role={actionForm.success ? 'status' : 'alert'}
			>
				{actionForm.message}
			</p>
		{/if}

	</div>
</section>

<div class="detail-body">
	<CastRow credits={series.credits} cast={series.cast} directors={series.directors} />
</div>

{#if series.seasons.length > 0}
	<SeasonTabs
		seasons={series.seasons}
		activeSeason={data.selectedSeason}
		seriesPoster={series.poster_url}
		seriesTitle={series.title}
	/>

	{#if data.season}
		<section class="season-panel">
			<div class="season-head">
				<div class="season-summary">
					{#if currentSeasonPoster}
						<div class="season-poster">
							<img src={currentSeasonPoster} alt="" loading="lazy" />
						</div>
					{/if}
					<div>
						<p class="kicker">Temporada {data.season.season}</p>
						<h2>{data.season.name}</h2>
						{#if data.season.overview}
							<p class="season-overview">{data.season.overview}</p>
						{/if}
					</div>
				</div>
				<div class="season-actions">
					{#if data.isAdmin}
						<EpisodeUploadDialog
							id={`subir-capitulo-${data.season.season}`}
							mode="capitulo"
							seriesId={series.id}
							seriesTitle={series.title}
							season={data.season.season}
							defaultEpisode={nextEpisode}
						/>
						<EpisodeUploadDialog
							id="nueva-temporada"
							mode="temporada-nueva"
							seriesId={series.id}
							seriesTitle={series.title}
							defaultSeason={nextSeason}
							defaultEpisode={1}
							triggerLabel="Nueva temporada"
						/>
					{/if}
					<form method="POST" action="?/watchedSeason" use:enhance>
						<input type="hidden" name="season" value={data.season.season} />
						<input
							type="hidden"
							name="watched"
							value={currentSeasonWatched ? '0' : '1'}
						/>
						<button
							class="button button-secondary"
							type="submit"
							aria-pressed={currentSeasonWatched}
						>
							{currentSeasonWatched
								? 'Marcar temporada como no vista'
								: 'Marcar temporada como vista'}
						</button>
					</form>
				</div>
			</div>

			<ul class="episode-list">
				{#each data.season.items as item (item.id)}
					<li><EpisodeRow {item} /></li>
				{/each}
			</ul>
		</section>
	{/if}
{:else}
	<div class="empty-state">
		<p class="kicker">Estante vacío</p>
		<h2>Esta serie todavía no tiene episodios</h2>
		<p>Cuando el escáner encuentre archivos, aparecerán aquí.</p>
	</div>
{/if}

{#if data.isAdmin && !(series.seasons.length > 0 && data.season)}
	<div class="series-season-actions">
		<EpisodeUploadDialog
			id="nueva-temporada"
			mode="temporada-nueva"
			seriesId={series.id}
			seriesTitle={series.title}
			defaultSeason={nextSeason}
			defaultEpisode={1}
			triggerLabel="Nueva temporada"
		/>
	</div>
{/if}

{#if similarSeries}
	{#if Array.isArray(similarSeries)}
		{@const similar = similarSeries as Series[]}
		{#if similar.length > 0}
			<RowScroller title="Más como este">
				{#snippet children()}
					{#each similar as similarSerie (similarSerie.id)}
						<li><SeriesCard series={similarSerie} /></li>
					{/each}
				{/snippet}
			</RowScroller>
		{/if}
	{:else}
		{#await similarSeries then similar}
			{#if similar.length > 0}
				<RowScroller title="Más como este">
					{#snippet children()}
						{#each similar as similarSerie (similarSerie.id)}
							<li><SeriesCard series={similarSerie} /></li>
						{/each}
					{/snippet}
				</RowScroller>
			{/if}
		{/await}
	{/if}
{/if}

{#if data.isAdmin}
	<section class="admin-series-panels">
		<ImagePanel
			item={series}
			kind="series"
			open={imagePanelOpen}
			{imageOptions}
			{imageListKind}
		/>
		<MatchDialog
			item={series}
			kind="series"
			defaultQuery={series.folder ?? ''}
			{candidates}
			{search}
			open={panelOpen}
		/>
	</section>
{/if}
