<script lang="ts">
	import Player from '$lib/components/Player.svelte';
	import { formatExpiry } from '$lib/media';
	import { formatProgressTime } from '$lib/progress';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const modeLabel = $derived(
		data.play?.mode === 'remux' ? 'Remux HLS' : 'Reproducción directa'
	);
</script>

<svelte:head>
	<title>Reproducir {data.item.title} · {data.ui?.server_name ?? 'Cinecat'}</title>
</svelte:head>

<section class="play-page">
	<header class="play-header">
		<a class="back" href={`/items/${data.item.id}`}>← Volver a la ficha</a>
		<div class="play-heading">
			<p class="kicker">{modeLabel}</p>
			<h1>{data.item.title}</h1>
		</div>
		{#if data.play && data.startAt > 0 && data.item.progress}
			<p class="continue-note">
				Continúas por {formatProgressTime(data.startAt)}.
				<a href={`/items/${data.item.id}/play?t=0`}>Empezar desde el principio</a>
			</p>
		{/if}
	</header>

	{#if data.play && data.playUrl}
		<div class="player-stage" data-fullscreen-root>
			{#key data.item.id}
			<Player
				src={data.playUrl}
				mode={data.play.mode}
				title={data.item.title}
				itemId={data.item.id}
				startAt={data.startAt}
				options={data.play}
				nextEpisodeUrl={data.nextEpisodeUrl}
				autoplayNext={data.play.autoplay_next ?? true}
				autoplaySeriesId={data.item.series_id}
			/>
			{/key}
		</div>
		<p class="play-footnote">Enlace válido hasta {formatExpiry(data.play.expires_at)}</p>
	{:else}
		<p class="error" role="alert">{data.playError}</p>
	{/if}
</section>

<style>
	.play-page {
		width: min(96rem, 100%);
		margin: 0 auto;
	}
	.play-header {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.5rem 1.1rem;
		padding-bottom: 0.7rem;
		border-bottom: 1px solid var(--borde-tenue);
	}
	.play-header .back {
		margin: 0;
		white-space: nowrap;
	}
	.play-heading {
		display: flex;
		align-items: baseline;
		gap: 0.7rem;
		min-width: 0;
	}
	.play-heading .kicker {
		font-size: 0.68rem;
		letter-spacing: 0.2em;
		white-space: nowrap;
	}
	.play-heading h1 {
		margin: 0;
		overflow: hidden;
		font-family: 'Fraunces', Georgia, serif;
		font-size: clamp(1.15rem, 2.2vw, 1.7rem);
		font-weight: 700;
		line-height: 1.15;
		color: var(--granate);
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.continue-note {
		margin: 0 0 0 auto;
		padding: 0.25rem 0.65rem;
		border-left: 2px solid var(--dorado);
		background: var(--tinte);
		font-size: 0.76rem;
		line-height: 1.4;
		color: var(--texto-tenue);
	}
	.continue-note a {
		color: var(--naranja);
		font-weight: 600;
		text-underline-offset: 0.2em;
	}
	.player-stage {
		margin-top: 0.9rem;
		padding: clamp(0.25rem, 0.8vw, 0.6rem);
	}
	.play-footnote {
		margin: 0.45rem 0 0;
		font-size: 0.68rem;
		letter-spacing: 0.04em;
		color: var(--texto-apagado);
		text-align: right;
	}
	@media (max-width: 700px) {
		.play-heading {
			flex-direction: column;
			align-items: flex-start;
			gap: 0.1rem;
		}
		.play-heading h1 {
			white-space: normal;
		}
		.continue-note {
			margin-left: 0;
		}
	}
</style>
