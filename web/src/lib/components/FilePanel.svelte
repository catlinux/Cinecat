<script lang="ts">
	import type { FileInfoResult, PlaybackSubtitle } from '$lib/api';
	import {
		formatAudioChannels,
		formatBitrate,
		formatBytes,
		formatDateTime,
		formatDurationSeconds,
		formatFps,
		formatLanguage,
		formatResolution,
		formatSampleRate
	} from '$lib/media';

	let {
		result,
		itemId = null,
		isAdmin = false,
		uploadedSubtitles = [],
		subtitleMessage = null,
		subtitleSuccess = false
	}: {
		result: FileInfoResult | Promise<FileInfoResult>;
		itemId?: number | null;
		isAdmin?: boolean;
		uploadedSubtitles?: PlaybackSubtitle[] | Promise<PlaybackSubtitle[]> | null;
		subtitleMessage?: string | null;
		subtitleSuccess?: boolean;
	} = $props();

	let selectedFileName = $state('');

	function subtitleLabel(track: PlaybackSubtitle): string {
		const parts = [formatLanguage(track.language) || 'Sin idioma'];
		if (track.title.trim()) {
			parts.push(track.title);
		}
		return parts.join(' · ');
	}

	function summaryLine(value: FileInfoResult): string {
		if (!value.data) {
			return '';
		}
		const file = value.data;
		return [
			file.file_name,
			file.quality || file.container,
			formatBytes(file.size_bytes),
			formatBitrate(file.bit_rate, true)
		].join(' · ');
	}

	function handleFileChange(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		selectedFileName = input.files?.[0]?.name ?? '';
	}

	const errorMessages = {
		not_found: 'No se encuentra el archivo en el servidor',
		unavailable: 'ffprobe no está disponible en el servidor',
		failed: 'No se pudo analizar el archivo'
	} as const;
</script>

{#snippet uploadedList(list: PlaybackSubtitle[])}
	<div class="file-uploaded-subtitles">
		<h4>Subidos</h4>
		{#if subtitleMessage}
			<p class={subtitleSuccess ? 'success' : 'error'} role={subtitleSuccess ? 'status' : 'alert'}>
				{subtitleMessage}
			</p>
		{/if}
		{#if list.length === 0}
			<p class="admin-note">No hay subtítulos subidos.</p>
		{:else}
			<ul class="file-uploaded-list">
				{#each list as track (track.id)}
					<li>
						<span>{subtitleLabel(track)}</span>
						<code>{track.id}</code>
						<form method="POST" action="?/subtitleDelete">
							<input type="hidden" name="subtitle_id" value={track.id} />
							<button type="submit" class="text-link">Eliminar</button>
						</form>
					</li>
				{/each}
			</ul>
		{/if}
		<form
			method="POST"
			action="?/subtitleUpload"
			enctype="multipart/form-data"
			class="subtitle-upload-form"
		>
			<label class="subtitle-file-picker">
				<span class="subtitle-file-button">
					<svg
						viewBox="0 0 24 24"
						width="16"
						height="16"
						fill="none"
						stroke="currentColor"
						stroke-width="1.6"
						stroke-linecap="round"
						stroke-linejoin="round"
						aria-hidden="true"
					>
						<path d="M12 16V4" />
						<path d="m7 9 5-5 5 5" />
						<path d="M5 20h14" />
					</svg>
					<span class="subtitle-file-name">
						{selectedFileName || 'Elegir archivo (.srt, .vtt, .ass)…'}
					</span>
				</span>
				<input
					class="visually-hidden"
					type="file"
					name="file"
					accept=".srt,.vtt,.ass"
					required
					onchange={handleFileChange}
				/>
			</label>
			<label class="subtitle-field">
				<span>Idioma</span>
				<input name="language" maxlength="3" placeholder="es" />
			</label>
			<label class="subtitle-field">
				<span>Etiqueta</span>
				<input name="label" placeholder="Castellano" />
			</label>
			<button type="submit" class="button button-secondary">Subir subtítulo</button>
		</form>
	</div>
{/snippet}

{#snippet content(value: FileInfoResult)}
	{#if value.data}
		{@const file = value.data}
		<div class="file-strip">
			{#if file.quality}
				<span class="file-quality">{file.quality}</span>
			{/if}
			<strong class="file-strip-name">{file.file_name}</strong>
			{#if file.path && file.path.trim() !== '' && file.path.trim() !== file.file_name.trim()}
				<code class="file-strip-path">{file.path}</code>
			{/if}
		</div>

		<dl class="file-facts">
			<div class="file-fact">
				<dt>Contenedor</dt>
				<dd>{file.container_long_name || file.container || '—'}</dd>
			</div>
			<div class="file-fact">
				<dt>Tamaño</dt>
				<dd>{formatBytes(file.size_bytes)}</dd>
			</div>
			<div class="file-fact">
				<dt>Duración</dt>
				<dd>{formatDurationSeconds(file.duration_seconds) || '—'}</dd>
			</div>
			<div class="file-fact">
				<dt>Tasa total</dt>
				<dd>{formatBitrate(file.bit_rate, true)}</dd>
			</div>
			<div class="file-fact">
				<dt>Modificado</dt>
				<dd>{formatDateTime(file.modified_at) || '—'}</dd>
			</div>
		</dl>

		<p
			class="file-playback"
			class:file-playback--warning={!file.playback.supported}
			role={file.playback.supported ? undefined : 'status'}
		>
			<span>Reproducción:</span>
			{#if file.playback.hardware && file.playback.method === 'transcode'}
				Recodificación (gráfica)
			{:else}
				{file.playback.description || '—'}
			{/if}
		</p>

		<div class="file-tracks-grid">
			<section class="file-track-card">
				<h3>Vídeo</h3>
				{#if file.video.length > 0}
					<ul class="file-track-list">
						{#each file.video as stream, index (index)}
							{@const resolution = formatResolution(
								stream.width,
								stream.height,
								stream.display_aspect_ratio
							)}
							{@const fps = formatFps(stream.frame_rate)}
							{@const videoRate = formatBitrate(stream.bit_rate)}
							<li class="file-track">
								<div class="file-track-head">
									<span class="file-track-codec" title={stream.codec_long_name || undefined}>
										{stream.codec || '—'}
									</span>
									{#if stream.profile || stream.bit_depth > 0}
										<span class="file-track-detail">
											{stream.profile}{#if stream.profile && stream.bit_depth > 0} · {/if}{#if stream.bit_depth > 0}{stream.bit_depth} bits{/if}
										</span>
									{/if}
								</div>
								<div class="file-track-chips">
									{#if resolution && resolution !== '—'}
										<span class="file-chip">{resolution}</span>
									{/if}
									{#if fps !== '—'}
										<span class="file-chip">{fps} fps</span>
									{/if}
									{#if stream.hdr}
										<span class="file-chip">{stream.hdr}</span>
									{/if}
									{#if videoRate !== '—'}
										<span class="file-chip">{videoRate}</span>
									{/if}
								</div>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="admin-note">Sin pistas de vídeo.</p>
				{/if}
			</section>

			<section class="file-track-card">
				<h3>Audio</h3>
				{#if file.audio.length > 0}
					<ul class="file-track-list">
						{#each file.audio as stream, index (index)}
							{@const channels = formatAudioChannels(stream.channels, stream.channel_layout)}
							{@const sampleRate = formatSampleRate(stream.sample_rate)}
							{@const audioRate = formatBitrate(stream.bit_rate)}
							<li class="file-track">
								<div class="file-track-head">
									<span class="file-track-codec" title={stream.codec_long_name || undefined}>
										{stream.codec || '—'}
									</span>
									<span class="file-track-detail">
										{formatLanguage(stream.language) || 'Sin idioma'}
									</span>
									{#if stream.default}
										<span class="file-tag">Por defecto</span>
									{/if}
								</div>
								<div class="file-track-chips">
									{#if channels}
										<span class="file-chip">{channels}</span>
									{/if}
									{#if sampleRate !== '—'}
										<span class="file-chip">{sampleRate}</span>
									{/if}
									{#if audioRate !== '—'}
										<span class="file-chip">{audioRate}</span>
									{/if}
								</div>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="admin-note">Sin pistas de audio.</p>
				{/if}
			</section>

			<section class="file-track-card">
				<h3>Subtítulos</h3>
				{#if file.subtitles.length > 0}
					<ul class="file-subtitle-list">
						{#each file.subtitles as stream, index (index)}
							<li class="file-subtitle-pill">
								<span class="file-subtitle-language">
									{formatLanguage(stream.language) || 'Sin idioma'}
								</span>
								<span class="file-subtitle-codec">{stream.codec || '—'}</span>
								{#if stream.forced}
									<span class="file-tag">forzado</span>
								{/if}
								{#if stream.default}
									<span class="file-tag">por defecto</span>
								{/if}
								{#if !stream.text}
									<span class="file-tag">imagen</span>
								{/if}
							</li>
						{/each}
					</ul>
				{:else}
					<p class="admin-note">Sin subtítulos incrustados</p>
				{/if}
			</section>
		</div>

		{#if isAdmin && itemId !== null}
			<div class="file-subtitle-admin">
				{#if uploadedSubtitles instanceof Promise}
					{#await uploadedSubtitles}
						<p class="admin-note" role="status">Cargando subtítulos subidos…</p>
					{:then list}
						{@render uploadedList(list)}
					{:catch}
						<p class="error" role="alert">No se pudieron cargar los subtítulos subidos.</p>
					{/await}
				{:else}
					{@render uploadedList(uploadedSubtitles ?? [])}
				{/if}
			</div>
		{/if}
	{:else}
		<p class="error file-panel-error" role="alert">
			{errorMessages[value.error ?? 'failed']}
		</p>
	{/if}
{/snippet}

<details class="admin-card file-panel" open={Boolean(subtitleMessage)}>
	<summary class="file-panel-summary">
		<span class="file-panel-heading">
			<span class="file-panel-icon" aria-hidden="true">
				<svg
					viewBox="0 0 24 24"
					width="18"
					height="18"
					fill="none"
					stroke="currentColor"
					stroke-width="1.6"
					stroke-linecap="round"
					stroke-linejoin="round"
				>
					<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" />
					<path d="M14 3v5h5" />
				</svg>
			</span>
			<span class="file-panel-title">
				Archivo y subtítulos
				{#if result instanceof Promise}
					{#await result}
						<span class="file-panel-subtitle">Analizando el archivo…</span>
					{:then value}
						{@const summary = summaryLine(value)}
						{#if summary}
							<span class="file-panel-subtitle">{summary}</span>
						{/if}
					{:catch}
						<span class="file-panel-subtitle">No se pudo analizar el archivo</span>
					{/await}
				{:else}
					{@const summary = summaryLine(result)}
					{#if summary}
						<span class="file-panel-subtitle">{summary}</span>
					{/if}
				{/if}
			</span>
		</span>
		<span class="file-panel-toggle">
			Detalles
			<svg
				class="file-panel-chevron"
				viewBox="0 0 24 24"
				width="16"
				height="16"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
				aria-hidden="true"
			>
				<path d="m6 9 6 6 6-6" />
			</svg>
		</span>
	</summary>

	<div class="file-panel-body">
		{#if result instanceof Promise}
			{#await result}
				<p class="admin-note" role="status">Analizando el archivo…</p>
			{:then value}
				{@render content(value)}
			{:catch}
				<p class="error file-panel-error" role="alert">No se pudo analizar el archivo</p>
			{/await}
		{:else}
			{@render content(result)}
		{/if}
	</div>
</details>

<style>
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
