<script lang="ts">
	import { enhance } from '$app/forms';
	import type {
		Candidate,
		FileInfoResult,
		ImageKind,
		ImageOptions,
		ItemSegment,
		ItemSegmentsResponse,
		MediaItem,
		PlaybackSubtitle,
		PlayResponse,
		SegmentKind
	} from '$lib/api';
	import CastRow from '$lib/components/CastRow.svelte';
	import CollectionManageDialog from '$lib/components/CollectionManageDialog.svelte';
	import ConfirmActionDialog from '$lib/components/ConfirmActionDialog.svelte';
	import EpisodeNav from '$lib/components/EpisodeNav.svelte';
	import ItemFacts from '$lib/components/ItemFacts.svelte';
	import PosterCard from '$lib/components/PosterCard.svelte';
	import RowScroller from '$lib/components/RowScroller.svelte';
	import FilePanel from '$lib/components/FilePanel.svelte';
	import ImagePanel from '$lib/components/ImagePanel.svelte';
	import ListToggle from '$lib/components/ListToggle.svelte';
	import MatchDialog from '$lib/components/MatchDialog.svelte';
	import PlaybackOptions from '$lib/components/PlaybackOptions.svelte';
	import {
		episodeImageURL,
		formatAudioChannels,
		formatAudioCodec,
		formatBytes,
		formatDurationSeconds,
		formatMovieMeta,
		kindLabel,
		matchStatusLabel,
		overviewInSpanish
	} from '$lib/media';
	import { posterColors } from '$lib/poster-color';
	import { formatProgressTime, progressPercent } from '$lib/progress';
	import { formatSegmentTime, segmentDrafts } from '$lib/segments';
	import type { SegmentDraftMap } from '$lib/segments';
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
		message?: string;
		candidates?: Candidate[];
		search?: MatchSearch;
		collectionPanel?: boolean;
		collectionName?: string;
		collectionOverview?: string;
		subtitlePanel?: boolean;
		segmentsPanel?: boolean;
		segmentValues?: SegmentDraftMap;
	}

	let { data, form }: { data: PageData; form?: ActionForm | null } = $props();

	const item = $derived(data.item);
	const progress = $derived(item.progress);
	const hasProgress = $derived(progress !== null && progress.position_seconds > 0);
	const progressLabel = $derived(
		progress ? formatProgressTime(progress.position_seconds) : ''
	);
	const progressValue = $derived(
		progress ? progressPercent(progress.position_seconds, progress.duration_seconds) : 0
	);
	const isClip = $derived(item.library_kind === 'clips');
	const isMovie = $derived(item.kind === 'movie' && !isClip);
	const isEpisode = $derived(item.kind === 'episode');
	const colors = $derived(posterColors(item.title));
	const meta = $derived(formatMovieMeta(item));
	const originalTitle = $derived(
		isMovie &&
			item.original_title &&
			item.original_title.trim() !== '' &&
			item.original_title !== item.title
			? item.original_title
			: ''
	);
	const showStatus = $derived(
		isMovie && (item.match_status === null || item.match_status === 'none')
	);
	const showLanguageWarning = $derived(
		isMovie && Boolean(item.overview) && !overviewInSpanish(item.overview_language)
	);
	const actionForm = $derived((form ?? null) as ActionForm | null);
	const candidates = $derived(actionForm?.candidates ?? []);
	const search = $derived(actionForm?.search ?? null);
	const panelOpen = $derived(Boolean(data.corregir || actionForm?.panel));
	const imageOptions = $derived(actionForm?.imageOptions ?? null);
	const imageListKind = $derived(actionForm?.imageKind ?? null);
	const imagePanelOpen = $derived(Boolean(data.imagenes || actionForm?.imagePanel));
	const collectionPanelOpen = $derived(
		Boolean(data.collectionOpen || actionForm?.collectionPanel)
	);
	const fileInfo = $derived(
		(data.fileInfo ?? { error: 'failed' }) as FileInfoResult | Promise<FileInfoResult>
	);
	const playbackOptions = $derived(
		data.playbackOptions as
			| Promise<PlayResponse | null>
			| PlayResponse
			| null
			| undefined
	);
	const uploadedSubtitles = $derived(
		data.uploadedSubtitles as
			| Promise<PlaybackSubtitle[]>
			| PlaybackSubtitle[]
			| null
			| undefined
	);
	const similarItems = $derived(
		data.similarItems as Promise<MediaItem[] | null> | MediaItem[] | null | undefined
	);
	const episodeNavigation = $derived(data.episodeNavigation ?? null);
	const seriesHref = $derived(item.series_id !== null ? `/series/${item.series_id}` : null);
	const seasonHref = $derived(
		item.series_id !== null && item.season !== null
			? `/series/${item.series_id}?season=${item.season}`
			: null
	);
	const episodeHeading = $derived(
		item.episode !== null ? `E${item.episode} · ${item.title}` : item.title
	);
	const episodeArtwork = $derived(isEpisode ? episodeImageURL(item) : null);
	const episodeDuration = $derived(
		Promise.resolve(fileInfo)
			.then((result) => (result.data ? formatDurationSeconds(result.data.duration_seconds) : ''))
			.catch(() => '')
	);
	const segmentsData = $derived(
		(data as PageData & { segments?: ItemSegmentsResponse | null }).segments ?? null
	);
	const manualSegments = $derived<ItemSegment[]>(
		Array.isArray(segmentsData?.manual) ? segmentsData.manual : []
	);
	const segmentValues = $derived<SegmentDraftMap>(
		actionForm?.segmentValues ?? segmentDrafts(manualSegments)
	);
	const segmentChapters = $derived<ItemSegment[]>(
		Array.isArray(segmentsData?.chapters) ? segmentsData.chapters : []
	);

	function chapterFor(kind: SegmentKind): ItemSegment | null {
		return segmentChapters.find((chapter) => chapter.kind === kind) ?? null;
	}
</script>

{#snippet playIcon()}
	<svg
		class="play-icon"
		viewBox="0 0 24 24"
		width="14"
		height="14"
		fill="currentColor"
		aria-hidden="true"
	>
		<path d="M8 5.5v13l11-6.5z" />
	</svg>
{/snippet}

{#snippet techBadges(value: FileInfoResult)}
	{#if value.data}
		{@const file = value.data}
		{@const videoCodec = file.video[0]?.codec?.toUpperCase() ?? ''}
		{@const audio = file.audio[0]}
		{@const audioLabel = audio
			? [formatAudioCodec(audio.codec), formatAudioChannels(audio.channels, audio.channel_layout)]
					.filter(Boolean)
					.join(' ')
			: ''}
		<div class="detail-tech-badges">
			{#if file.quality}
				<span class="detail-tech-badge">{file.quality}</span>
			{/if}
			{#if videoCodec}
				<span class="detail-tech-badge">{videoCodec}</span>
			{/if}
			{#if audioLabel}
				<span class="detail-tech-badge">{audioLabel}</span>
			{/if}
			{#if Number.isFinite(file.size_bytes)}
				<span class="detail-tech-badge">{formatBytes(file.size_bytes)}</span>
			{/if}
			{#if file.playback.supported && (file.playback.method === 'direct' || file.playback.method === 'copy')}
				<span class="detail-tech-badge detail-tech-badge--ok">
					{file.playback.method === 'copy' ? 'Copia directa' : 'Reproducción directa'}
				</span>
			{/if}
		</div>
	{/if}
{/snippet}

{#snippet techBadgesRow()}
	{#if fileInfo instanceof Promise}
		{#await fileInfo then info}
			{@render techBadges(info)}
		{/await}
	{:else}
		{@render techBadges(fileInfo)}
	{/if}
{/snippet}

{#snippet segmentsEditor()}
	{#if data.isAdmin}
		{@const introChapter = chapterFor('intro')}
		{@const creditsChapter = chapterFor('credits')}
		<details class="segments-editor" open={Boolean(actionForm?.segmentsPanel)}>
			<summary>Intro y créditos</summary>
			<p class="segments-help">
				Tiempos en mm:ss o h:mm:ss. Deja una fila vacía para quitar ese segmento.
			</p>
			<form method="POST" action="?/segmentsSave" class="segments-form">
				<div class="segment-row">
					<span class="segment-name">Intro</span>
					<label>
						<span>Inicio</span>
						<input
							name="intro_start"
							value={segmentValues.intro.start}
							placeholder="mm:ss o h:mm:ss"
							inputmode="text"
						/>
					</label>
					<label>
						<span>Fin</span>
						<input
							name="intro_end"
							value={segmentValues.intro.end}
							placeholder="mm:ss o h:mm:ss"
							inputmode="text"
						/>
					</label>
				</div>
				{#if introChapter}
					<p class="segment-detected">
						Detectado en capítulos: {formatSegmentTime(introChapter.start)} –
						{formatSegmentTime(introChapter.end)}
					</p>
				{/if}
				<div class="segment-row">
					<span class="segment-name">Créditos</span>
					<label>
						<span>Inicio</span>
						<input
							name="credits_start"
							value={segmentValues.credits.start}
							placeholder="mm:ss o h:mm:ss"
							inputmode="text"
						/>
					</label>
					<label>
						<span>Fin</span>
						<input
							name="credits_end"
							value={segmentValues.credits.end}
							placeholder="mm:ss o h:mm:ss"
							inputmode="text"
						/>
					</label>
				</div>
				{#if creditsChapter}
					<p class="segment-detected">
						Detectado en capítulos: {formatSegmentTime(creditsChapter.start)} –
						{formatSegmentTime(creditsChapter.end)}
					</p>
				{/if}
				<button class="button" type="submit">Guardar</button>
			</form>
			{#if actionForm?.segmentsPanel && actionForm.message}
				<p
					class={actionForm.success ? 'success' : 'error'}
					role={actionForm.success ? 'status' : 'alert'}
				>
					{actionForm.message}
				</p>
			{/if}
			{#if isEpisode}
				<form method="POST" action="?/segmentsApplySeason" class="segments-apply">
					<button class="button button-secondary" type="submit">
						Aplicar a toda la temporada
					</button>
				</form>
			{/if}
		</details>
	{/if}
{/snippet}

{#snippet trashDialog()}
	<ConfirmActionDialog
		id={`item-trash-${item.id}`}
		triggerLabel="Mover a la papelera"
		title="Mover a la papelera"
		description="El archivo se moverá a la papelera de su disco y podrás restaurarlo durante los días configurados."
		confirmLabel="Mover a la papelera"
		action="?/papelera"
		triggerClass="button button-secondary item-trash-trigger"
	/>
{/snippet}

<svelte:head>
	<title>{item.title} · {data.ui?.server_name ?? 'Cinecat'}</title>
</svelte:head>

{#if isEpisode}
	<nav class="breadcrumbs" aria-label="Ruta">
		{#if seriesHref}
			<a href="/series">Series</a>
			<span class="breadcrumb-separator" aria-hidden="true">›</span>
			<a href={seriesHref}>{item.series_title || 'Serie'}</a>
			{#if seasonHref && item.season !== null}
				<span class="breadcrumb-separator" aria-hidden="true">›</span>
				<a href={seasonHref}>Temporada {item.season}</a>
			{/if}
			<span class="breadcrumb-separator" aria-hidden="true">›</span>
			<span aria-current="page">
				{item.episode !== null ? `Episodio ${item.episode}` : 'Episodio'}
			</span>
		{:else}
			<span>Series</span>
			{#if item.season !== null}
				<span class="breadcrumb-separator" aria-hidden="true">›</span>
				<span>Temporada {item.season}</span>
			{/if}
			<span class="breadcrumb-separator" aria-hidden="true">›</span>
			<span aria-current="page">
				{item.episode !== null ? `Episodio ${item.episode}` : 'Episodio'}
			</span>
		{/if}
	</nav>

	<section class="episode-detail">
		{#if episodeArtwork}
			<div class="episode-hero" aria-hidden="true">
				<img src={episodeArtwork} alt="" loading="lazy" />
			</div>
		{/if}

		<div class="episode-detail-body">
			<p class="kicker">{item.series_title || 'Episodio'}</p>
			<h1>{episodeHeading}</h1>

			<p class="detail-meta">
				{#if item.season !== null && item.episode !== null}
					<span>T{item.season}E{item.episode}</span>
				{/if}
				{#await episodeDuration}
					<span class="episode-duration">…</span>
				{:then duration}
					{#if duration}
						<span class="episode-duration"> · {duration}</span>
					{/if}
				{/await}
			</p>

			{@render techBadgesRow()}

			{#if item.season !== null && item.episode !== null}
				<p class="detail-extra">Temporada {item.season}, episodio {item.episode}</p>
			{/if}

			<p class="detail-overview">{item.overview ?? 'Sin sinopsis'}</p>

			<div class="detail-actions">
				{#if hasProgress}
					<a class="button" href={`/items/${item.id}/play`}>Continuar · {progressLabel}</a>
					<a class="button button-secondary" href={`/items/${item.id}/play?t=0`}>
						Desde el principio
					</a>
				{:else}
					<a class="button" href={`/items/${item.id}/play`}>Reproducir</a>
				{/if}
				<form method="POST" action="?/watched" use:enhance>
					<input type="hidden" name="watched" value={item.watched ? '0' : '1'} />
					<button class="button button-secondary" type="submit" aria-pressed={item.watched}>
						{item.watched ? 'Marcada como vista · Desmarcar' : 'Marcar como visto'}
					</button>
				</form>
				{#if item.favorite !== undefined || item.watchlist !== undefined}
					<ListToggle kind="item" id={item.id} list="favorite" active={item.favorite ?? false} label="Favorito" />
					<ListToggle
						kind="item"
						id={item.id}
						list="watchlist"
						active={item.watchlist ?? false}
						label="Próximas a ver"
					/>
				{/if}
			</div>

			{#if playbackOptions}
				{#if playbackOptions instanceof Promise}
					{#await playbackOptions then playback}
						{#if playback}<PlaybackOptions options={playback} />{/if}
					{/await}
				{:else}
					<PlaybackOptions options={playbackOptions} />
				{/if}
			{/if}

			{#if hasProgress}
				<div
					class="detail-progress"
					role="progressbar"
					aria-label={`Progreso de ${item.title}`}
					aria-valuemin="0"
					aria-valuemax="100"
					aria-valuenow={progressValue}
				>
					<span style={`width: ${progressValue}%`}></span>
				</div>
			{/if}

			{#if actionForm?.message && !actionForm.subtitlePanel && !actionForm.segmentsPanel}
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
		<CastRow credits={item.credits} cast={item.cast} directors={item.directors} />

		<FilePanel
			result={fileInfo}
			itemId={item.id}
			isAdmin={data.isAdmin}
			uploadedSubtitles={uploadedSubtitles}
			subtitleMessage={actionForm?.subtitlePanel ? actionForm.message : null}
			subtitleSuccess={Boolean(actionForm?.success)}
		/>

		{@render segmentsEditor()}

		<EpisodeNav
			previous={episodeNavigation?.previous ?? null}
			next={episodeNavigation?.next ?? null}
		/>

		{#if data.isAdmin}
			<div class="detail-admin-footer">
				{#if seriesHref}
					<a class="text-link" href={`${seriesHref}?corregir=1`}>Corregir la serie</a>
				{/if}
				{@render trashDialog()}
			</div>
		{/if}
	</div>
{:else if isClip}
	<a class="back" href="/videos">← Volver a Vídeos</a>

	<section class="detail clip-detail">
		<div
			class="clip-detail-art"
			style={`--poster-a: ${colors.from}; --poster-b: ${colors.to};`}
			aria-hidden="true"
		>
			<span class="clip-detail-play">▶</span>
			<span class="clip-detail-title">{item.title}</span>
		</div>

		<div class="detail-info">
			<p class="kicker">Vídeo</p>
			<h1>{item.title}</h1>

			{@render techBadgesRow()}

			<div class="detail-actions">
				{#if hasProgress}
					<a class="button" href={`/items/${item.id}/play`}>Continuar · {progressLabel}</a>
					<a class="button button-secondary" href={`/items/${item.id}/play?t=0`}>
						Desde el principio
					</a>
				{:else}
					<a class="button" href={`/items/${item.id}/play`}>Reproducir</a>
				{/if}
				<form method="POST" action="?/watched" use:enhance>
					<input type="hidden" name="watched" value={item.watched ? '0' : '1'} />
					<button class="button button-secondary" type="submit" aria-pressed={item.watched}>
						{item.watched ? 'Marcada como vista · Desmarcar' : 'Marcar como visto'}
					</button>
				</form>
				{#if item.favorite !== undefined || item.watchlist !== undefined}
					<ListToggle kind="item" id={item.id} list="favorite" active={item.favorite ?? false} label="Favorito" />
					<ListToggle
						kind="item"
						id={item.id}
						list="watchlist"
						active={item.watchlist ?? false}
						label="Próximas a ver"
					/>
				{/if}
			</div>

			{#if playbackOptions}
				{#if playbackOptions instanceof Promise}
					{#await playbackOptions then playback}
						{#if playback}<PlaybackOptions options={playback} />{/if}
					{/await}
				{:else}
					<PlaybackOptions options={playbackOptions} />
				{/if}
			{/if}

			{#if hasProgress}
				<div
					class="detail-progress"
					role="progressbar"
					aria-label={`Progreso de ${item.title}`}
					aria-valuemin="0"
					aria-valuemax="100"
					aria-valuenow={progressValue}
				>
					<span style={`width: ${progressValue}%`}></span>
				</div>
			{/if}

			{#if actionForm?.message && !actionForm.subtitlePanel && !actionForm.segmentsPanel}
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
		<FilePanel
			result={fileInfo}
			itemId={item.id}
			isAdmin={data.isAdmin}
			uploadedSubtitles={uploadedSubtitles}
			subtitleMessage={actionForm?.subtitlePanel ? actionForm.message : null}
			subtitleSuccess={Boolean(actionForm?.success)}
		/>

		{@render segmentsEditor()}

		{#if data.isAdmin}
			<div class="detail-admin-footer">
				{@render trashDialog()}
			</div>
		{/if}
	</div>
{:else}
	<a class="back" href="/movies">← Volver a la cartelera</a>

	<section class="detail" class:detail-movie={isMovie}>
		{#if isMovie && item.backdrop_url}
			<div class="detail-backdrop" aria-hidden="true">
				<img src={item.backdrop_url} alt="" loading="lazy" />
			</div>
		{/if}

		<div
			class="detail-poster"
			class:detail-poster--image={Boolean(item.poster_url)}
			style={`--poster-a: ${colors.from}; --poster-b: ${colors.to};`}
			aria-hidden="true"
		>
			<span class="poster-kind">{kindLabel(item.kind)}</span>
			{#if item.poster_url}
				<img
					class="detail-poster-img"
					src={item.poster_url}
					alt={`Cartel de ${item.title}`}
					loading="lazy"
				/>
			{:else}
				<span class="detail-poster-title">{item.title}</span>
			{/if}
		</div>

		<div class="detail-info">
			<p class="kicker">{kindLabel(item.kind)}</p>
			<h1>{item.title}</h1>

			{#if originalTitle}
				<p class="detail-original-title"><em>{originalTitle}</em></p>
			{/if}

			{#if meta}
				<p class="detail-meta">{meta}</p>
			{/if}

			{@render techBadgesRow()}

			{#if showStatus}
				<p class="detail-status">{matchStatusLabel(item)}</p>
			{/if}

			{#if isMovie && item.tagline}
				<blockquote class="detail-tagline">
					<p>«{item.tagline}»</p>
				</blockquote>
			{/if}

			{#if item.overview}
				<p class="detail-overview">{item.overview}</p>
			{/if}

			{#if showLanguageWarning}
				<p class="detail-note">Sinopsis no disponible en castellano.</p>
			{/if}

			<div class="detail-actions">
				{#if hasProgress}
					<a class="button" href={`/items/${item.id}/play`}>
						{@render playIcon()}Continuar · {progressLabel}
					</a>
					<a class="button button-secondary" href={`/items/${item.id}/play?t=0`}>
						Desde el principio
					</a>
				{:else}
					<a class="button" href={`/items/${item.id}/play`}>
						{@render playIcon()}Reproducir
					</a>
				{/if}
				{#if isMovie && item.trailer_url}
					<a
						class="button button-secondary"
						href={item.trailer_url}
						target="_blank"
						rel="noopener noreferrer"
					>
						{item.trailer_language === 'en' ? 'Ver tráiler (en inglés)' : 'Ver tráiler'}
					</a>
				{/if}
				<form method="POST" action="?/watched" use:enhance>
					<input type="hidden" name="watched" value={item.watched ? '0' : '1'} />
					<button class="button button-secondary" type="submit" aria-pressed={item.watched}>
						{item.watched ? 'Marcada como vista · Desmarcar' : 'Marcar como visto'}
					</button>
				</form>
				{#if item.favorite !== undefined || item.watchlist !== undefined}
					<ListToggle kind="item" id={item.id} list="favorite" active={item.favorite ?? false} label="Favorito" />
					<ListToggle
						kind="item"
						id={item.id}
						list="watchlist"
						active={item.watchlist ?? false}
						label="Próximas a ver"
					/>
				{/if}
			</div>

			{#if playbackOptions}
				{#if playbackOptions instanceof Promise}
					{#await playbackOptions then playback}
						{#if playback}<PlaybackOptions options={playback} />{/if}
					{/await}
				{:else}
					<PlaybackOptions options={playbackOptions} />
				{/if}
			{/if}

			{#if hasProgress}
				<div
					class="detail-progress"
					role="progressbar"
					aria-label={`Progreso de ${item.title}`}
					aria-valuemin="0"
					aria-valuemax="100"
					aria-valuenow={progressValue}
				>
					<span style={`width: ${progressValue}%`}></span>
				</div>
			{/if}

			{#if actionForm?.message && !actionForm.subtitlePanel && !actionForm.segmentsPanel}
				<p
					class={actionForm.success ? 'success' : 'error'}
					role={actionForm.success ? 'status' : 'alert'}
				>
					{actionForm.message}
				</p>
			{/if}

			{#if isMovie}
				<div class="detail-links-row">
					<ItemFacts {item} />
					{#if item.collections.length > 0}
						<span class="detail-links-label">Forma parte de</span>
						<ul class="detail-collection-pills">
							{#each item.collections as collection (collection.id)}
								<li>
									<a class="detail-chip" href={`/collections/${collection.id}`}>
										{collection.name}
									</a>
								</li>
							{/each}
						</ul>
					{/if}
					{#if data.isAdmin}
						<CollectionManageDialog
							itemID={item.id}
							collections={item.collections}
							options={data.collectionOptions ?? []}
							open={collectionPanelOpen}
							defaultName={actionForm?.collectionName ?? ''}
							defaultOverview={actionForm?.collectionOverview ?? ''}
						/>
					{/if}
				</div>
			{/if}
		</div>
	</section>

	<div class="detail-body">
		<CastRow credits={item.credits} cast={item.cast} directors={item.directors} />

		{#if isMovie && similarItems}
			{#if Array.isArray(similarItems)}
				{@const similar = similarItems as MediaItem[]}
				{#if similar.length > 0}
					<RowScroller title="Más como este">
						{#snippet children()}
							{#each similar as similarItem (similarItem.id)}
								<li>
									<PosterCard item={similarItem} posterUrl={similarItem.poster_url} />
								</li>
							{/each}
						{/snippet}
					</RowScroller>
				{/if}
			{:else}
				{#await similarItems then similar}
					{#if similar && similar.length > 0}
						<RowScroller title="Más como este">
							{#snippet children()}
								{#each similar as similarItem (similarItem.id)}
									<li>
										<PosterCard item={similarItem} posterUrl={similarItem.poster_url} />
									</li>
								{/each}
							{/snippet}
						</RowScroller>
					{/if}
				{/await}
			{/if}
		{/if}

		<FilePanel
			result={fileInfo}
			itemId={item.id}
			isAdmin={data.isAdmin}
			uploadedSubtitles={uploadedSubtitles}
			subtitleMessage={actionForm?.subtitlePanel ? actionForm.message : null}
			subtitleSuccess={Boolean(actionForm?.success)}
		/>

		{#if data.isAdmin}
			<section class="detail-admin-panel">
				{@render segmentsEditor()}
				{#if isMovie}
					<ImagePanel
						{item}
						open={imagePanelOpen}
						{imageOptions}
						{imageListKind}
					/>
					<MatchDialog {item} {candidates} {search} open={panelOpen} />
					<div class="detail-admin-footer">
						{@render trashDialog()}
					</div>
				{/if}
			</section>
		{/if}
	</div>
{/if}

<style>
	.segments-editor {
		margin: 1.5rem 0;
		padding: 0.9rem 1rem;
		border: 1px solid var(--borde-suave);
		border-radius: 4px;
		background: var(--superficie);
	}

	.segments-editor summary {
		cursor: pointer;
		color: var(--granate);
		font-family: 'Fraunces', Georgia, serif;
		font-size: 1.1rem;
		font-weight: 600;
	}

	.segments-help {
		margin: 0.6rem 0;
		color: var(--texto-apagado);
		font-size: 0.8rem;
	}

	.segment-row {
		display: grid;
		grid-template-columns: minmax(5rem, 0.8fr) repeat(2, minmax(0, 1fr));
		gap: 0.6rem;
		align-items: end;
		margin: 0.6rem 0;
	}

	.segment-row label {
		display: grid;
		gap: 0.2rem;
		color: var(--texto-tenue);
		font-size: 0.7rem;
		font-weight: 600;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}

	.segment-row input {
		width: 100%;
		padding: 0.45rem 0.55rem;
		border: 1px solid var(--borde-medio);
		border-radius: 3px;
		background: var(--crema-clara);
		color: var(--tinta);
		font: inherit;
		font-size: 0.85rem;
		letter-spacing: normal;
		text-transform: none;
	}

	.segment-name {
		padding-bottom: 0.55rem;
		color: var(--granate);
		font-weight: 600;
	}

	.segment-detected {
		margin: -0.2rem 0 0.6rem;
		color: var(--texto-apagado);
		font-size: 0.75rem;
	}

	.segments-form > .button {
		margin-top: 0.4rem;
	}

	.segments-apply {
		margin-top: 0.8rem;
		padding-top: 0.7rem;
		border-top: 1px solid var(--borde-tenue);
	}

	@media (max-width: 600px) {
		.segment-row {
			grid-template-columns: 1fr 1fr;
		}

		.segment-name {
			grid-column: 1 / -1;
			padding-bottom: 0;
		}
	}
</style>
