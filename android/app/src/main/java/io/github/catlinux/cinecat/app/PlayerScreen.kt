package io.github.catlinux.cinecat.app

import android.annotation.SuppressLint
import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import android.content.pm.ActivityInfo
import android.content.pm.PackageManager
import android.net.Uri
import android.view.View
import android.view.ViewGroup
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.media3.common.C
import androidx.media3.common.MediaItem as ExoMediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.TrackSelectionOverride
import androidx.media3.common.Tracks
import androidx.media3.common.VideoSize
import androidx.media3.common.Format
import androidx.media3.datasource.DefaultDataSource
import androidx.media3.datasource.okhttp.OkHttpDataSource
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.ui.PlayerView
import io.github.catlinux.cinecat.core.api.NextEpisode
import io.github.catlinux.cinecat.ui.common.theme.heading
import java.util.Locale
import kotlin.math.roundToLong
import kotlinx.coroutines.delay
import okhttp3.OkHttpClient

@SuppressLint("UnsafeOptInUsageError")
@Composable
fun PlayerScreen(
    viewModel: PlayerViewModel,
    client: OkHttpClient,
    isTelevision: Boolean,
    onBack: () -> Unit,
    onPlayNext: (Long) -> Unit
) {
    val state by viewModel.state.collectAsState()
    val context = LocalContext.current
    val pictureInPicture = remember(context) {
        (context.applicationContext as CinecatApplication).container.pictureInPicture
    }
    val supportsPictureInPicture = remember(context) {
        context.packageManager.hasSystemFeature(PackageManager.FEATURE_PICTURE_IN_PICTURE)
    }
    val inPip = pictureInPicture.inPip
    val isLocal = viewModel.localUri != null
    val exoPlayer = remember(client, context, isLocal) {
        // Lo descargado se lee de la caché offline y solo cae a la red si falta algo.
        val dataSourceFactory = if (isLocal) {
            (context.applicationContext as CinecatApplication).container
                .offlineDownloads.playbackDataSourceFactory
        } else {
            DefaultDataSource.Factory(context, OkHttpDataSource.Factory(client))
        }
        ExoPlayer.Builder(context)
            .setMediaSourceFactory(DefaultMediaSourceFactory(dataSourceFactory))
            .setSeekBackIncrementMs(SEEK_INCREMENT_MS)
            .setSeekForwardIncrementMs(SEEK_INCREMENT_MS)
            .build()
    }
    var isPlaying by remember(exoPlayer) { mutableStateOf(false) }
    // Pantalla encendida solo mientras se reproduce o se carga; en pausa o al
    // terminar rige el apagado normal del sistema.
    var keepAwake by remember(exoPlayer) { mutableStateOf(false) }
    var tracks by remember(exoPlayer) { mutableStateOf<Tracks?>(null) }
    var appliedAudioStream by remember(exoPlayer) { mutableStateOf<String?>(null) }
    var showTracks by remember { mutableStateOf(false) }
    // Visibilidad real del controlador de la PlayerView: el botón de pistas la
    // sigue para no quedar flotando sobre el vídeo cuando los controles se ocultan.
    // Arranca visible porque los controles se muestran al empezar la reproducción;
    // el listener los oculta en cuanto se desvanecen.
    var controllerVisible by remember { mutableStateOf(true) }
    var playerView by remember { mutableStateOf<PlayerView?>(null) }
    var positionSeconds by remember(exoPlayer) { mutableStateOf(0.0) }
    var segmentFocused by remember { mutableStateOf(false) }
    var countdownSeconds by remember(exoPlayer) { mutableStateOf<Int?>(null) }
    val latestState by rememberUpdatedState(state)
    val latestInPip by rememberUpdatedState(inPip)
    val rootFocus = remember { FocusRequester() }
    val segmentFocus = remember { FocusRequester() }
    val countdownFocus = remember { FocusRequester() }
    // Sin foco en el árbol, onPreviewKeyEvent deja de recibir el mando: se
    // vigila y se recupera en cuanto el foco se queda huérfano.
    var rootHasFocus by remember { mutableStateOf(false) }
    val segmentButton = (state as? PlayerUiState.Ready)?.let { ready ->
        activeSegmentButton(
            positionSeconds = positionSeconds,
            segments = ready.segments,
            hasNextEpisode = ready.nextEpisode != null
        )
    }
    val showSegmentButton = !inPip && !showTracks && countdownSeconds == null &&
        segmentButton != null

    fun saveCurrentProgress() {
        val duration = exoPlayer.duration
        if (duration > 0) {
            viewModel.saveProgress(
                position = exoPlayer.currentPosition / 1000.0,
                duration = duration / 1000.0
            )
        }
    }

    fun playNextNow() {
        val next = (state as? PlayerUiState.Ready)?.nextEpisode ?: return
        countdownSeconds = null
        viewModel.markCompleted(exoPlayer.duration / 1000.0)
        onPlayNext(next.id)
    }

    val pipEligible = isPipEligible(
        hasVideo = state is PlayerUiState.Ready,
        isPlaying = isPlaying,
        isTelevision = isTelevision,
        supportsPip = supportsPictureInPicture
    )
    LaunchedEffect(pipEligible) {
        pictureInPicture.eligible = pipEligible
    }
    LaunchedEffect(inPip) {
        if (inPip) {
            showTracks = false
        }
    }
    DisposableEffect(pictureInPicture, exoPlayer) {
        pictureInPicture.onStopRequested = {
            saveCurrentProgress()
            exoPlayer.pause()
        }
        onDispose {
            pictureInPicture.eligible = false
            pictureInPicture.aspectRatio = PipAspectRatio.Default
            pictureInPicture.onStopRequested = null
        }
    }

    // Al salir a segundo plano sin PiP (pantalla apagada, otra app) el vídeo se
    // detiene y el progreso queda guardado; en PiP debe seguir reproduciéndose.
    val lifecycleOwner = LocalLifecycleOwner.current
    DisposableEffect(lifecycleOwner, exoPlayer) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_STOP && !latestInPip) {
                saveCurrentProgress()
                exoPlayer.pause()
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose {
            lifecycleOwner.lifecycle.removeObserver(observer)
        }
    }

    DisposableEffect(exoPlayer) {
        val listener = object : Player.Listener {
            override fun onIsPlayingChanged(playing: Boolean) {
                if (!playing && isPlaying) {
                    saveCurrentProgress()
                }
                isPlaying = playing
            }

            override fun onEvents(player: Player, events: Player.Events) {
                keepAwake = player.playWhenReady &&
                    (player.playbackState == Player.STATE_READY ||
                        player.playbackState == Player.STATE_BUFFERING)
            }

            override fun onTracksChanged(currentTracks: Tracks) {
                tracks = currentTracks
            }

            override fun onVideoSizeChanged(videoSize: VideoSize) {
                pictureInPicture.aspectRatio = pipAspectRatio(videoSize.width, videoSize.height)
            }

            override fun onPlaybackStateChanged(playbackState: Int) {
                if (playbackState != Player.STATE_ENDED) {
                    return
                }
                // Fin de episodio: se marca visto siempre, aunque el salto al
                // siguiente esté desactivado o estemos en PiP.
                viewModel.markCompleted(exoPlayer.duration / 1000.0)
                if (latestInPip || countdownSeconds != null) {
                    return
                }
                val ready = latestState as? PlayerUiState.Ready ?: return
                if (shouldStartNextEpisodeCountdown(
                        autoplayNext = ready.autoplayNext,
                        nextEpisode = ready.nextEpisode,
                        playbackEnded = true
                    )
                ) {
                    showTracks = false
                    countdownSeconds = 8
                }
            }

            override fun onPlayerError(error: PlaybackException) {
                viewModel.onPlaybackError(exoPlayer.currentPosition / 1000.0)
            }
        }
        exoPlayer.addListener(listener)
        onDispose {
            saveCurrentProgress()
            exoPlayer.removeListener(listener)
            exoPlayer.release()
        }
    }

    PlayerFullscreenEffect(isTelevision)
    BackHandler {
        if (countdownSeconds != null) {
            countdownSeconds = null
        } else {
            saveCurrentProgress()
            onBack()
        }
    }

    LaunchedEffect(exoPlayer, state) {
        when (val current = state) {
            is PlayerUiState.Ready -> {
                countdownSeconds = null
                exoPlayer.setMediaItem(current.toMediaItem())
                exoPlayer.seekTo(
                    (current.initialPositionSeconds * 1000.0).roundToLong()
                )
                exoPlayer.prepare()
                exoPlayer.playWhenReady = true
            }
            is PlayerUiState.Error -> {
                exoPlayer.pause()
                exoPlayer.clearMediaItems()
            }
            PlayerUiState.Loading -> {
                exoPlayer.pause()
                // Al recargar, las pistas anteriores ya no pertenecen al medio
                // nuevo; se esperan las de onTracksChanged para aplicar el audio.
                tracks = null
                appliedAudioStream = null
            }
        }
    }

    LaunchedEffect(exoPlayer, isPlaying) {
        while (isPlaying) {
            delay(10_000)
            if (exoPlayer.isPlaying) {
                saveCurrentProgress()
            }
        }
    }

    LaunchedEffect(
        state is PlayerUiState.Ready,
        showSegmentButton,
        showTracks,
        inPip,
        isTelevision,
        countdownSeconds,
        controllerVisible,
        rootHasFocus
    ) {
        val rootCanTakeFocus = !showTracks && !inPip && countdownSeconds == null &&
            !(isTelevision && showSegmentButton)
        if (state is PlayerUiState.Ready && rootCanTakeFocus && !rootHasFocus) {
            // Tras cerrar un diálogo o panel, el foco anterior tarda un
            // fotograma en soltarse; sin esta espera la petición se pierde.
            withFrameNanos { }
            runCatching { rootFocus.requestFocus() }
        }
    }

    LaunchedEffect(countdownSeconds) {
        val remaining = countdownSeconds ?: return@LaunchedEffect
        if (remaining <= 0) {
            countdownSeconds = null
            val next = (latestState as? PlayerUiState.Ready)?.nextEpisode
            if (next != null) {
                onPlayNext(next.id)
            }
        } else {
            delay(1_000)
            if (countdownSeconds == remaining) {
                countdownSeconds = remaining - 1
            }
        }
    }

    LaunchedEffect(isTelevision, countdownSeconds != null) {
        if (isTelevision && countdownSeconds != null) {
            withFrameNanos { }
            runCatching { countdownFocus.requestFocus() }
        }
    }

    LaunchedEffect(exoPlayer, state, isPlaying) {
        val ready = state as? PlayerUiState.Ready ?: return@LaunchedEffect
        if (ready.segments.isEmpty() || !isPlaying) {
            positionSeconds = exoPlayer.currentPosition / 1000.0
            return@LaunchedEffect
        }
        while (isPlaying) {
            positionSeconds = exoPlayer.currentPosition / 1000.0
            delay(500)
        }
    }

    LaunchedEffect(showSegmentButton, isTelevision) {
        if (!isTelevision) {
            return@LaunchedEffect
        }
        if (showSegmentButton) {
            withFrameNanos { }
            runCatching { segmentFocus.requestFocus() }
        } else {
            segmentFocused = false
            if (!inPip && !showTracks && countdownSeconds == null) {
                withFrameNanos { }
                runCatching { rootFocus.requestFocus() }
            }
        }
    }

    LaunchedEffect(tracks, state) {
        val ready = state as? PlayerUiState.Ready ?: return@LaunchedEffect
        val currentTracks = tracks ?: return@LaunchedEffect
        if (appliedAudioStream == ready.streamUrl) {
            return@LaunchedEffect
        }
        if (applyAudioSelection(exoPlayer, currentTracks, ready.selectedAudio)) {
            appliedAudioStream = ready.streamUrl
        }
    }

    // Compose retiene el foco y las teclas no llegan a la PlayerView: el mando se
    // gestiona aquí, antes que cualquier hijo. onPreviewKeyEvent y onFocusChanged
    // deben preceder a focusable() para observar también el propio FocusTargetNode.
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black)
            .onPreviewKeyEvent { event ->
                if (inPip || state !is PlayerUiState.Ready || showTracks ||
                    countdownSeconds != null
                ) {
                    return@onPreviewKeyEvent false
                }
                // Con el botón de segmento enfocado, la tecla central debe
                // llegar al botón; las flechas siguen controlando el vídeo.
                if (showSegmentButton && segmentFocused &&
                    (event.key == Key.DirectionCenter ||
                        event.key == Key.Enter ||
                        event.key == Key.NumPadEnter)
                ) {
                    return@onPreviewKeyEvent false
                }
                val action: (() -> Unit) = when (event.key) {
                    Key.DirectionCenter, Key.Enter, Key.NumPadEnter, Key.Spacebar,
                    Key.MediaPlayPause -> {
                        { if (exoPlayer.isPlaying) exoPlayer.pause() else exoPlayer.play() }
                    }
                    Key.MediaPlay -> exoPlayer::play
                    Key.MediaPause -> exoPlayer::pause
                    Key.DirectionLeft, Key.MediaRewind -> exoPlayer::seekBack
                    Key.DirectionRight, Key.MediaFastForward -> exoPlayer::seekForward
                    Key.DirectionDown -> { {} }
                    Key.DirectionUp, Key.Menu -> {
                        // Solo abre pistas si los controles están a la vista; si
                        // no, la pulsación sirve para mostrarlos.
                        if (controllerVisible) {
                            { showTracks = true }
                        } else {
                            { playerView?.showController() }
                        }
                    }
                    else -> return@onPreviewKeyEvent false
                }
                if (event.type == KeyEventType.KeyDown) {
                    action()
                    playerView?.showController()
                }
                true
            }
            .focusRequester(rootFocus)
            .onFocusChanged { rootHasFocus = it.hasFocus }
            .focusable()
    ) {
        when (val current = state) {
            PlayerUiState.Loading -> if (!inPip) {
                Column(
                    modifier = Modifier.align(Alignment.Center),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(16.dp)
                ) {
                    CircularProgressIndicator(color = MaterialTheme.colorScheme.primary)
                    Text(
                        text = stringResource(R.string.loading),
                        style = MaterialTheme.typography.bodyLarge,
                        color = Color.White
                    )
                }
            }
            is PlayerUiState.Error -> if (!inPip) {
                Column(
                    modifier = Modifier
                        .align(Alignment.Center)
                        .padding(32.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(16.dp)
                ) {
                    Text(
                        text = current.message ?: stringResource(R.string.player_error),
                        style = MaterialTheme.typography.headlineSmall,
                        // El fondo es negro en ambos temas.
                        color = Color.White
                    )
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Button(onClick = viewModel::retry) {
                            Text(stringResource(R.string.retry))
                        }
                        OutlinedButton(onClick = onBack) {
                            Text(stringResource(R.string.back))
                        }
                    }
                }
            }
            is PlayerUiState.Ready -> {
                PlayerViewSurface(
                    exoPlayer = exoPlayer,
                    // Al acabar, el controlador de la PlayerView se muestra y se queda
                    // con el foco; sin ocultarlo el mando no llega al panel.
                    showControls = !inPip && countdownSeconds == null,
                    keepAwake = keepAwake,
                    isTelevision = isTelevision,
                    onControllerVisibilityChanged = { controllerVisible = it },
                    onCreated = { playerView = it }
                )
                val countdown = countdownSeconds
                val nextEpisode = current.nextEpisode
                if (!inPip && countdown != null && nextEpisode != null) {
                    NextEpisodePanel(
                        nextEpisode = nextEpisode,
                        seconds = countdown,
                        focusRequester = countdownFocus,
                        onPlayNow = ::playNextNow,
                        onCancel = { countdownSeconds = null },
                        modifier = Modifier.align(Alignment.Center)
                    )
                }
                val button = segmentButton
                if (showSegmentButton) {
                    Button(
                        onClick = {
                            if (button.action == SegmentAction.Next) {
                                viewModel.markCompleted(exoPlayer.duration / 1000.0)
                                current.nextEpisode?.let { onPlayNext(it.id) }
                            } else {
                                positionSeconds = button.endSeconds
                                exoPlayer.seekTo((button.endSeconds * 1000.0).roundToLong())
                                playerView?.showController()
                            }
                        },
                        modifier = Modifier
                            .align(Alignment.BottomEnd)
                            .padding(end = 24.dp, bottom = 96.dp)
                            .focusRequester(segmentFocus)
                            .onFocusChanged { segmentFocused = it.isFocused }
                            .focusRing(RoundedCornerShape(24.dp)),
                        shape = RoundedCornerShape(24.dp),
                        colors = ButtonDefaults.buttonColors(
                            containerColor = MaterialTheme.colorScheme.primary,
                            contentColor = MaterialTheme.colorScheme.onPrimary
                        ),
                        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 12.dp)
                    ) {
                        Text(stringResource(button.labelRes))
                    }
                }
                if (!inPip) {
                    if (controllerVisible) {
                        TextButton(
                            onClick = { showTracks = true },
                            modifier = Modifier
                                .align(Alignment.TopEnd)
                                .padding(16.dp)
                                .background(
                                    color = Color.Black.copy(alpha = 0.55f),
                                    shape = RoundedCornerShape(8.dp)
                                )
                                .focusRing(RoundedCornerShape(8.dp)),
                            colors = ButtonDefaults.textButtonColors(contentColor = Color.White)
                        ) {
                            Text(stringResource(R.string.player_tracks))
                        }
                    }
                    if (showTracks) {
                        TrackDialog(
                            player = exoPlayer,
                            tracks = tracks,
                            subtitles = current.subtitles,
                            burnSubtitles = current.burnSubtitles,
                            isHls = current.isHls,
                            onDismiss = { showTracks = false },
                            onAudioSelected = { index ->
                                viewModel.savePlaybackPreferences(
                                    audioIndex = index,
                                    quality = current.selectedQuality.takeIf { it.isNotBlank() }
                                )
                            },
                            onSubtitleSelected = { subtitleId ->
                                if (current.burnSubtitles.any { it.selected }) {
                                    showTracks = false
                                }
                                viewModel.selectSubtitle(
                                    subtitleId.ifBlank { null },
                                    exoPlayer.currentPosition / 1000.0
                                )
                            },
                            onBurnSubtitleSelected = { subtitleId ->
                                showTracks = false
                                viewModel.selectSubtitle(
                                    subtitleId,
                                    exoPlayer.currentPosition / 1000.0
                                )
                            }
                        )
                    }
                }
            }
        }
    }
}

@SuppressLint("UnsafeOptInUsageError")
@Composable
private fun PlayerViewSurface(
    exoPlayer: ExoPlayer,
    showControls: Boolean,
    keepAwake: Boolean,
    isTelevision: Boolean,
    onControllerVisibilityChanged: (Boolean) -> Unit,
    onCreated: (PlayerView) -> Unit
) {
    AndroidView(
        factory = { context ->
            PlayerView(context).apply {
                player = exoPlayer
                useController = showControls
                keepScreenOn = keepAwake
                setShutterBackgroundColor(android.graphics.Color.BLACK)
                if (isTelevision) {
                    // En TV el mando lo gestiona Compose: si la PlayerView o sus
                    // botones toman el foco, al ocultarse el controlador Android
                    // lo deja en el vacío y las teclas dejan de llegar.
                    isFocusable = false
                    isFocusableInTouchMode = false
                    descendantFocusability = ViewGroup.FOCUS_BLOCK_DESCENDANTS
                }
                setControllerVisibilityListener(
                    PlayerView.ControllerVisibilityListener { visibility ->
                        onControllerVisibilityChanged(visibility == View.VISIBLE)
                    }
                )
                onCreated(this)
            }
        },
        update = { view ->
            view.player = exoPlayer
            view.keepScreenOn = keepAwake
            view.useController = showControls
            if (isTelevision) {
                view.isFocusable = false
                view.isFocusableInTouchMode = false
                view.descendantFocusability = ViewGroup.FOCUS_BLOCK_DESCENDANTS
            }
            if (!showControls) {
                view.hideController()
            }
        },
        modifier = Modifier.fillMaxSize()
    )
}

@Composable
private fun NextEpisodePanel(
    nextEpisode: NextEpisode,
    seconds: Int,
    focusRequester: FocusRequester,
    onPlayNow: () -> Unit,
    onCancel: () -> Unit,
    modifier: Modifier = Modifier
) {
    Column(
        modifier = modifier
            .padding(24.dp)
            .background(
                color = Color.Black.copy(alpha = 0.84f),
                shape = RoundedCornerShape(16.dp)
            )
            .padding(20.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Text(
            text = stringResource(
                R.string.player_next_episode_title,
                nextEpisode.season,
                nextEpisode.episode,
                nextEpisode.title
            ),
            style = MaterialTheme.typography.titleLarge,
            color = Color.White
        )
        Text(
            text = stringResource(
                R.string.player_next_episode_countdown,
                seconds
            ),
            style = MaterialTheme.typography.bodyLarge,
            color = Color.White
        )
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Button(
                onClick = onPlayNow,
                modifier = Modifier
                    .focusRequester(focusRequester)
                    .focusRing(RoundedCornerShape(50))
            ) {
                Text(stringResource(R.string.player_play_now))
            }
            OutlinedButton(
                onClick = onCancel,
                modifier = Modifier.focusRing(RoundedCornerShape(50)),
                colors = ButtonDefaults.outlinedButtonColors(contentColor = Color.White)
            ) {
                Text(stringResource(R.string.cancel))
            }
        }
    }
}

@SuppressLint("UnsafeOptInUsageError")
@Composable
private fun TrackDialog(
    player: Player,
    tracks: Tracks?,
    subtitles: List<PlayerSubtitle>,
    burnSubtitles: List<PlayerBurnSubtitle>,
    isHls: Boolean,
    onDismiss: () -> Unit,
    onAudioSelected: (Int) -> Unit,
    onSubtitleSelected: (String) -> Unit,
    onBurnSubtitleSelected: (String) -> Unit
) {
    val groups = tracks?.groups.orEmpty()
        .filter { it.type == C.TRACK_TYPE_AUDIO || it.type == C.TRACK_TYPE_TEXT }
    val nativeImageLanguages = groups
        .filter { it.type == C.TRACK_TYPE_TEXT }
        .flatMap { group ->
            (0 until group.mediaTrackGroup.length).flatMap { index ->
                val format = group.mediaTrackGroup.getFormat(index)
                if (format.sampleMimeType in nativeImageSubtitleMimeTypes) {
                    listOf(format.language)
                } else {
                    emptyList()
                }
            }
        }
    val shownBurnSubtitles = visibleBurnSubtitles(
        burn = burnSubtitles,
        nativeImageLanguages = nativeImageLanguages,
        isHls = isHls
    )
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = MaterialTheme.colorScheme.surfaceContainerHigh,
        shape = RoundedCornerShape(16.dp),
        title = {
            Text(
                text = stringResource(R.string.player_tracks),
                style = MaterialTheme.typography.headlineSmall,
                color = MaterialTheme.colorScheme.heading
            )
        },
        confirmButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.focusRing(RoundedCornerShape(8.dp))
            ) {
                Text(stringResource(R.string.back))
            }
        },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                if (groups.isEmpty() && shownBurnSubtitles.isEmpty()) {
                    Text(stringResource(R.string.player_no_tracks))
                }
                var nextAudioIndex = 0
                groups.filter { it.type == C.TRACK_TYPE_AUDIO }.forEach { group ->
                    Text(
                        text = stringResource(R.string.player_audio),
                        style = MaterialTheme.typography.titleMedium,
                        color = MaterialTheme.colorScheme.heading
                    )
                    TrackGroupRows(
                        player = player,
                        group = group,
                        type = C.TRACK_TYPE_AUDIO,
                        firstIndex = nextAudioIndex,
                        onSelected = { _, index -> onAudioSelected(index) }
                    )
                    nextAudioIndex += group.mediaTrackGroup.length
                }
                var nextSubtitleIndex = 0
                groups.filter { it.type == C.TRACK_TYPE_TEXT }.forEach { group ->
                    Text(
                        text = stringResource(R.string.player_subtitles),
                        style = MaterialTheme.typography.titleMedium,
                        color = MaterialTheme.colorScheme.heading
                    )
                    TrackGroupRows(
                        player = player,
                        group = group,
                        type = C.TRACK_TYPE_TEXT,
                        firstIndex = nextSubtitleIndex
                    ) { format, _ ->
                        format.id
                            ?.takeIf { id -> subtitles.any { it.id == id } }
                            ?.let(onSubtitleSelected)
                    }
                    nextSubtitleIndex += group.mediaTrackGroup.length
                }
                if (shownBurnSubtitles.isNotEmpty()) {
                    Text(
                        text = stringResource(R.string.player_image_subtitles),
                        style = MaterialTheme.typography.titleMedium,
                        color = MaterialTheme.colorScheme.heading
                    )
                    shownBurnSubtitles.forEach { subtitle ->
                        TextButton(
                            onClick = { onBurnSubtitleSelected(subtitle.id) },
                            modifier = Modifier.focusRing(RoundedCornerShape(8.dp))
                        ) {
                            Text(
                                if (subtitle.selected) {
                                    stringResource(R.string.player_track_selected, subtitle.label)
                                } else {
                                    subtitle.label
                                }
                            )
                        }
                    }
                }
                if (groups.any { it.type == C.TRACK_TYPE_TEXT } || shownBurnSubtitles.isNotEmpty()) {
                    TextButton(
                        onClick = {
                            player.trackSelectionParameters =
                                player.trackSelectionParameters.buildUpon()
                                    .setTrackTypeDisabled(C.TRACK_TYPE_TEXT, true)
                                    .build()
                            onSubtitleSelected("")
                        },
                        modifier = Modifier.focusRing(RoundedCornerShape(8.dp))
                    ) {
                        Text(stringResource(R.string.player_disable_subtitles))
                    }
                }
            }
        }
    )
}

@SuppressLint("UnsafeOptInUsageError")
@Composable
private fun TrackGroupRows(
    player: Player,
    group: Tracks.Group,
    type: Int,
    firstIndex: Int = 0,
    onSelected: (Format, Int) -> Unit = { _, _ -> }
) {
    val audioFormat = stringResource(R.string.player_audio_track)
    val subtitleFormat = stringResource(R.string.player_subtitle_track)
    for (index in 0 until group.mediaTrackGroup.length) {
        val format = group.mediaTrackGroup.getFormat(index)
        val label = formatPlayerTrackLabel(
            label = format.label,
            language = format.language,
            kind = if (type == C.TRACK_TYPE_AUDIO) {
                PlayerTrackKind.Audio
            } else {
                PlayerTrackKind.Subtitle
            },
            position = firstIndex + index + 1,
            audioFormat = audioFormat,
            subtitleFormat = subtitleFormat,
            locale = Locale.forLanguageTag("es")
        )
        val selected = group.isTrackSelected(index)
        TextButton(
            onClick = {
                val parameters = player.trackSelectionParameters.buildUpon()
                if (type == C.TRACK_TYPE_TEXT) {
                    parameters.setTrackTypeDisabled(C.TRACK_TYPE_TEXT, false)
                }
                parameters.setOverrideForType(
                    TrackSelectionOverride(group.mediaTrackGroup, index)
                )
                player.trackSelectionParameters = parameters.build()
                onSelected(format, firstIndex + index)
            },
            modifier = Modifier.focusRing(RoundedCornerShape(8.dp))
        ) {
            Text(
                if (selected) {
                    stringResource(R.string.player_track_selected, label)
                } else {
                    label
                }
            )
        }
    }
}

@SuppressLint("UnsafeOptInUsageError")
private fun applyAudioSelection(player: Player, tracks: Tracks, index: Int): Boolean {
    if (index < 0) {
        return false
    }
    var ordinal = 0
    for (group in tracks.groups) {
        if (group.type != C.TRACK_TYPE_AUDIO) {
            continue
        }
        for (trackIndex in 0 until group.mediaTrackGroup.length) {
            if (ordinal == index) {
                player.trackSelectionParameters = player.trackSelectionParameters.buildUpon()
                    .setOverrideForType(
                        TrackSelectionOverride(group.mediaTrackGroup, trackIndex)
                    )
                    .build()
                return true
            }
            ordinal++
        }
    }
    return false
}

@Composable
private fun PlayerFullscreenEffect(isTelevision: Boolean) {
    val context = LocalContext.current
    val view = LocalView.current
    val activity = remember(context) { context.findActivity() }

    DisposableEffect(activity, view, isTelevision) {
        val window = activity?.window
        val controller = window?.let { WindowCompat.getInsetsController(it, view) }
        val previousOrientation = activity?.requestedOrientation
            ?: ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED
        controller?.systemBarsBehavior =
            WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        controller?.hide(WindowInsetsCompat.Type.systemBars())
        if (!isTelevision) {
            activity?.requestedOrientation = ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
        }
        onDispose {
            controller?.show(WindowInsetsCompat.Type.systemBars())
            activity?.requestedOrientation = previousOrientation
        }
    }
}

@SuppressLint("UnsafeOptInUsageError")
private fun PlayerUiState.Ready.toMediaItem(): ExoMediaItem {
    val subtitleConfigurations = subtitles.map { subtitle ->
        ExoMediaItem.SubtitleConfiguration.Builder(Uri.parse(subtitle.url))
            .setMimeType(MimeTypes.TEXT_VTT)
            .setId(subtitle.id)
            .setLanguage(subtitle.language)
            .setLabel(subtitle.label)
            .setSelectionFlags(
                if (subtitle.selected) C.SELECTION_FLAG_DEFAULT else 0
            )
            .build()
    }
    return ExoMediaItem.Builder()
        .setUri(streamUrl)
        .apply {
            if (isHls) {
                setMimeType(MimeTypes.APPLICATION_M3U8)
            }
        }
        .setSubtitleConfigurations(subtitleConfigurations)
        .build()
}

private val nativeImageSubtitleMimeTypes = setOf(
    MimeTypes.APPLICATION_VOBSUB,
    MimeTypes.APPLICATION_PGS,
    MimeTypes.APPLICATION_DVBSUBS
)

private const val SEEK_INCREMENT_MS = 10_000L

private tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
}
