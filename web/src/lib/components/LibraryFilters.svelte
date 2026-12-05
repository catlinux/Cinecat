<script lang="ts">
	import type { GenreCount } from '$lib/api';
	import { genreOptions, mutateHref, type LibraryFilterState } from '$lib/movies';

	let {
		filters,
		genres,
		isAdmin,
		unmatchedCount,
		currentUrl,
		action = '/movies',
		showField = true,
		showWatched = true,
		showCollection = false,
		searchPlaceholder = 'Título, actor, directora…'
	}: {
		filters: LibraryFilterState;
		genres: GenreCount[];
		isAdmin: boolean;
		unmatchedCount: number;
		currentUrl: string;
		action?: string;
		showField?: boolean;
		showWatched?: boolean;
		showCollection?: boolean;
		searchPlaceholder?: string;
	} = $props();

	const orderedGenres = $derived(genreOptions(genres));
	const letters = ['#', ...'ABCDEFGHIJKLMNOPQRSTUVWXYZ'];
	const letterLinks = $derived(
		letters.map((letter) => ({
			letter,
			active: filters.letter === letter,
			href: mutateHref(currentUrl, {
				letter: filters.letter === letter ? null : letter
			})
		}))
	);
	const unmatchedHref = $derived(
		mutateHref(currentUrl, { unmatched: filters.unmatched ? null : '1' })
	);
	const currentGenreMissing = $derived(
		Boolean(filters.genre) && !orderedGenres.some((genre) => genre.name === filters.genre)
	);

	let formEl: HTMLFormElement | undefined = $state();
	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	function submitNow() {
		if (searchTimer) {
			clearTimeout(searchTimer);
			searchTimer = undefined;
		}
		formEl?.requestSubmit();
	}

	function scheduleSearch() {
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(submitNow, 300);
	}

	$effect(() => () => {
		if (searchTimer) clearTimeout(searchTimer);
	});
</script>

<div class="movies-toolbar">
	<form
		class="filters-form"
		class:filters-form--compact={!showField && !showWatched}
		method="GET"
		{action}
		bind:this={formEl}
	>
		{#if filters.letter}
			<input type="hidden" name="letter" value={filters.letter} />
		{/if}
		{#if filters.unmatched}
			<input type="hidden" name="unmatched" value="1" />
		{/if}

		<label class="filter-field filter-search">
			<span>Buscar</span>
			<span class="filter-search-box">
				<svg class="filter-search-icon" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
					<circle cx="11" cy="11" r="6.5" />
					<path d="m16.4 16.4 4.1 4.1" />
				</svg>
				<input
					type="search"
					name="q"
					value={filters.q}
					placeholder={searchPlaceholder}
					autocomplete="off"
					oninput={scheduleSearch}
				/>
			</span>
		</label>

		{#if showField}
			<label class="filter-field filter-select">
				<span>Buscar en</span>
				<select name="field" onchange={() => submitNow()}>
					<option value="all" selected={(filters.field ?? 'all') === 'all'}>Todo</option>
					<option value="title" selected={filters.field === 'title'}>Título</option>
					<option value="cast" selected={filters.field === 'cast'}>Reparto</option>
					<option value="director" selected={filters.field === 'director'}>Dirección</option>
				</select>
			</label>
		{/if}

		<label class="filter-field filter-select">
			<span>Género</span>
			<select name="genre" onchange={() => submitNow()}>
				<option value="" selected={!filters.genre}>Todos</option>
				{#if currentGenreMissing}
					<option value={filters.genre ?? ''} selected>{filters.genre}</option>
				{/if}
				{#each orderedGenres as genre (genre.name)}
					<option value={genre.name} selected={filters.genre === genre.name}>
						{genre.name} ({genre.count})
					</option>
				{/each}
			</select>
		</label>

		{#if showCollection}
			<label class="filter-field filter-select">
				<span>Colección</span>
				<select name="collection" onchange={() => submitNow()}>
					<option value="" selected={!filters.collection}>Todas</option>
					<option value="any" selected={filters.collection === 'any'}>En una colección</option>
					<option value="none" selected={filters.collection === 'none'}>Sin colección</option>
				</select>
			</label>
		{/if}

		<label class="filter-field filter-select">
			<span>Orden</span>
			<select name="sort" onchange={() => submitNow()}>
				<option value="title" selected={filters.sort === 'title'}>Título</option>
				<option value="year" selected={filters.sort === 'year'}>Año</option>
				<option value="added" selected={filters.sort === 'added'}>Recientes</option>
			</select>
		</label>

		{#if showWatched}
			<label class="filter-field filter-select">
				<span>Visionado</span>
				<select name="watched" onchange={() => submitNow()}>
					<option value="" selected={!filters.watched}>Todas</option>
					<option value="false" selected={filters.watched === 'false'}>Sin ver</option>
					<option value="true" selected={filters.watched === 'true'}>Vistas</option>
				</select>
			</label>
		{/if}

		<button type="submit" class="button button-secondary filter-submit">Aplicar</button>
	</form>

	<nav class="letter-strip" aria-label="Filtrar por letra">
		<span class="filter-inline-label">Letra</span>
		{#each letterLinks as link (link.letter)}
			<a
				href={link.href}
				class:letter-active={link.active}
				aria-current={link.active ? 'page' : undefined}>{link.letter}</a
			>
		{/each}
	</nav>

	{#if isAdmin}
		<a
			class="unmatched-link"
			class:unmatched-active={filters.unmatched}
			href={unmatchedHref}
			aria-current={filters.unmatched ? 'page' : undefined}
		>
			Sin identificar ({unmatchedCount})
		</a>
	{/if}
</div>
