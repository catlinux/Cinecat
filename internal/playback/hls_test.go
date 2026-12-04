package playback

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHLSTranscodeArgsConAjustes(t *testing.T) {
	tests := []struct {
		name     string
		settings TranscodeSettings
		filter   string
		preset   string
		crf      string
	}{
		{
			name:     "480p calidad alta",
			settings: TranscodeSettings{MaxHeight: 480, CRF: 18, Preset: "fast"},
			filter:   `scale=-2:trunc(min(480\,ih)/2)*2`,
			preset:   "fast",
			crf:      "18",
		},
		{
			name:     "720p calidad media",
			settings: TranscodeSettings{MaxHeight: 720, CRF: 23, Preset: "faster"},
			filter:   `scale=-2:trunc(min(720\,ih)/2)*2`,
			preset:   "faster",
			crf:      "23",
		},
		{
			name:     "1080p calidad baja",
			settings: TranscodeSettings{MaxHeight: 1080, CRF: 28, Preset: "veryfast"},
			filter:   `scale=-2:trunc(min(1080\,ih)/2)*2`,
			preset:   "veryfast",
			crf:      "28",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			args := hlsTranscodeArgs("/tmp/peli.mkv", 0, test.settings)
			joined := strings.Join(args, "\n")
			for _, expected := range []string{
				"-vf\n" + test.filter,
				"-preset\n" + test.preset,
				"-crf\n" + test.crf,
				"-threads\n" + strconv.Itoa(defaultTranscodeThreads()),
			} {
				if !strings.Contains(joined, expected) {
					t.Fatalf("faltan %q en los argumentos: %v", expected, args)
				}
			}
		})
	}
}

func videoFilterArg(t *testing.T, args []string) string {
	t.Helper()
	for index := 0; index+1 < len(args); index++ {
		if args[index] == "-vf" {
			return args[index+1]
		}
	}
	t.Fatalf("los argumentos no llevan -vf: %v", args)
	return ""
}

func TestHLSTranscodeArgsDesentrelazadoYHDR(t *testing.T) {
	settings := TranscodeSettings{MaxHeight: 720, CRF: 20, Preset: "veryfast", Threads: 4}
	scale := `scale=-2:trunc(min(720\,ih)/2)*2`
	interlaced := &VideoStream{FieldOrder: "tt"}
	hdr := &VideoStream{ColorTransfer: "smpte2084"}
	both := &VideoStream{FieldOrder: "bb", ColorTransfer: "arib-std-b67"}

	tests := []struct {
		name       string
		video      *VideoStream
		hdrFilters bool
		want       string
	}{
		{name: "progresivo SDR", video: &VideoStream{FieldOrder: "progressive"}, want: scale},
		{name: "entrelazado", video: interlaced, want: deinterlaceVideoFilter + "," + scale},
		{name: "HDR con filtros", video: hdr, hdrFilters: true, want: hdrToSDRVideoFilter + "," + scale},
		{name: "HDR sin filtros", video: hdr, want: scale},
		{name: "entrelazado HDR con filtros", video: both, hdrFilters: true,
			want: deinterlaceVideoFilter + "," + hdrToSDRVideoFilter + "," + scale},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			args := hlsTranscodeArgsWithVideo("/tmp/peli.mkv", 0, settings, test.video, test.hdrFilters)
			if got := videoFilterArg(t, args); got != test.want {
				t.Fatalf("filtro = %q, se esperaba %q", got, test.want)
			}
		})
	}

	// Sin ficha de vídeo, la salida debe ser exactamente la de siempre.
	if got, want := hlsTranscodeArgsWithVideo("/tmp/peli.mkv", 0, settings, nil, false),
		hlsTranscodeArgs("/tmp/peli.mkv", 0, settings); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("los argumentos SDR cambiaron:\n%q\n%q", got, want)
	}
}

func TestHardwareCPUFiltraAntesDeSubirALaGPU(t *testing.T) {
	settings := TranscodeSettings{MaxHeight: 720, CRF: 20, Preset: "veryfast", Threads: 4}
	args := hlsHardwareArgsWithVideo("/tmp/peli.mkv", 0, settings, false, "/dev/dri/renderD128",
		&VideoStream{FieldOrder: "tt"}, false)
	want := deinterlaceVideoFilter + `,scale=-2:trunc(min(720\,ih)/2)*2,format=nv12,hwupload`
	if got := videoFilterArg(t, args); got != want {
		t.Fatalf("filtro hardware = %q, se esperaba %q", got, want)
	}
}

func TestHLSCopyArgsNoLlevaFiltros(t *testing.T) {
	args := hlsCopyArgs("/tmp/peli.mkv", 0, []float64{0, 6, 12}, defaultTranscodeSettings())
	for _, arg := range args {
		if arg == "-vf" {
			t.Fatalf("la copia no debe llevar filtros: %v", args)
		}
	}
}

func TestFilterListHasZscaleYTonemap(t *testing.T) {
	list := []byte(`Filters:
 ... zscale            V->V       Apply zscale filter.
 ... tonemap           V->V       Apply tonemap filter.
`)
	if !filterListHas(list, "zscale") || !filterListHas(list, "tonemap") {
		t.Fatal("no se detectaron los filtros HDR")
	}
	if filterListHas(list, "yadif") {
		t.Fatal("se detectó un filtro que no está en la lista")
	}
}

func TestHDRFiltersSeCompruebanUnaSolaVez(t *testing.T) {
	for _, available := range []bool{true, false} {
		calls := 0
		svc, err := New(Options{
			WorkDir: t.TempDir(),
			HDRFilterProbe: func(context.Context) (bool, error) {
				calls++
				return available, nil
			},
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		for i := 0; i < 3; i++ {
			if got := svc.hdrFiltersAvailable(context.Background()); got != available {
				t.Fatalf("disponibles = %v, se esperaba %v", got, available)
			}
		}
		if calls != 1 {
			t.Fatalf("comprobaciones = %d, se esperaba 1", calls)
		}
		if err := svc.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}
}

func TestHLSArgsAudio51ParaNativoMch(t *testing.T) {
	settings := defaultTranscodeSettings()
	settings.AudioChannels = 6
	cases := map[string][]string{
		"software": hlsTranscodeArgs("/tmp/peli.mkv", 0, settings),
		"hw cpu":   hlsHardwareArgs("/tmp/peli.mkv", 0, settings, false, "/dev/dri/renderD128"),
		"hw full":  hlsHardwareArgs("/tmp/peli.mkv", 0, settings, true, "/dev/dri/renderD128"),
		"copy":     hlsCopyArgs("/tmp/peli.mkv", 0, []float64{0, 6, 12}, settings),
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			joined := strings.Join(args, "\n")
			for _, expected := range []string{"-ac\n6", "-b:a\n384k", "-channel_layout\n5.1"} {
				if !strings.Contains(joined, expected) {
					t.Fatalf("falta %q: %v", expected, args)
				}
			}
			if strings.Contains(joined, "-ac\n2") {
				t.Fatalf("no debe pedir estéreo: %v", args)
			}
		})
	}

	stereo := strings.Join(hlsTranscodeArgs("/tmp/peli.mkv", 0, defaultTranscodeSettings()), "\n")
	if !strings.Contains(stereo, "-ac\n2") || strings.Contains(stereo, "-channel_layout") {
		t.Fatalf("el caso por defecto debe seguir en estéreo: %s", stereo)
	}
}

func TestHLSArgsAudioCopy(t *testing.T) {
	settings := defaultTranscodeSettings()
	settings.AudioCopy = true
	settings.AudioChannels = 6
	cases := map[string][]string{
		"software": hlsTranscodeArgs("/tmp/peli.mkv", 0, settings),
		"hw cpu":   hlsHardwareArgs("/tmp/peli.mkv", 0, settings, false, "/dev/dri/renderD128"),
		"hw full":  hlsHardwareArgs("/tmp/peli.mkv", 0, settings, true, "/dev/dri/renderD128"),
		"copy":     hlsCopyArgs("/tmp/peli.mkv", 0, []float64{0, 6, 12}, settings),
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			joined := strings.Join(args, "\n")
			if !strings.Contains(joined, "-c:a\ncopy") {
				t.Fatalf("falta -c:a copy: %v", args)
			}
			for _, unexpected := range []string{"-ac\n", "-b:a\n", "-channel_layout\n"} {
				if strings.Contains(joined, unexpected) {
					t.Fatalf("la copia de audio no debe llevar %q: %v", unexpected, args)
				}
			}
		})
	}
}

func TestStreamKeyDistingueAudioCopiado(t *testing.T) {
	base := defaultTranscodeSettings()
	copied := base
	copied.AudioCopy = true
	if transcodeKey(base) == transcodeKey(copied) {
		t.Fatal("copiar el audio debe cambiar la clave de caché")
	}
	if streamKey(base, "auto") == streamKey(copied, "auto") {
		t.Fatal("copiar el audio debe cambiar la clave del stream")
	}
}

func TestHLSArgsQuemaSubtituloImagen(t *testing.T) {
	settings := TranscodeSettings{MaxHeight: 720, CRF: 20, Preset: "veryfast", Threads: 4, BurnSubtitle: 2}
	args := hlsTranscodeArgsWithVideo("/tmp/peli.mkv", 0, settings,
		&VideoStream{FieldOrder: "progressive"}, false)
	joined := strings.Join(args, "\n")
	want := `-filter_complex` + "\n" +
		`[0:V:0][0:s:1]overlay[v];[v]scale=-2:trunc(min(720\,ih)/2)*2[vout]`
	if !strings.Contains(joined, want) {
		t.Fatalf("falta el filtro de subtítulo: %v", args)
	}
	if !strings.Contains(joined, "-map\n[vout]") || strings.Contains(joined, "-vf\n") {
		t.Fatalf("mapeo o filtro de vídeo inesperado: %v", args)
	}

	settings.BurnSubtitle = 1
	args = hlsTranscodeArgsWithVideo("/tmp/peli.mkv", 0, settings,
		&VideoStream{FieldOrder: "tt"}, false)
	joined = strings.Join(args, "\n")
	want = `[0:V:0]yadif=mode=0:parity=-1:deint=1[b];[b][0:s:0]overlay[v];[v]scale=-2:trunc(min(720\,ih)/2)*2[vout]`
	if !strings.Contains(joined, want) {
		t.Fatalf("faltan los filtros previos antes del overlay: %v", args)
	}
}

func TestTranscodeKeyDistingueSubtituloQuemado(t *testing.T) {
	base := defaultTranscodeSettings()
	burned := base
	burned.BurnSubtitle = 1
	if transcodeKey(base) == transcodeKey(burned) {
		t.Fatal("quemar un subtítulo debe cambiar la clave de caché")
	}
	if streamKey(base, "auto") == streamKey(burned, "auto") {
		t.Fatal("quemar un subtítulo debe cambiar la clave del stream")
	}
}

func TestTranscodeSettingsInvalidosUsanLosDefectos(t *testing.T) {
	settings := normalizeTranscodeSettings(TranscodeSettings{
		MaxHeight: 999,
		CRF:       99,
		Preset:    "ultrafast",
	})
	if settings != defaultTranscodeSettings() {
		t.Fatalf("ajustes normalizados = %+v, se esperaban los defectos", settings)
	}

	args := strings.Join(hlsTranscodeArgs("/tmp/peli.mkv", 0, settings), "\n")
	if !strings.Contains(args, "-vf\n"+`scale=-2:trunc(min(1080\,ih)/2)*2`) ||
		!strings.Contains(args, "-crf\n20") ||
		!strings.Contains(args, "-preset\nveryfast") ||
		!strings.Contains(args, "-threads\n"+strconv.Itoa(defaultTranscodeThreads())) {
		t.Fatalf("argumentos sin los defectos: %s", args)
	}
}

func TestHLSTranscodeArgsEligePistaDeAudio(t *testing.T) {
	for _, audio := range []int{0, 1, 2} {
		settings := defaultTranscodeSettings()
		settings.Audio = audio
		args := strings.Join(hlsTranscodeArgs("/tmp/peli.mkv", 0, settings), "\n")
		if !strings.Contains(args, "-map\n0:a:"+strconv.Itoa(audio)+"?") {
			t.Fatalf("audio %d no aparece en los argumentos: %v", audio, args)
		}
	}
}

func TestStreamKeySeparaAudioYCalidad(t *testing.T) {
	base := defaultTranscodeSettings()
	audioChanged := base
	audioChanged.Audio++
	if transcodeKey(base) == transcodeKey(audioChanged) {
		t.Fatal("cambiar el audio debe cambiar la clave")
	}
	if streamKey(base, "auto") == streamKey(base, "720") {
		t.Fatal("cambiar la calidad debe cambiar la clave")
	}
	if streamKey(base, "auto") != streamKey(base, "auto") {
		t.Fatal("la misma selección debe generar la misma clave")
	}
}

func TestSignedQueryPropagaAudioYCalidad(t *testing.T) {
	query := signedQuery("123", "firma", "audio", "2", "q", "720")
	values, err := url.ParseQuery(strings.TrimPrefix(query, "?"))
	if err != nil {
		t.Fatalf("query no válida: %v", err)
	}
	if values.Get("exp") != "123" || values.Get("sig") != "firma" ||
		values.Get("audio") != "2" || values.Get("q") != "720" {
		t.Fatalf("query inesperada: %s", query)
	}
	playlist := signPlaylist([]byte("#EXTM3U\nsegment_00000.ts\n"), query)
	if !strings.Contains(string(playlist), "segment_00000.ts"+query) {
		t.Fatalf("la playlist no propaga la selección: %s", playlist)
	}
}

func TestHLSTranscodeArgsLimitaHilos(t *testing.T) {
	settings := defaultTranscodeSettings()
	settings.Threads = 3
	args := strings.Join(hlsTranscodeArgs("/tmp/peli.mkv", 0, settings), "\n")
	if !strings.Contains(args, "-threads\n3") {
		t.Fatalf("faltan los hilos configurados: %s", args)
	}

	settings.Threads = 0
	args = strings.Join(hlsTranscodeArgs("/tmp/peli.mkv", 0, settings), "\n")
	if !strings.Contains(args, "-threads\n"+strconv.Itoa(defaultTranscodeThreads())) {
		t.Fatalf("faltan los hilos por defecto: %s", args)
	}
}

func TestServiceLeeAjustesEnCaliente(t *testing.T) {
	var mu sync.Mutex
	settings := TranscodeSettings{MaxHeight: 480, CRF: 18, Preset: "fast", AudioChannels: 2}
	svc, err := New(Options{
		WorkDir: t.TempDir(),
		Settings: func() TranscodeSettings {
			mu.Lock()
			defer mu.Unlock()
			return settings
		},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		if err := svc.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	if got := svc.currentTranscodeSettings(); got != settings {
		t.Fatalf("ajustes iniciales = %+v", got)
	}

	mu.Lock()
	settings = TranscodeSettings{MaxHeight: 720, CRF: 28, Preset: "veryfast", AudioChannels: 2}
	mu.Unlock()
	if got := svc.currentTranscodeSettings(); got != settings {
		t.Fatalf("ajustes tras el cambio = %+v", got)
	}
}

func TestOptionsThreadsSobrescribeElDefecto(t *testing.T) {
	svc, err := New(Options{
		WorkDir: t.TempDir(),
		Threads: 2,
		Settings: func() TranscodeSettings {
			return TranscodeSettings{MaxHeight: 720, CRF: 22, Preset: "fast"}
		},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		if err := svc.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	if got := svc.currentTranscodeSettings().Threads; got != 2 {
		t.Fatalf("hilos = %d, se esperaban 2", got)
	}
}

func TestTranscodeKeySeparaCalidades(t *testing.T) {
	base := defaultTranscodeSettings()
	if transcodeKey(base) != transcodeKey(base) {
		t.Fatal("la misma configuración debe generar la misma clave")
	}
	changed := base
	changed.MaxHeight = 720
	if transcodeKey(base) == transcodeKey(changed) {
		t.Fatal("cambiar la altura debe cambiar la clave de caché")
	}
	changed = base
	changed.CRF = 18
	if transcodeKey(base) == transcodeKey(changed) {
		t.Fatal("cambiar el CRF debe cambiar la clave de caché")
	}
	changed = base
	changed.Preset = "fast"
	if transcodeKey(base) == transcodeKey(changed) {
		t.Fatal("cambiar el preset debe cambiar la clave de caché")
	}
	changed = base
	changed.Threads++
	if transcodeKey(base) == transcodeKey(changed) {
		t.Fatal("cambiar los hilos debe cambiar la clave de caché")
	}
	changed = base
	changed.AudioChannels = 6
	if transcodeKey(base) == transcodeKey(changed) {
		t.Fatal("cambiar los canales de audio debe cambiar la clave de caché")
	}
	if streamKey(base, "auto") == streamKey(changed, "auto") {
		t.Fatal("la variante 5.1 debe separar también la clave del stream")
	}
}

// TestPlaybackStallHelper es un FFmpeg falso que no escribe ninguna playlist y
// se queda vivo hasta que el contexto lo mata.
func TestPlaybackStallHelper(t *testing.T) {
	if os.Getenv("GO_WANT_PLAYBACK_STALL_HELPER") != "1" {
		return
	}
	time.Sleep(24 * time.Hour)
}

func stallPlaybackCommand(ctx context.Context, _ string, _ ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=TestPlaybackStallHelper", "--")
	cmd.Env = append(os.Environ(), "GO_WANT_PLAYBACK_STALL_HELPER=1")
	return cmd
}

// TestPrepareNoRetieneElMutexMientrasEsperaLaPlaylist comprueba que un prepare()
// bloqueado esperando la playlist de FFmpeg deja Service.mu libre para que otra
// petición pueda servirse.
func TestPrepareNoRetieneElMutexMientrasEsperaLaPlaylist(t *testing.T) {
	svc, err := New(Options{
		WorkDir: t.TempDir(),
		Command: stallPlaybackCommand,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })

	// Un archivo inexistente no da duración a ffprobe, así que prepare cae en
	// la playlist event de FFmpeg y se queda esperando su aparición.
	source := filepath.Join(t.TempDir(), "sin-duracion.avi")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := svc.prepare(ctx, 91, source)
		done <- err
	}()

	// Se espera a que prepare registre la entrada y esté esperando la playlist:
	// a partir de ahí el mutex debe poder tomarse en cualquier momento.
	deadline := time.Now().Add(2 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		if svc.mu.TryLock() {
			for _, entry := range svc.entries {
				if entry.itemID == 91 {
					ready = true
				}
			}
			svc.mu.Unlock()
			if ready {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("prepare retiene Service.mu mientras espera la playlist")
	}

	if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("prepare devolvió %v, se esperaba el fin del contexto", err)
	}
}
