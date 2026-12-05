<script lang="ts">
	import type { MediaItem } from '$lib/api';

	let { item }: { item: MediaItem } = $props();

	const hasLinks = $derived(Boolean(item.imdb_id || item.tmdb_id));
</script>

{#if hasLinks}
	<div class="item-facts-chips">
		<span class="visually-hidden">Enlaces</span>
		{#if item.imdb_id}
			<a
				class="detail-chip"
				href={`https://www.imdb.com/title/${item.imdb_id}/`}
				target="_blank"
				rel="noopener noreferrer"
			>
				Ficha en IMDb
				<span class="detail-chip-arrow" aria-hidden="true">↗</span>
			</a>
		{/if}
		{#if item.tmdb_id}
			<a
				class="detail-chip"
				href={`https://www.themoviedb.org/movie/${item.tmdb_id}`}
				target="_blank"
				rel="noopener noreferrer"
			>
				Ficha en TMDB
				<span class="detail-chip-arrow" aria-hidden="true">↗</span>
			</a>
		{/if}
	</div>
{/if}

<style>
	.item-facts-chips {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.45rem;
		min-width: 0;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		padding: 0;
		overflow: hidden;
		clip: rect(0 0 0 0);
		clip-path: inset(50%);
		white-space: nowrap;
		border: 0;
	}
</style>
