package playback

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// hlsStartupTimeout acota lo que espera prepare() a que aparezca la playlist
	// de FFmpeg cuando no se pudo generar la VOD propia.
	hlsStartupTimeout = 20 * time.Second
	// hlsSegmentPoll es el intervalo de comprobación de segmentos: 150 ms da
	// una latencia baja sin convertir la espera en un bucle de CPU.
	hlsSegmentPoll = 150 * time.Millisecond
	// hlsSegmentWaitTimeout limita la espera de un segmento concreto. Como un
	// salto relanza FFmpeg en el segmento pedido, nunca debería acercarse a
	// este límite salvo con un vídeo muy pesado.
	hlsSegmentWaitTimeout = 2 * time.Minute
	// hlsSegmentSeconds es el hls_time que se pide a FFmpeg y el tamaño de los
	// segmentos que Cinecat lista en su playlist VOD.
	hlsSegmentSeconds = 6
	// hlsProcessTimeout es el límite total de cada proceso FFmpeg.
	hlsProcessTimeout = 4 * time.Hour
	// hlsRestartGap es cuántos segmentos por delante de lo ya generado se
	// espera a FFmpeg antes de relanzarlo en el segmento pedido. Es el mismo
	// criterio que Jellyfin (24 s / duración de segmento).
	hlsRestartGap = 24 / hlsSegmentSeconds
	// hlsRestartMinAge es lo mínimo que debe llevar en marcha un proceso antes
	// de que otra petición lo sustituya. Sin este margen, dos peticiones
	// simultáneas a puntos lejanos se relanzarían FFmpeg la una a la otra en
	// cada comprobación sin que ninguna llegara a recibir su segmento.
	hlsRestartMinAge = 3 * time.Second
	// hlsTimestampOffsetSeconds se suma a las marcas de tiempo de salida de
	// todos los procesos. Sin él, el proceso que empieza en 0 tiene DTS
	// negativos por los B-frames y FFmpeg lo desplaza unos fotogramas, así que
	// sus segmentos no encajarían con los de un proceso relanzado más adelante.
	// Con el desplazamiento, el segmento N empieza siempre en el mismo instante
	// sea cual sea el proceso que lo generó (comprobado con FFmpeg 5.1).
	hlsTimestampOffsetSeconds = 10
	// hlsRunIdleTimeout es el tiempo sin peticiones tras el cual se para un
	// proceso FFmpeg abandonado.
	hlsRunIdleTimeout = 90 * time.Second
	// hlsMaxAheadSegments limita cuánto puede adelantarse FFmpeg al último
	// segmento pedido: 20 × 6 s ≈ 2 minutos.
	hlsMaxAheadSegments = 20
	// hlsMonitorInterval es la frecuencia con la que se revisan los procesos.
	hlsMonitorInterval = 2 * time.Second
	// hlsMaxCopyProcesses es el límite propio de procesos de copia. No compiten
	// con playback.max_transcodes porque apenas consumen CPU.
	hlsMaxCopyProcesses = 6
)

// ffmpegPlaylistFile es la playlist interna de cada proceso FFmpeg. Solo lista
// los segmentos ya terminados por ese proceso, así que es la referencia para
// saber si un segmento está completo. Se sirve al cliente solo como fallback
// si no se pudo calcular la duración del vídeo.
const ffmpegPlaylistFile = "ffmpeg.m3u8"

// Errores del flujo progresivo.
var (
	ErrHLSStartupTimeout = errors.New("playback: ffmpeg no generó la playlist HLS a tiempo")
	ErrHLSSegmentTimeout = errors.New("playback: el segmento HLS no apareció a tiempo")
	// ErrDownloadBusy indica que no hay cupo para otra recodificación de
	// descarga; el cliente debe reintentar pasado DownloadRetryAfter.
	ErrDownloadBusy = errors.New("playback: sin cupo para preparar la descarga")
)

// DownloadRetryAfter es lo que se indica al cliente de una descarga que espere
// cuando no hay cupo.
const DownloadRetryAfter = 30 * time.Second

const (
	deinterlaceVideoFilter = `yadif=mode=0:parity=-1:deint=1`
	hdrToSDRVideoFilter    = `zscale=t=linear:npl=100,format=gbrpf32le,zscale=p=bt709,tonemap=tonemap=hable:desat=0,zscale=t=bt709:m=bt709:r=tv,format=yuv420p`
	hdrFilterProbeTimeout  = 10 * time.Second
)

// probeHDRFilters comprueba con `ffmpeg -filters` que estén zscale y tonemap.
func probeHDRFilters(ctx context.Context) (bool, error) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, hdrFilterProbeTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-filters").Output()
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return false, err
	}
	return filterListHas(output, "zscale") && filterListHas(output, "tonemap"), nil
}

func filterListHas(output []byte, name string) bool {
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == name {
			return true
		}
	}
	return false
}

// hdrFiltersAvailable cachea la comprobación una sola vez por proceso. Si
// faltan los filtros se avisa también una sola vez.
func (s *Service) hdrFiltersAvailable(ctx context.Context) bool {
	if s == nil {
		return false
	}
	s.hdrFiltersOnce.Do(func() {
		probe := s.hdrFilterProbe
		if probe == nil {
			probe = probeHDRFilters
		}
		ok, err := probe(ctx)
		if err != nil {
			log.Printf("playback: no se pudieron comprobar los filtros HDR de FFmpeg: %v; se recodifica sin mapeo a SDR", err)
			return
		}
		if !ok {
			log.Printf("playback: FFmpeg no tiene zscale y tonemap; se recodifica el HDR sin mapeo a SDR")
			return
		}
		s.hdrFiltersOK = true
	})
	return s.hdrFiltersOK
}

func videoNeedsDeinterlace(video *VideoStream) bool {
	if video == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(video.FieldOrder)) {
	case "tt", "bb", "tb", "bt":
		return true
	default:
		return false
	}
}

func videoIsHDR(video *VideoStream) bool {
	if video == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(video.ColorTransfer)) {
	case "smpte2084", "arib-std-b67":
		return true
	default:
		return false
	}
}

func videoPreFilters(video *VideoStream, hdrFilters bool) []string {
	filters := make([]string, 0, 2)
	if videoNeedsDeinterlace(video) {
		filters = append(filters, deinterlaceVideoFilter)
	}
	if hdrFilters && videoIsHDR(video) {
		filters = append(filters, hdrToSDRVideoFilter)
	}
	return filters
}

func scaleVideoFilter(settings TranscodeSettings) string {
	return fmt.Sprintf(`scale=-2:trunc(min(%d\,ih)/2)*2`, settings.MaxHeight)
}

func transcodeVideoFilter(settings TranscodeSettings, video *VideoStream, hdrFilters bool) string {
	filters := videoPreFilters(video, hdrFilters)
	filters = append(filters, scaleVideoFilter(settings))
	return strings.Join(filters, ",")
}

func burnInVideoFilter(settings TranscodeSettings, video *VideoStream, hdrFilters bool) string {
	index := settings.BurnSubtitle - 1
	pre := strings.Join(videoPreFilters(video, hdrFilters), ",")
	scale := scaleVideoFilter(settings)
	if pre == "" {
		return fmt.Sprintf("[0:V:0][0:s:%d]overlay[v];[v]%s[vout]", index, scale)
	}
	return fmt.Sprintf("[0:V:0]%s[b];[b][0:s:%d]overlay[v];[v]%s[vout]", pre, index, scale)
}

func transcodeAudioArgs(settings TranscodeSettings) []string {
	if settings.AudioCopy {
		return []string{"-c:a", "copy"}
	}
	if settings.AudioChannels == 6 {
		// Las apps con mch reciben AAC 5.1; el layout explícito evita que un
		// origen 5.1(side) haga fallar al codificador.
		return []string{
			"-c:a", "aac",
			"-ac", "6",
			"-b:a", "384k",
			"-channel_layout", "5.1",
		}
	}
	return []string{
		"-c:a", "aac",
		"-ac", "2",
		"-b:a", "160k",
	}
}

// hlsTranscodeArgs construye los argumentos de FFmpeg para generar HLS desde
// el segmento startSegment. Cada argumento va en su propio elemento de la
// lista: el nombre del archivo nunca se interpola en una cadena de comando.
//
// Se recodifica siempre: la biblioteca real es casi toda DivX/MPEG-4 con audio
// AC-3 o MP3 que ningún navegador reproduce por MSE, y en SD libx264 veryfast
// va a unas 20 veces tiempo real en el servidor. El audio se baja a AAC
// estéreo porque el AAC 5.1 no lo aceptan los reproductores del navegador
// (vídeos con AC-3 5.1 se quedaban cargando). Los segmentos son MPEG-TS y no
// fMP4 porque cada uno lleva sus marcas de tiempo absolutas: al relanzar FFmpeg
// en mitad del vídeo no hay que regenerar ningún init ni recalcular tfdt.
func hlsTranscodeArgs(inputPath string, startSegment int, transcode ...TranscodeSettings) []string {
	settings := defaultTranscodeSettings()
	if len(transcode) > 0 {
		settings = transcode[0]
	}
	return hlsTranscodeArgsWithVideo(inputPath, startSegment, settings, nil, false)
}

// hlsTranscodeArgsWithVideo añade, solo al recodificar, el desentrelazado y
// el mapeo HDR a SDR antes del escalado final. Si hay que quemar un subtítulo
// de imagen, el overlay va entre esos filtros y el escalado.
func hlsTranscodeArgsWithVideo(
	inputPath string,
	startSegment int,
	settings TranscodeSettings,
	video *VideoStream,
	hdrFilters bool,
) []string {
	settings = normalizeTranscodeSettings(settings)
	startSeconds := startSegment * hlsSegmentSeconds
	args := []string{
		"-hide_banner",
		"-loglevel", "error",
		"-nostdin",
		"-y",
	}
	if startSeconds > 0 {
		args = append(args, "-ss", strconv.Itoa(startSeconds))
	}
	args = append(args, "-i", inputPath)
	if settings.BurnSubtitle > 0 {
		args = append(args,
			"-filter_complex", burnInVideoFilter(settings, video, hdrFilters),
			"-map", "[vout]",
		)
	} else {
		// V mayúscula excluye las carátulas incrustadas como flujo de vídeo.
		args = append(args, "-map", "0:V:0")
	}
	args = append(args, "-map", fmt.Sprintf("0:a:%d?", settings.Audio))
	if settings.BurnSubtitle == 0 {
		// libx264 con yuv420p exige dimensiones pares; la altura se limita al
		// máximo configurado y el ancho se calcula manteniendo la proporción.
		// Entrelazado y HDR se corrigen antes del escalado final.
		args = append(args, "-vf", transcodeVideoFilter(settings, video, hdrFilters))
	}
	args = append(args,
		"-c:v", "libx264",
		"-preset", settings.Preset,
		"-crf", strconv.Itoa(settings.CRF),
		"-threads", strconv.Itoa(settings.Threads),
		"-pix_fmt", "yuv420p",
		"-force_key_frames", "expr:gte(t,n_forced*"+strconv.Itoa(hlsSegmentSeconds)+")",
	)
	args = append(args, transcodeAudioArgs(settings)...)
	return append(args,
		"-output_ts_offset", strconv.Itoa(startSeconds+hlsTimestampOffsetSeconds),
		"-f", "hls",
		"-hls_time", strconv.Itoa(hlsSegmentSeconds),
		"-hls_playlist_type", "event",
		// En FFmpeg 5.1 temp_file solo hace atómica la playlist, no los
		// segmentos; por eso un segmento se da por completo cuando aparece en
		// ella.
		"-hls_flags", "temp_file",
		"-hls_segment_type", "mpegts",
		"-start_number", strconv.Itoa(startSegment),
		"-hls_segment_filename", "segment_%05d.ts",
		ffmpegPlaylistFile,
	)
}

// hlsHardwareArgs construye la recodificación VA-API. En la ruta CPU+GPU se
// decodifica y se escala en la CPU y solo se codifica en la gráfica; en la
// ruta completa la gráfica decodifica y codifica, sin filtro de escala.
func hlsHardwareArgs(inputPath string, startSegment int, settings TranscodeSettings, fullGPU bool, device string) []string {
	return hlsHardwareArgsWithVideo(inputPath, startSegment, settings, fullGPU, device, nil, false)
}

// hlsHardwareArgsWithVideo aplica los mismos filtros de CPU antes de subir el
// fotograma a la gráfica en la ruta CPU+GPU. La ruta GPU completa no filtra.
func hlsHardwareArgsWithVideo(
	inputPath string,
	startSegment int,
	settings TranscodeSettings,
	fullGPU bool,
	device string,
	video *VideoStream,
	hdrFilters bool,
) []string {
	settings = normalizeTranscodeSettings(settings)
	startSeconds := startSegment * hlsSegmentSeconds
	args := []string{
		"-hide_banner",
		"-loglevel", "error",
		"-nostdin",
		"-y",
	}
	if fullGPU {
		args = append(args,
			"-hwaccel", "vaapi",
			"-hwaccel_device", device,
			"-hwaccel_output_format", "vaapi",
		)
	} else {
		args = append(args, "-vaapi_device", device)
	}
	if startSeconds > 0 {
		args = append(args, "-ss", strconv.Itoa(startSeconds))
	}
	args = append(args,
		"-i", inputPath,
		"-map", "0:V:0",
		"-map", fmt.Sprintf("0:a:%d?", settings.Audio),
	)
	if !fullGPU {
		args = append(args,
			"-vf", transcodeVideoFilter(settings, video, hdrFilters)+",format=nv12,hwupload",
		)
	}
	args = append(args,
		"-c:v", "h264_vaapi",
		"-qp", strconv.Itoa(settings.CRF+2),
		"-g", "250",
		"-force_key_frames", "expr:gte(t,n_forced*"+strconv.Itoa(hlsSegmentSeconds)+")",
	)
	args = append(args, transcodeAudioArgs(settings)...)
	return append(args,
		"-output_ts_offset", strconv.Itoa(startSeconds+hlsTimestampOffsetSeconds),
		"-f", "hls",
		"-hls_time", strconv.Itoa(hlsSegmentSeconds),
		"-hls_playlist_type", "event",
		"-hls_flags", "temp_file",
		"-hls_segment_type", "mpegts",
		"-start_number", strconv.Itoa(startSegment),
		"-hls_segment_filename", "segment_%05d.ts",
		ffmpegPlaylistFile,
	)
}

// hlsCopyArgs construye los argumentos de FFmpeg para copiar el vídeo y
// reempaquetarlo en segmentos MPEG-TS. Los cortes son los fotogramas clave
// reales: -copyts conserva las marcas absolutas y -segment_times las recibe ya
// desplazadas por -output_ts_offset. -ss se adelanta 0,2 s para que FFmpeg no
// caiga en la clave anterior por el ajuste de los fotogramas B.
func hlsCopyArgs(inputPath string, startSegment int, bounds []float64, settings TranscodeSettings) []string {
	settings = normalizeTranscodeSettings(settings)
	args := []string{
		"-hide_banner",
		"-loglevel", "error",
		"-nostdin",
		"-y",
		"-copyts",
	}
	if startSegment > 0 && startSegment < len(bounds) {
		args = append(args, "-ss", fmt.Sprintf("%.6f", bounds[startSegment]+0.2))
	}
	args = append(args,
		"-i", inputPath,
		"-map", "0:V:0",
		"-map", fmt.Sprintf("0:a:%d?", settings.Audio),
		"-c:v", "copy",
	)
	args = append(args, transcodeAudioArgs(settings)...)
	args = append(args,
		"-output_ts_offset", strconv.Itoa(hlsTimestampOffsetSeconds),
		"-f", "segment",
		"-segment_format", "mpegts",
	)
	if times := copySegmentTimes(bounds, startSegment); len(times) > 0 {
		args = append(args, "-segment_times", strings.Join(times, ","))
	}
	return append(args,
		"-segment_time_delta", "0.05",
		"-segment_start_number", strconv.Itoa(startSegment),
		"-segment_list", ffmpegPlaylistFile,
		"-segment_list_type", "m3u8",
		"segment_%05d.ts",
	)
}

func copySegmentTimes(bounds []float64, startSegment int) []string {
	if startSegment < 0 || startSegment+1 >= len(bounds) {
		return nil
	}
	times := make([]string, 0, len(bounds)-startSegment-1)
	for _, bound := range bounds[startSegment+1:] {
		times = append(times, fmt.Sprintf("%.6f", bound+float64(hlsTimestampOffsetSeconds)))
	}
	return times
}

// ServeDirect sirve el archivo tal cual con http.ServeContent, que admite
// peticiones con Range.
func ServeDirect(w http.ResponseWriter, r *http.Request, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFileNotFound, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFileNotFound, err)
	}
	if info.IsDir() {
		return ErrFileNotFound
	}

	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	return nil
}

// ServeHLSFile prepara la entrada HLS si hace falta y sirve la playlist (con
// las URLs de los segmentos firmadas) o uno de sus segmentos.
func (s *Service) ServeHLSFile(w http.ResponseWriter, r *http.Request, itemID int64, inputPath, name, exp, sig string, selections ...StreamSelection) error {
	if !ValidHLSName(name) {
		return ErrFileNotFound
	}

	entry, err := s.prepare(r.Context(), itemID, inputPath, selections...)
	if err != nil {
		return err
	}

	mode := "transcode"
	if entry.mode == hlsModeCopy {
		mode = "copy"
	}
	query := signedQuery(exp, sig, "m", mode)
	if len(selections) > 0 {
		quality := selections[0].Quality
		if quality == "" {
			quality = "auto"
		}
		audio := selections[0].Audio
		if audio < 0 {
			audio = 0
		}
		extra := []string{
			"audio", strconv.Itoa(audio),
			"q", quality,
			"m", mode,
		}
		if selections[0].Caps != "" {
			extra = append(extra, "caps", selections[0].Caps)
		}
		if selections[0].BurnSubtitle > 0 {
			extra = append(extra, "burnsub", strconv.Itoa(selections[0].BurnSubtitle-1))
		}
		if selections[0].Download {
			extra = append(extra, "dl", "1")
		}
		query = signedQuery(exp, sig, extra...)
	}

	if name == "playlist.m3u8" {
		data, err := os.ReadFile(filepath.Join(entry.dir, entry.playlistFile))
		if err != nil {
			return fmt.Errorf("%w: %v", ErrFileNotFound, err)
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(signPlaylist(data, query)); err != nil {
			return fmt.Errorf("playback: escribir la playlist: %w", err)
		}
		return nil
	}

	index, ok := segmentIndex(name)
	if !ok {
		return ErrFileNotFound
	}
	download := len(selections) > 0 && selections[0].Download
	if err := s.waitForSegmentAs(r.Context(), entry, index, download); err != nil {
		return err
	}

	file, err := os.Open(filepath.Join(entry.dir, name))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFileNotFound, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFileNotFound, err)
	}
	if info.IsDir() {
		return ErrFileNotFound
	}
	w.Header().Set("Content-Type", "video/mp2t")
	http.ServeContent(w, r, name, info.ModTime(), file)
	return nil
}

// prepare crea la entrada HLS del ítem. Si se conoce la duración, escribe una
// playlist VOD completa y no arranca FFmpeg: lo hará la primera petición de
// segmento, en el punto que pida. Si no, arranca FFmpeg desde el principio y
// espera a su playlist, que se sirve tal cual (sin posibilidad de saltos
// lejanos rápidos).
func (s *Service) prepare(ctx context.Context, itemID int64, inputPath string, selections ...StreamSelection) (*hlsEntry, error) {
	selection := StreamSelection{}
	if len(selections) > 0 {
		selection = selections[0]
		if selection.Quality == "" {
			selection.Quality = "auto"
		}
	}
	transcode := s.currentTranscodeSettings()
	if selection.MaxHeight > 0 {
		transcode.MaxHeight = selection.MaxHeight
	}
	caps := ParseCapabilities(selection.Caps)
	transcode.Audio = selection.Audio
	transcode.AudioChannels = AudioChannelsFor(caps, selection.Info, selection.Audio)
	transcode.AudioCopy = AudioCopyFor(caps, selection.Info, selection.Audio)
	transcode.BurnSubtitle = selection.BurnSubtitle

	absInput, err := filepath.Abs(inputPath)
	if err != nil {
		return nil, fmt.Errorf("playback: ruta de entrada no válida: %w", err)
	}

	s.mu.Lock()
	s.cleanupLocked()
	s.mu.Unlock()

	baseStream := streamKey(transcode, selection.Quality)
	stream := baseStream
	mode := hlsModeTranscode
	var copyBounds []float64
	var copyDurations []time.Duration

	if selection.BurnSubtitle == 0 && (selection.Copy || selection.ForceCopy) && !selection.ForceTranscode {
		if copyExtensionBlocked(absInput) {
			if selection.ForceCopy {
				return nil, ErrFileNotFound
			}
		} else if s.copyDisabledLocked(absInput) {
			if selection.ForceCopy {
				return nil, ErrFileNotFound
			}
		} else {
			copyStream := baseStream + "-copy"
			copyKey := hlsEntryKey{itemID: itemID, transcode: copyStream}
			if entry, handled, err := s.reuseEntry(ctx, copyKey); handled {
				return entry, err
			}
			if bounds, durations, ok := s.copyPlan(ctx, absInput, selection.Duration); ok {
				mode = hlsModeCopy
				stream = copyStream
				copyBounds = bounds
				copyDurations = durations
			} else if selection.ForceCopy {
				// Un segmento con m=copy no puede cambiar a recodificación:
				// sus marcas no coincidirían con la playlist que lo pidió.
				return nil, ErrFileNotFound
			}
		}
	}

	var video *VideoStream
	if selection.Info != nil && len(selection.Info.Video) > 0 {
		first := selection.Info.Video[0]
		video = &first
	}
	hdrFilters := false
	if mode != hlsModeCopy && videoIsHDR(video) {
		hdrFilters = s.hdrFiltersAvailable(s.procCtx)
	}

	hardware := false
	hardwareFull := false
	hardwareDevice := ""
	if mode != hlsModeCopy && selection.BurnSubtitle == 0 &&
		transcode.Hardware && !s.hardwareDisabledLocked(absInput) && s.hardwareReady() {
		hardware = true
		hardwareDevice = hardwareDevicePath()
		hardwareFull = hardwareFullRoute(selection.Info, transcode.MaxHeight)
		if hardwareFull && (videoNeedsDeinterlace(video) || (videoIsHDR(video) && hdrFilters)) {
			// La ruta GPU completa no tiene filtros de CPU; para desentrelazar o
			// convertir HDR se usa CPU+GPU, que sí puede aplicarlos.
			hardwareFull = false
		}
		stream = baseStream + "-hw"
	}
	if mode != hlsModeCopy {
		if videoNeedsDeinterlace(video) {
			stream += "-di"
		}
		if videoIsHDR(video) && hdrFilters {
			stream += "-hdr"
		}
	}

	key := hlsEntryKey{itemID: itemID, transcode: stream}
	if entry, handled, err := s.reuseEntry(ctx, key); handled {
		return entry, err
	}
	if err := s.ffmpegAvailable(); err != nil {
		return nil, err
	}

	var durations []time.Duration
	if mode != hlsModeCopy {
		// ffprobe puede tardar minutos con un archivo grande: se consulta sin
		// retener Service.mu, igual que las comprobaciones de HDR y hardware.
		if probed, err := s.playlistDurations(ctx, absInput); err == nil {
			durations = probed
		}
	}

	for {
		s.mu.Lock()
		if _, ok := s.entries[key]; ok {
			s.mu.Unlock()
			// Otra petición creó la entrada mientras se ejecutaban ffprobe y las
			// comprobaciones fuera del mutex: se reutiliza en vez de duplicar el
			// directorio ni pisar un proceso activo.
			if entry, handled, err := s.reuseEntry(ctx, key); handled {
				return entry, err
			}
			continue
		}

		dir := filepath.Join(s.workDir, fmt.Sprintf("item-%d-%s", itemID, stream))
		if err := os.RemoveAll(dir); err != nil {
			s.mu.Unlock()
			return nil, fmt.Errorf("playback: limpiar el HLS anterior: %w", err)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			s.mu.Unlock()
			return nil, fmt.Errorf("playback: crear el directorio HLS: %w", err)
		}

		now := s.now()
		entry := &hlsEntry{
			itemID:           itemID,
			dir:              dir,
			inputPath:        absInput,
			lastUsed:         now,
			lastRequest:      now,
			playlistFile:     ffmpegPlaylistFile,
			transcode:        transcode,
			video:            video,
			hdrFilters:       hdrFilters,
			mode:             mode,
			copyBounds:       copyBounds,
			hardware:         hardware,
			hardwareFull:     hardwareFull,
			hardwareDevice:   hardwareDevice,
			highestRequested: -1,
		}

		if mode == hlsModeCopy {
			if err := writeVODPlaylist(filepath.Join(dir, "playlist.m3u8"), copyDurations); err != nil {
				_ = os.RemoveAll(dir)
				s.mu.Unlock()
				return nil, fmt.Errorf("playback: escribir la playlist VOD de copia: %w", err)
			}
			entry.playlistFile = "playlist.m3u8"
			entry.segments = len(copyDurations)
			s.entries[key] = entry
			s.mu.Unlock()
			return entry, nil
		}

		if durations != nil {
			if err := writeVODPlaylist(filepath.Join(dir, "playlist.m3u8"), durations); err != nil {
				_ = os.RemoveAll(dir)
				s.mu.Unlock()
				return nil, fmt.Errorf("playback: escribir la playlist VOD: %w", err)
			}
			entry.playlistFile = "playlist.m3u8"
			entry.segments = len(durations)
			s.entries[key] = entry
			s.mu.Unlock()
			return entry, nil
		}

		entry.requestDownload = selection.Download
		if err := s.startRunLocked(entry, 0); err != nil {
			_ = os.RemoveAll(dir)
			s.mu.Unlock()
			return nil, err
		}
		run := entry.run
		s.entries[key] = entry
		s.mu.Unlock()

		if err := s.waitForPlaylist(ctx, entry.dir, entry.playlistFile, run); err != nil {
			if ctx.Err() != nil {
				// El cliente se fue, pero el proceso sigue y otra petición podrá
				// reutilizarlo.
				return nil, ctx.Err()
			}
			s.mu.Lock()
			s.removeEntryLocked(key, entry)
			s.mu.Unlock()
			return nil, err
		}
		return entry, nil
	}
}

// reuseEntry reutiliza una entrada ya preparada. handled indica que la entrada
// existía; si se descartó porque su proceso terminó sin playlist y no hubo
// error, el llamador debe crear una nueva. La espera de la playlist se hace sin
// Service.mu para no bloquear a los demás flujos HLS.
func (s *Service) reuseEntry(ctx context.Context, key hlsEntryKey) (*hlsEntry, bool, error) {
	s.mu.Lock()
	entry, ok := s.entries[key]
	if !ok {
		s.mu.Unlock()
		return nil, false, nil
	}
	now := s.now()
	entry.lastUsed = now
	entry.lastRequest = now
	if s.playlistExists(entry) {
		s.mu.Unlock()
		return entry, true, nil
	}
	run := entry.run
	if run == nil || run.finished() {
		s.removeEntryLocked(key, entry)
		var runErr error
		if run != nil {
			runErr = run.err
		}
		s.mu.Unlock()
		if runErr != nil {
			return nil, true, runErr
		}
		return nil, false, nil
	}
	s.mu.Unlock()

	if err := s.waitForPlaylist(ctx, entry.dir, entry.playlistFile, run); err != nil {
		if errors.Is(err, ErrHLSStartupTimeout) {
			s.mu.Lock()
			if s.entries[key] == entry {
				s.removeEntryLocked(key, entry)
			}
			s.mu.Unlock()
		}
		return nil, true, err
	}
	return entry, true, nil
}

// copyPlan obtiene los límites y las duraciones reales de la copia. Si falta el
// índice o la duración, Lookup ya deja el cálculo encolado y la llamada usa
// recodificación. Puede ejecutar ffprobe, así que se llama sin Service.mu.
func (s *Service) copyPlan(ctx context.Context, path string, knownDuration time.Duration) ([]float64, []time.Duration, bool) {
	if s.keyframes == nil {
		return nil, nil, false
	}
	index, err := s.keyframes.Lookup(path)
	if err != nil || index == nil || len(index.Keyframes) == 0 {
		return nil, nil, false
	}
	duration := knownDuration
	if duration <= 0 {
		if s.prober == nil {
			return nil, nil, false
		}
		duration, err = s.prober.VideoDuration(ctx, path)
		if err != nil || duration <= 0 {
			return nil, nil, false
		}
	}
	bounds := SegmentBoundaries(index.Keyframes, duration.Seconds())
	seconds := BoundaryDurations(bounds, duration.Seconds())
	if len(bounds) == 0 || len(bounds) != len(seconds) {
		return nil, nil, false
	}
	durations := make([]time.Duration, len(seconds))
	for i, value := range seconds {
		durations[i] = time.Duration(value * float64(time.Second))
	}
	return bounds, durations, true
}

func (s *Service) markCopyDisabled(path string) {
	key := copyFileKey(path)
	s.copyMu.Lock()
	if s.copyDisabled == nil {
		s.copyDisabled = make(map[string]bool)
	}
	s.copyDisabled[key] = true
	s.copyMu.Unlock()
}

func (s *Service) copyDisabledLocked(path string) bool {
	s.copyMu.Lock()
	disabled := s.copyDisabled[copyFileKey(path)]
	s.copyMu.Unlock()
	return disabled
}

func copyFileKey(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return absolute
	}
	return fmt.Sprintf("%s\x00%d\x00%d", absolute, info.Size(), info.ModTime().UnixNano())
}

// transcodeKey identifica los parámetros de calidad en la caché y en el
// nombre del directorio: un cambio de ajustes no mezcla segmentos de otra
// calidad.
func transcodeKey(settings TranscodeSettings) string {
	settings = normalizeTranscodeSettings(settings)
	key := fmt.Sprintf("%d-%d-%s-%d-a%d-c%d",
		settings.MaxHeight, settings.CRF, settings.Preset, settings.Threads,
		settings.Audio, settings.AudioChannels)
	if settings.BurnSubtitle > 0 {
		key += fmt.Sprintf("-b%d", settings.BurnSubtitle)
	}
	if settings.AudioCopy {
		key += "-acopy"
	}
	return key
}

// streamKey añade la calidad textual a la clave de transcodificación para que
// «auto» y una altura equivalente no compartan entrada ni directorio.
func streamKey(settings TranscodeSettings, quality string) string {
	return fmt.Sprintf("%s-q%s", transcodeKey(settings), qualityKey(quality))
}

func qualityKey(quality string) string {
	switch quality {
	case "auto", "original", "480", "720", "1080":
		return quality
	default:
		return ""
	}
}

// startRunLocked detiene el proceso FFmpeg actual de la entrada (si lo hay) y
// lanza otro que genera desde el segmento start.
func (s *Service) startRunLocked(entry *hlsEntry, start int) error {
	if err := s.ffmpegAvailable(); err != nil {
		return err
	}
	if old := entry.run; old != nil {
		old.cancel()
		<-old.done
		s.recountLiveTranscodesLocked()
		entry.run = nil
		discardSegments(entry.dir, old.start, start)
	}

	if entry.mode == hlsModeCopy {
		s.reserveCopySlotLocked(entry)
	} else if err := s.reserveTranscodeSlotLocked(entry); err != nil {
		return err
	}

	// El proceso vive ligado al contexto del servicio, no al de la petición
	// HTTP que lo arranca, para que no se cancele al terminar esa petición.
	procCtx, cancel := context.WithTimeout(s.procCtx, hlsProcessTimeout)
	args := hlsTranscodeArgsWithVideo(
		entry.inputPath, start, entry.transcode, entry.video, entry.hdrFilters,
	)
	if entry.mode == hlsModeCopy {
		args = hlsCopyArgs(entry.inputPath, start, entry.copyBounds, entry.transcode)
	} else if entry.hardware {
		args = hlsHardwareArgsWithVideo(
			entry.inputPath, start, entry.transcode, entry.hardwareFull,
			entry.hardwareDevice, entry.video, entry.hdrFilters,
		)
	}
	var cmd *exec.Cmd
	if s.command != nil {
		cmd = s.command(procCtx, "ffmpeg", args...)
		if cmd == nil {
			cancel()
			if entry.hardware {
				return s.fallbackHardwareLocked(entry, start, "el comando de prueba devolvió nil")
			}
			return fmt.Errorf("%w: comando de prueba vacío", ErrFFmpegFailed)
		}
	} else {
		ffmpeg, err := exec.LookPath("ffmpeg")
		if err != nil {
			cancel()
			return ErrFFmpegNotFound
		}
		cmd = ffmpegCommand(procCtx, ffmpeg, args...)
	}
	cmd.Dir = entry.dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		cancel()
		if entry.hardware {
			return s.fallbackHardwareLocked(entry, start, err.Error())
		}
		return fmt.Errorf("%w: %v", ErrFFmpegFailed, err)
	}

	run := &hlsRun{
		start:       start,
		started:     time.Now(),
		done:        make(chan struct{}),
		cancel:      cancel,
		counted:     entry.mode != hlsModeCopy,
		mode:        entry.mode,
		copyCounted: entry.mode == hlsModeCopy,
		hardware:    entry.hardware,
		download:    entry.requestDownload,
	}
	entry.run = run
	if run.isCopy() {
		s.liveCopies++
	} else {
		s.liveTranscodes++
	}

	go func() {
		err := cmd.Wait()
		// Un proceso detenido por un salto o por el cierre del servicio no es
		// un fallo.
		if err != nil && procCtx.Err() == nil {
			run.err = fmt.Errorf("%w: %v: %s", ErrFFmpegFailed, err, tailString(stderr.String(), 500))
		}
		if run.err != nil && run.isCopy() && !run.interrupted.Load() &&
			!fileNotEmpty(filepath.Join(entry.dir, segmentName(start))) {
			log.Printf("playback: la copia del ítem %d falló antes del segmento %d; se recodificará: %v",
				entry.itemID, start, run.err)
			s.markCopyDisabled(entry.inputPath)
		}
		cancel()
		close(run.done)
		// El canal se cierra antes de pedir el mutex para que quien espera la
		// salida no se bloquee con el contador.
		s.mu.Lock()
		if run.counted {
			run.counted = false
			s.liveTranscodes--
			if s.liveTranscodes < 0 {
				s.liveTranscodes = 0
			}
		}
		if run.copyCounted {
			run.copyCounted = false
			s.liveCopies--
			if s.liveCopies < 0 {
				s.liveCopies = 0
			}
		}
		s.mu.Unlock()
	}()
	return nil
}

// fallbackHardwareLocked deja el archivo marcado y reintenta el mismo
// segmento por software. El error del hardware no llega al cliente si la ruta
// software arranca.
func (s *Service) fallbackHardwareLocked(entry *hlsEntry, start int, reason string) error {
	log.Printf("playback: el hardware falló en el ítem %d (%s); se reintenta por software", entry.itemID, reason)
	s.markHardwareDisabled(entry.inputPath)
	entry.hardware = false
	entry.hardwareFull = false
	return s.startRunLocked(entry, start)
}

// reserveTranscodeSlotLocked deja sitio para un proceso nuevo. Si se alcanzó
// el tope, para el proceso ajeno que lleve más tiempo sin recibir peticiones,
// empezando por los de descarga; la entrada que se está lanzando nunca es la
// víctima. Una petición de descarga no expulsa a nadie: si no hay cupo (tope
// general o un solo proceso de descarga) devuelve ErrDownloadBusy.
func (s *Service) reserveTranscodeSlotLocked(entry *hlsEntry) error {
	s.recountLiveTranscodesLocked()
	limit := s.maxTranscodeLimit()
	if entry.requestDownload {
		if s.liveTranscodes >= limit || s.liveDownloadTranscodesLocked() >= maxDownloadTranscodes {
			return ErrDownloadBusy
		}
		return nil
	}
	for s.liveTranscodes >= limit {
		victim := s.oldestLiveRunLocked(entry, true)
		if victim == nil {
			victim = s.oldestLiveRunLocked(entry, false)
		}
		if victim == nil {
			return nil
		}
		s.stopRunLocked(victim, "límite de concurrencia")
	}
	return nil
}

// liveDownloadTranscodesLocked cuenta las recodificaciones de descarga vivas.
func (s *Service) liveDownloadTranscodesLocked() int {
	count := 0
	for _, entry := range s.entries {
		if run := entry.run; run != nil && !run.finished() && !run.isCopy() && run.download {
			count++
		}
	}
	return count
}

// reserveCopySlotLocked aplica el límite propio de las copias. Los procesos de
// copia no cuentan para playback.max_transcodes.
func (s *Service) reserveCopySlotLocked(entry *hlsEntry) {
	s.recountLiveTranscodesLocked()
	for s.liveCopies >= hlsMaxCopyProcesses {
		victim := s.oldestCopyRunLocked(entry)
		if victim == nil {
			return
		}
		s.stopRunLocked(victim, "límite de procesos de copia")
	}
}

func (s *Service) oldestLiveRunLocked(except *hlsEntry, downloadsOnly bool) *hlsEntry {
	var victim *hlsEntry
	var victimTime time.Time
	for _, candidate := range s.entries {
		if candidate == except || candidate.run == nil || candidate.run.finished() ||
			candidate.run.isCopy() || (downloadsOnly && !candidate.run.download) {
			continue
		}
		requested := candidate.lastRequest
		if requested.IsZero() {
			requested = candidate.lastUsed
		}
		if victim == nil || requested.Before(victimTime) {
			victim = candidate
			victimTime = requested
		}
	}
	return victim
}

func (s *Service) oldestCopyRunLocked(except *hlsEntry) *hlsEntry {
	var victim *hlsEntry
	var victimTime time.Time
	for _, candidate := range s.entries {
		if candidate == except || candidate.run == nil || candidate.run.finished() ||
			!candidate.run.isCopy() {
			continue
		}
		requested := candidate.lastRequest
		if requested.IsZero() {
			requested = candidate.lastUsed
		}
		if victim == nil || requested.Before(victimTime) {
			victim = candidate
			victimTime = requested
		}
	}
	return victim
}

// stopRunLocked para un proceso deliberadamente y conserva sus segmentos para
// que la próxima petición pueda reanudar por el punto que pida el cliente.
func (s *Service) stopRunLocked(entry *hlsEntry, reason string) {
	if entry == nil || entry.run == nil || entry.run.finished() {
		s.recountLiveTranscodesLocked()
		return
	}
	entry.run.interrupted.Store(true)
	entry.run.cancel()
	<-entry.run.done
	s.recountLiveTranscodesLocked()
	log.Printf("playback: detenido ffmpeg del ítem %d por %s", entry.itemID, reason)
}

// recountLiveTranscodesLocked reconcilia el contador con los procesos que
// siguen vivos. Los procesos terminados dejan de sumar aunque su goroutine
// todavía no haya podido tomar el mutex.
func (s *Service) recountLiveTranscodesLocked() {
	transcodes := 0
	copies := 0
	for _, entry := range s.entries {
		run := entry.run
		if run == nil {
			continue
		}
		if run.finished() {
			run.counted = false
			run.copyCounted = false
			continue
		}
		if run.isCopy() {
			copies++
			run.counted = false
			run.copyCounted = true
		} else {
			transcodes++
			run.counted = true
			run.copyCounted = false
		}
	}
	s.liveTranscodes = transcodes
	s.liveCopies = copies
}

// discardSegments se llama con el proceso anterior ya terminado. Borra el
// segmento que dejó a medias (los suyos que no llegaron a su playlist) y todos
// los que el nuevo proceso, que empieza en newStart, va a volver a escribir:
// así cualquier segmento en disco anterior a newStart está completo, y los
// posteriores solo se dan por buenos cuando el nuevo proceso los lista.
func discardSegments(dir string, oldStart, newStart int) {
	last := lastListedSegment(dir)
	matches, _ := filepath.Glob(filepath.Join(dir, "segment_*.ts"))
	for _, match := range matches {
		index, ok := segmentIndex(filepath.Base(match))
		if !ok {
			continue
		}
		if index >= newStart || (index >= oldStart && index > last) {
			_ = os.Remove(match)
		}
	}
	_ = os.Remove(filepath.Join(dir, ffmpegPlaylistFile))
}

// waitForSegment espera a que el segmento esté completo. Si FFmpeg no va a
// llegar pronto a él (salto adelante lejano, o salto atrás a un hueco), lo
// relanza en ese segmento, como hace Jellyfin.
func (s *Service) waitForSegment(ctx context.Context, entry *hlsEntry, index int) error {
	return s.waitForSegmentAs(ctx, entry, index, false)
}

// waitForSegmentAs es waitForSegment indicando si la petición es de descarga,
// lo que decide la prioridad del proceso que haya que arrancar.
func (s *Service) waitForSegmentAs(ctx context.Context, entry *hlsEntry, index int, download bool) error {
	ctx, cancel := context.WithTimeout(ctx, hlsSegmentWaitTimeout)
	defer cancel()
	ticker := time.NewTicker(hlsSegmentPoll)
	defer ticker.Stop()

	for {
		s.mu.Lock()
		now := s.now()
		entry.lastUsed = now
		entry.lastRequest = now
		entry.requestDownload = download
		if !download && entry.run != nil {
			// Alguien está viendo esta entrada: su proceso ya no es de descarga.
			entry.run.download = false
		}
		if index > entry.highestRequested {
			entry.highestRequested = index
		}
		ready, err := s.checkSegmentLocked(entry, index)
		s.mu.Unlock()
		if err != nil {
			return err
		}
		if ready {
			return nil
		}
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("%w: segmento %d", ErrHLSSegmentTimeout, index)
			}
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// checkSegmentLocked indica si el segmento se puede servir ya. Si no, y
// esperar no tiene sentido, relanza FFmpeg en él o devuelve un error.
func (s *Service) checkSegmentLocked(entry *hlsEntry, index int) (bool, error) {
	if entry.removed {
		return false, fmt.Errorf("%w: segmento %d", ErrFileNotFound, index)
	}

	run := entry.run
	exists := fileNotEmpty(filepath.Join(entry.dir, segmentName(index)))
	inRun := run != nil && index >= run.start
	last := -1
	if inRun {
		last = lastListedSegment(entry.dir)
		if last < run.start-1 {
			last = run.start - 1
		}
	}

	if exists && (!inRun || index <= last) {
		return true, nil
	}
	if run != nil && run.hardware && run.finished() && run.err != nil && !run.interrupted.Load() && !exists {
		log.Printf("playback: el hardware falló en el ítem %d antes del segmento %d; se reintenta por software: %v",
			entry.itemID, index, run.err)
		s.markHardwareDisabled(entry.inputPath)
		entry.hardware = false
		entry.hardwareFull = false
		if err := s.startRunLocked(entry, index); err != nil {
			return false, err
		}
		return false, nil
	}

	if inRun {
		if !run.finished() {
			if index <= last+1+hlsRestartGap {
				return false, nil
			}
		} else if !run.interrupted.Load() && (run.start == index || entry.segments == 0) {
			// El proceso empezó justo aquí (o no se puede relanzar) y terminó
			// sin generarlo: relanzarlo otra vez no lo arreglaría. Si lo
			// paramos nosotros por inactividad, adelanto o concurrencia, sí
			// hay que reanudar.
			if run.err != nil {
				return false, run.err
			}
			return false, fmt.Errorf("%w: segmento %d", ErrFileNotFound, index)
		}
	}

	if entry.segments == 0 {
		// Sin playlist VOD propia no hay forma de calcular el final, pero si
		// paramos el proceso podemos relanzarlo en el segmento pedido.
		if run != nil && !run.finished() {
			return false, nil
		}
		if run == nil || !run.interrupted.Load() {
			return false, fmt.Errorf("%w: segmento %d", ErrFileNotFound, index)
		}
	}
	if entry.segments > 0 && index >= entry.segments {
		return false, fmt.Errorf("%w: segmento %d", ErrFileNotFound, index)
	}
	if run != nil && !run.finished() && time.Since(run.started) < hlsRestartMinAge {
		return false, nil
	}
	if err := s.startRunLocked(entry, index); err != nil {
		return false, err
	}
	return false, nil
}

// lastListedSegment devuelve el mayor índice de segmento que lista la playlist
// del proceso FFmpeg actual, o -1 si aún no lista ninguno.
func lastListedSegment(dir string) int {
	file, err := os.Open(filepath.Join(dir, ffmpegPlaylistFile))
	if err != nil {
		return -1
	}
	defer file.Close()

	last := -1
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if index, ok := segmentIndex(strings.TrimSpace(scanner.Text())); ok && index > last {
			last = index
		}
	}
	return last
}

func fileNotEmpty(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

// playlistDurations calcula los segmentos esperados: bloques de
// hlsSegmentSeconds, que es donde FFmpeg fuerza los keyframes al recodificar.
func (s *Service) playlistDurations(ctx context.Context, path string) ([]time.Duration, error) {
	if s.prober == nil {
		return nil, ErrDurationUnknown
	}
	duration, err := s.prober.VideoDuration(ctx, path)
	if err != nil || duration <= 0 {
		return nil, ErrDurationUnknown
	}
	return uniformSegmentDurations(duration), nil
}

func uniformSegmentDurations(duration time.Duration) []time.Duration {
	segment := time.Duration(hlsSegmentSeconds) * time.Second
	var durations []time.Duration
	for remaining := duration; remaining > 0; {
		take := segment
		if remaining < take {
			take = remaining
		}
		// Un resto de menos de un segundo (la pista de audio suele durar unos
		// milisegundos más que el vídeo) va al segmento anterior: FFmpeg puede
		// no llegar a generarlo y el cliente fallaría al final del vídeo.
		if take < time.Second && len(durations) > 0 {
			durations[len(durations)-1] += take
			break
		}
		durations = append(durations, take)
		remaining -= take
	}
	return durations
}

// writeVODPlaylist escribe la playlist VOD completa que se sirve al cliente.
func writeVODPlaylist(path string, durations []time.Duration) error {
	var maxDuration time.Duration
	for _, duration := range durations {
		if duration > maxDuration {
			maxDuration = duration
		}
	}
	target := int(math.Ceil(maxDuration.Seconds()))
	if target < 1 {
		target = 1
	}

	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	b.WriteString("#EXT-X-VERSION:3\n")
	fmt.Fprintf(&b, "#EXT-X-TARGETDURATION:%d\n", target)
	b.WriteString("#EXT-X-MEDIA-SEQUENCE:0\n")
	b.WriteString("#EXT-X-PLAYLIST-TYPE:VOD\n")
	for index, duration := range durations {
		fmt.Fprintf(&b, "#EXTINF:%.6f,\n%s\n", duration.Seconds(), segmentName(index))
	}
	b.WriteString("#EXT-X-ENDLIST\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func (s *Service) playlistExists(entry *hlsEntry) bool {
	_, err := os.Stat(filepath.Join(entry.dir, entry.playlistFile))
	return err == nil
}

// waitForPlaylist espera a que FFmpeg escriba su playlist, que aparece tras el
// primer segmento. Solo se usa cuando no hay playlist VOD propia.
func (s *Service) waitForPlaylist(ctx context.Context, dir, playlistFile string, run *hlsRun) error {
	playlist := filepath.Join(dir, playlistFile)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.NewTimer(hlsStartupTimeout)
	defer deadline.Stop()

	for {
		if _, err := os.Stat(playlist); err == nil {
			return nil
		}
		select {
		case <-run.done:
			if _, err := os.Stat(playlist); err == nil {
				return nil
			}
			if run.err != nil {
				return run.err
			}
			return fmt.Errorf("%w: ffmpeg terminó sin generar la playlist", ErrFFmpegFailed)
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return ErrHLSStartupTimeout
		case <-ticker.C:
		}
	}
}

// removeEntryLocked detiene el proceso de la entrada y borra sus archivos.
func (s *Service) removeEntryLocked(key hlsEntryKey, entry *hlsEntry) {
	entry.removed = true
	if entry.run != nil {
		entry.run.cancel()
		<-entry.run.done
		s.recountLiveTranscodesLocked()
	}
	if s.entries[key] == entry {
		delete(s.entries, key)
	}
	_ = os.RemoveAll(entry.dir)
}

func segmentName(index int) string {
	return fmt.Sprintf("segment_%05d.ts", index)
}

func segmentIndex(name string) (int, bool) {
	if !strings.HasPrefix(name, "segment_") || !strings.HasSuffix(name, ".ts") {
		return 0, false
	}
	index, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, "segment_"), ".ts"))
	if err != nil || index < 0 {
		return 0, false
	}
	return index, true
}

func (s *Service) cleanupLocked() {
	now := s.now()
	for key, entry := range s.entries {
		if now.Sub(entry.lastUsed) > hlsIdleTTL {
			s.removeEntryLocked(key, entry)
		}
	}
}

// monitorLocked para los procesos que ya no tienen sentido: los abandonados
// sin peticiones y los que se han adelantado demasiado al cliente.
func (s *Service) monitorLocked() {
	if s.procCtx != nil && s.procCtx.Err() != nil {
		return
	}
	s.recountLiveTranscodesLocked()
	now := s.now()
	for _, entry := range s.entries {
		run := entry.run
		if run == nil || run.finished() {
			continue
		}
		requested := entry.lastRequest
		if requested.IsZero() {
			requested = entry.lastUsed
		}
		if s.runIdleTimeout > 0 && !requested.IsZero() && now.Sub(requested) > s.runIdleTimeout {
			s.stopRunLocked(entry, "inactividad")
			continue
		}
		if entry.highestRequested < 0 {
			continue
		}
		if s.maxAheadSegments > 0 &&
			highestGeneratedSegment(entry.dir) > entry.highestRequested+s.maxAheadSegments {
			s.stopRunLocked(entry, "adelanto")
		}
	}
}

// highestGeneratedSegment devuelve el mayor segmento que FFmpeg ha empezado a
// escribir, aunque todavía no esté listado en su playlist.
func highestGeneratedSegment(dir string) int {
	matches, _ := filepath.Glob(filepath.Join(dir, "segment_*.ts"))
	highest := -1
	for _, match := range matches {
		index, ok := segmentIndex(filepath.Base(match))
		if ok && index > highest {
			highest = index
		}
	}
	return highest
}

// signPlaylist añade a los segmentos (y a un posible EXT-X-MAP) los mismos
// parámetros de firma que la playlist, para que el cliente pueda pedirlos.
func signPlaylist(data []byte, query string) []byte {
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			continue
		case strings.HasPrefix(trimmed, "#EXT-X-MAP:"):
			lines[i] = addQueryToURI(line, query)
		case strings.HasPrefix(trimmed, "#"):
			continue
		default:
			cr := ""
			if strings.HasSuffix(line, "\r") {
				line = strings.TrimSuffix(line, "\r")
				cr = "\r"
			}
			lines[i] = line + query + cr
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

func addQueryToURI(line, query string) string {
	const marker = `URI="`
	start := strings.Index(line, marker)
	if start < 0 {
		return line
	}
	start += len(marker)
	rest := line[start:]
	end := strings.IndexByte(rest, '"')
	if end < 0 {
		return line
	}
	return line[:start] + rest[:end] + query + rest[end:]
}

func signedQuery(exp, sig string, extra ...string) string {
	values := url.Values{}
	values.Set("exp", exp)
	values.Set("sig", sig)
	for index := 0; index+1 < len(extra); index += 2 {
		values.Set(extra[index], extra[index+1])
	}
	return "?" + values.Encode()
}

func tailString(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	return value[len(value)-max:]
}
