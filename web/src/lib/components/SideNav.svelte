<script lang="ts">
	import ThemeToggle from './ThemeToggle.svelte';
	import type { PublicUI } from '$lib/settings';

	let {
		ui,
		activeCategory = null,
		isHome = false,
		isAdmin = false,
		hasSession = false,
		hasMovies = true,
		hasCollections = true,
		hasSeries = true,
		hasClips = false,
		hasMusic = false,
		hasPhotos = false,
		versionLabel
	}: {
		ui: PublicUI;
		activeCategory?:
			| 'movies'
			| 'collections'
			| 'series'
			| 'videos'
			| 'music'
			| 'photos'
			| 'favorites'
			| 'watchlist'
			| 'history'
			| null;
		isHome?: boolean;
		isAdmin?: boolean;
		hasSession?: boolean;
		hasMovies?: boolean;
		hasCollections?: boolean;
		hasSeries?: boolean;
		hasClips?: boolean;
		hasMusic?: boolean;
		hasPhotos?: boolean;
		versionLabel: string;
	} = $props();

	let mobileOpen = $state(false);
</script>

<aside class="side-nav" class:side-open={mobileOpen}>
	<div class="side-topbar">
		<div class="side-brand">
			<a class="side-wordmark" href="/">{ui.server_name}</a>
			{#if ui.tagline}
				<p class="side-tagline">{ui.tagline}</p>
			{/if}
		</div>
		<button
			class="side-menu-toggle"
			type="button"
			aria-expanded={mobileOpen}
			aria-controls="side-nav-panel"
			aria-label={mobileOpen ? 'Cerrar menú' : 'Abrir menú'}
			onclick={() => (mobileOpen = !mobileOpen)}
		>
			{#if mobileOpen}
				<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
					<path
						d="M6 6l12 12M18 6L6 18"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
					/>
				</svg>
			{:else}
				<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">
					<path
						d="M4 7h16M4 12h16M4 17h16"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						stroke-linecap="round"
					/>
				</svg>
			{/if}
		</button>
	</div>

	<nav aria-label="Principal" id="side-nav-panel">
		<ul class="side-links">
			<li>
				<a href="/" aria-current={isHome ? 'page' : undefined}>Inicio</a>
			</li>
			{#if hasMovies}
				<li>
					<a
						href="/movies"
						aria-current={activeCategory === 'movies' ? 'page' : undefined}>Películas</a
					>
				</li>
			{/if}
			{#if hasCollections && ui.show_collections}
				<li>
					<a
						href="/collections"
						aria-current={activeCategory === 'collections' ? 'page' : undefined}
						>Colecciones</a
					>
				</li>
			{/if}
			{#if hasSeries && ui.show_series}
				<li>
					<a
						href="/series"
						aria-current={activeCategory === 'series' ? 'page' : undefined}>Series</a
					>
				</li>
			{/if}
			{#if hasClips}
				<li>
					<a
						href="/videos"
						aria-current={activeCategory === 'videos' ? 'page' : undefined}>Vídeos</a
					>
				</li>
			{/if}
			{#if hasMusic}
				<li>
					<a
						href="/music"
						aria-current={activeCategory === 'music' ? 'page' : undefined}>Música</a
					>
				</li>
			{/if}
			{#if hasPhotos}
				<li>
					<a
						href="/photos"
						aria-current={activeCategory === 'photos' ? 'page' : undefined}>Fotos</a
					>
				</li>
			{/if}
		</ul>

		{#if hasSession}
			<div class="side-lists">
				<a
					href="/favorites"
					aria-current={activeCategory === 'favorites' ? 'page' : undefined}>Favoritos</a
				>
				<a
					href="/watchlist"
					aria-current={activeCategory === 'watchlist' ? 'page' : undefined}
					>Próximas a ver</a
				>
				<a
					href="/history"
					aria-current={activeCategory === 'history' ? 'page' : undefined}>Historial</a
				>
			</div>
		{/if}

		{#if isAdmin || hasSession}
			<div class="side-account">
				{#if isAdmin}
					<a href="/admin">Administración</a>
				{/if}
				{#if hasSession}
					<a href="/account">Mi cuenta</a>
					<form method="POST" action="/login?/logout" class="side-logout-form">
						<button class="side-link-button" type="submit">Cerrar sesión</button>
					</form>
				{/if}
			</div>
		{/if}
	</nav>

	<div class="side-foot">
		<ThemeToggle defaultPreference={ui.theme_default} />
		<p class="side-version">{ui.server_name} {versionLabel} · GPL-3.0</p>
	</div>
</aside>

<style>
	.side-nav {
		position: sticky;
		top: 0;
		align-self: start;
		display: flex;
		flex-direction: column;
		width: 10.5rem;
		height: 100vh;
		overflow-y: auto;
		padding: 1.15rem 0.65rem 1.15rem clamp(0.75rem, 1.5vw, 1.1rem);
		border-right: 1px solid var(--borde-suave);
	}
	.side-topbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.side-menu-toggle {
		display: none;
		align-items: center;
		justify-content: center;
		width: 2.5rem;
		height: 2.5rem;
		padding: 0;
		border: 1px solid var(--borde-medio);
		border-radius: var(--radio-sm);
		background: var(--superficie);
		color: var(--granate);
		cursor: pointer;
	}
	.side-menu-toggle:hover {
		border-color: var(--granate);
	}
	.side-menu-toggle svg {
		width: 1.25rem;
		height: 1.25rem;
	}
	.side-brand {
		margin-bottom: 1rem;
	}
	.side-wordmark {
		display: inline-block;
		overflow-wrap: anywhere;
		font-family: 'Fraunces', Georgia, serif;
		font-size: 1.2rem;
		font-weight: 700;
		letter-spacing: 0.02em;
		color: var(--granate);
		text-decoration: none;
	}
	.side-tagline {
		margin: 0.15rem 0 0;
		overflow-wrap: anywhere;
		color: var(--granate);
		font-size: 0.58rem;
		font-weight: 600;
		letter-spacing: 0.14em;
		line-height: 1.35;
		text-transform: uppercase;
	}
	.side-nav nav {
		flex: 1;
	}
	.side-links {
		display: flex;
		flex-direction: column;
		gap: 0.15rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.side-links a,
	.side-lists a,
	.side-account a,
	.side-account button {
		display: flex;
		align-items: center;
		min-height: 40px;
		padding: 0.5rem 0.75rem;
		border-left: 3px solid transparent;
		border-radius: var(--radio-sm);
		color: var(--texto-tenue);
		font-size: 0.82rem;
		font-weight: 500;
		letter-spacing: 0.02em;
		text-decoration: none;
	}
	.side-links a:hover,
	.side-lists a:hover,
	.side-account a:hover,
	.side-account button:hover {
		background: var(--tinte);
		color: var(--granate);
	}
	.side-links a[aria-current='page'] {
		border-left-color: var(--granate);
		background: var(--tinte);
		color: var(--granate);
		font-weight: 600;
	}
	.side-lists {
		display: flex;
		flex-direction: column;
		gap: 0.1rem;
		margin-top: 0.65rem;
		padding-top: 0.65rem;
		border-top: 1px solid var(--borde-suave);
	}
	.side-lists a[aria-current='page'] {
		border-left-color: var(--dorado);
		background: var(--tinte);
		color: var(--naranja);
		font-weight: 600;
	}
	.side-account {
		display: flex;
		flex-direction: column;
		gap: 0.1rem;
		margin-top: 0.75rem;
		padding-top: 0.75rem;
		border-top: 1px solid var(--borde-suave);
	}
	.side-logout-form {
		display: flex;
		margin: 0;
	}
	.side-account .side-link-button {
		width: 100%;
		border: 0;
		border-left: 3px solid transparent;
		background: transparent;
		text-align: left;
		cursor: pointer;
	}
	.side-foot {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		margin-top: auto;
		padding-top: 0.75rem;
		border-top: 1px solid var(--borde-suave);
	}
	.side-foot :global(.theme-toggle) {
		justify-content: center;
	}
	.side-foot :global(.theme-toggle button) {
		padding: 0.3rem 0.35rem;
		font-size: 0.58rem;
		letter-spacing: 0.04em;
	}
	.side-version {
		margin: 0;
		overflow-wrap: anywhere;
		color: var(--texto-apagado);
		font-size: 0.6rem;
		line-height: 1.35;
	}

	@media (max-width: 900px) {
		.side-nav {
			position: static;
			width: 100%;
			height: auto;
			overflow: visible;
			padding: 0.75rem clamp(1rem, 4vw, 3rem);
			border-right: 0;
			border-bottom: 1px solid var(--borde-suave);
		}
		.side-brand {
			margin-bottom: 0;
		}
		.side-wordmark {
			font-size: 1.35rem;
		}
		.side-tagline {
			display: none;
		}
		.side-menu-toggle {
			display: inline-flex;
		}
		.side-nav:not(.side-open) nav,
		.side-nav:not(.side-open) .side-foot {
			display: none;
		}
		.side-nav nav {
			flex: 0 1 auto;
			margin-top: 0.85rem;
			padding-top: 0.7rem;
			border-top: 1px solid var(--borde-suave);
		}
		.side-links {
			gap: 0.15rem;
		}
		.side-links a,
		.side-lists a,
		.side-account a,
		.side-account button {
			padding: 0.65rem 0.75rem;
			font-size: 0.9rem;
		}
		.side-account .side-link-button {
			width: 100%;
		}
		.side-foot {
			margin-top: 0.85rem;
		}
	}
</style>
