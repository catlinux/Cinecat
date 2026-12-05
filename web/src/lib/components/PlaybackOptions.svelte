<script lang="ts">
	import { enhance } from '$app/forms';
	import type { PlayResponse } from '$lib/api';
	import { formatAudioTrack, formatSubtitleTrack } from '$lib/media';

	let { options }: { options: PlayResponse } = $props();

	const audioTracks = $derived(options.audio_tracks ?? []);
	const qualities = $derived(options.qualities ?? []);
	const subtitles = $derived(options.subtitles ?? []);

	const selectedAudio = $derived(
		audioTracks.find((track) => track.index === (options.selected_audio ?? 0)) ?? null
	);
	const audioSummary = $derived(selectedAudio ? formatAudioTrack(selectedAudio) : 'No disponible');
	const subtitleSummary = $derived(
		options.selected_subtitle
			? (subtitles.find((subtitle) => subtitle.id === options.selected_subtitle)?.language_name ??
				'Subtítulos')
			: 'Sin subtítulos'
	);
	const qualitySummary = $derived(
		options.selected_quality
			? (qualities.find((quality) => quality.value === options.selected_quality)?.label ?? 'Auto')
			: 'Auto'
	);

	function submitOnChange(event: Event) {
		const select = event.currentTarget as HTMLSelectElement;
		select.form?.requestSubmit();
	}
</script>

<section class="playback-options" aria-label="Opciones de reproducción">
	<details class="playback-options-drawer">
		<summary>
			<span class="playback-options-title">Reproducción</span>
			<span class="playback-options-pills">
				<span class="pill"><span class="pill-label">Audio</span>{audioSummary}</span>
				<span class="pill"><span class="pill-label">Subtítulos</span>{subtitleSummary}</span>
				<span class="pill"><span class="pill-label">Calidad</span>{qualitySummary}</span>
			</span>
			<svg class="playback-options-chevron" viewBox="0 0 24 24" aria-hidden="true">
				<path d="m7 9.5 5 5 5-5" />
			</svg>
		</summary>
		<div class="playback-options-body">
			<form method="POST" action="?/preferences" use:enhance>
				<label>
					<span>Audio</span>
					<select
						name="audio_index"
						disabled={audioTracks.length === 0}
						onchange={submitOnChange}
					>
						{#each audioTracks as track (track.index)}
							<option
								value={track.index}
								selected={track.index === (options.selected_audio ?? 0)}
							>
								{formatAudioTrack(track)}
							</option>
						{/each}
						{#if audioTracks.length === 0}<option value="">No disponible</option>{/if}
					</select>
				</label>
				<label>
					<span>Subtítulos</span>
					<select
						name="subtitle_id"
						disabled={subtitles.length === 0}
						onchange={submitOnChange}
					>
						<option value="" selected={(options.selected_subtitle ?? null) === null}>
							Sin subtítulos
						</option>
						{#each subtitles as subtitle (subtitle.id)}
							<option value={subtitle.id} selected={subtitle.id === options.selected_subtitle}>
								{formatSubtitleTrack(subtitle)}
							</option>
						{/each}
					</select>
				</label>
				<label>
					<span>Calidad</span>
					<select
						name="quality"
						disabled={qualities.length === 0}
						onchange={submitOnChange}
					>
						{#each qualities as quality (quality.value)}
							<option
								value={quality.value}
								selected={quality.value === (options.selected_quality ?? 'auto')}
							>
								{quality.label}
							</option>
						{/each}
					</select>
				</label>
				<button type="submit" class="visually-hidden">Guardar</button>
				<noscript><button type="submit" class="noscript-save">Guardar</button></noscript>
			</form>
			<form method="POST" action="?/preferences" use:enhance class="reset-form">
				<input type="hidden" name="reset" value="1" />
				<button type="submit" class="text-link">Restablecer</button>
			</form>
		</div>
	</details>
</section>

<style>
	.playback-options {
		margin: 1.1rem 0;
		color: var(--tinta);
	}
	.playback-options-drawer {
		border: 1px solid var(--borde-suave);
		border-radius: var(--radio-md);
		background: var(--superficie-suave);
		overflow: hidden;
	}
	summary {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 0.4rem 0.7rem;
		padding: 0.5rem 0.75rem;
		cursor: pointer;
		list-style: none;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	summary:hover {
		background: var(--tinte);
	}
	.playback-options-title {
		font-size: 0.7rem;
		font-weight: 700;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		color: var(--granate);
		white-space: nowrap;
	}
	.playback-options-pills {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem;
		min-width: 0;
	}
	.pill {
		display: inline-flex;
		align-items: baseline;
		gap: 0.3rem;
		max-width: 100%;
		padding: 0.14rem 0.5rem;
		border: 1px solid var(--borde-tenue);
		border-radius: var(--radio-pill);
		background: var(--superficie);
		color: var(--texto-tenue);
		font-size: 0.72rem;
		white-space: nowrap;
	}
	.pill-label {
		font-size: 0.6rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--texto-apagado);
	}
	.playback-options-chevron {
		width: 16px;
		height: 16px;
		margin-left: auto;
		fill: none;
		stroke: var(--texto-apagado);
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
		transition: transform 160ms ease;
	}
	details[open] .playback-options-chevron {
		transform: rotate(180deg);
	}
	.playback-options-body {
		display: grid;
		gap: 0.45rem;
		padding: 0.1rem 0.75rem 0.7rem;
		border-top: 1px solid var(--borde-tenue);
	}
	form {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.6rem;
	}
	label {
		display: grid;
		gap: 0.2rem;
		flex: 1 1 9rem;
		font-size: 0.7rem;
		font-weight: 600;
		letter-spacing: 0.04em;
		color: var(--texto-apagado);
	}
	select {
		min-height: 34px;
		padding: 0.3rem 0.45rem;
		border: 1px solid var(--borde-medio);
		border-radius: var(--radio-sm);
		background: var(--superficie);
		color: var(--tinta);
		font: inherit;
		font-size: 0.82rem;
		font-weight: 400;
	}
	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
	.noscript-save {
		min-height: 34px;
		padding: 0.3rem 0.6rem;
		border: 1px solid var(--borde-medio);
		border-radius: var(--radio-sm);
		background: var(--boton-fondo);
		color: var(--boton-texto);
		font: inherit;
		cursor: pointer;
	}
	.reset-form {
		justify-content: flex-end;
	}
	.text-link {
		min-height: 30px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--granate);
		font: inherit;
		font-size: 0.74rem;
		text-decoration: underline;
		cursor: pointer;
	}
	@media (max-width: 620px) {
		.pill {
			font-size: 0.68rem;
		}
		label {
			flex-basis: 100%;
		}
	}
</style>
