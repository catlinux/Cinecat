package io.github.catlinux.cinecat.app

import android.annotation.SuppressLint
import android.content.Context
import android.content.res.Configuration
import android.net.ConnectivityManager
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import coil3.ImageLoader
import coil3.disk.DiskCache
import coil3.disk.directory
import coil3.map.Mapper
import coil3.memory.MemoryCache
import coil3.network.okhttp.OkHttpNetworkFetcherFactory
import io.github.catlinux.cinecat.core.api.DownloadRegistry
import io.github.catlinux.cinecat.core.api.LocalAddressDns
import io.github.catlinux.cinecat.core.api.createApi
import io.github.catlinux.cinecat.core.api.createOkHttpClient
import io.github.catlinux.cinecat.core.data.DeviceProfileRepository
import io.github.catlinux.cinecat.core.data.KeystoreTokenCipher
import io.github.catlinux.cinecat.core.data.LibraryRepository
import io.github.catlinux.cinecat.core.data.LocalNetworkMonitor
import io.github.catlinux.cinecat.core.data.PlaybackRepository
import io.github.catlinux.cinecat.core.data.SessionRepository
import io.github.catlinux.cinecat.core.data.SessionState
import io.github.catlinux.cinecat.core.data.SessionStore
import io.github.catlinux.cinecat.core.data.deviceName
import io.github.catlinux.cinecat.app.update.AppUpdater
import io.github.catlinux.cinecat.core.player.detectCapabilities
import java.io.File
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.collect
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import okhttp3.Dns
import okhttp3.OkHttpClient

class AppContainer(context: Context) {
    private val appContext = context.applicationContext
    val appScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    val pictureInPicture = PictureInPictureController()

    internal val dataStore = PreferenceDataStoreFactory.create(
        scope = appScope,
        produceFile = { File(appContext.filesDir, "cinecat.preferences_pb") }
    )
    private val sessionStore = SessionStore(dataStore, KeystoreTokenCipher())
    private var repositoryRef: SessionRepository? = null

    val localNetworkMonitor: LocalNetworkMonitor
    private val dns: LocalAddressDns
    val client: OkHttpClient

    val sessionRepository: SessionRepository
    val libraryRepository: LibraryRepository
    val playbackRepository: PlaybackRepository
    val deviceProfileRepository: DeviceProfileRepository
    val offlineDownloads: OfflineDownloads
    val downloadRepository: DownloadRepository
    val imageLoader: ImageLoader

    val caps: String by lazy { calculateCaps(appContext) }
    val appUpdater: AppUpdater by lazy {
        AppUpdater(
            context = appContext,
            apiProvider = {
                sessionRepository.currentServer()?.let { origin -> createApi(origin, client) }
            },
            downloadClient = OkHttpClient.Builder()
                .connectTimeout(30, TimeUnit.SECONDS)
                .readTimeout(120, TimeUnit.SECONDS)
                .writeTimeout(30, TimeUnit.SECONDS)
                .build(),
            preferences = dataStore,
            scope = appScope,
            debug = BuildConfig.DEBUG
        )
    }

    init {
        val connectivityManager = requireNotNull(
            appContext.getSystemService(ConnectivityManager::class.java)
        )
        localNetworkMonitor = LocalNetworkMonitor(connectivityManager) {
            dns.invalidate()
        }
        dns = LocalAddressDns(
            serverHost = { repositoryRef?.currentServer()?.host },
            localAddress = { repositoryRef?.currentLocalAddress() },
            isLocalNetwork = { localNetworkMonitor.isLocalNetwork() },
            port = { repositoryRef?.currentServer()?.port ?: 443 },
            fallback = Dns.SYSTEM
        )
        val appVersion = BuildConfig.VERSION_NAME
        client = createOkHttpClient(
            serverOrigin = { repositoryRef?.currentServer() },
            token = { repositoryRef?.currentToken() },
            onUnauthorized = { repositoryRef?.onUnauthorized() },
            version = appVersion,
            dns = dns
        )
        val clientName = if (
            isTelevision(
                appContext.resources.configuration.uiMode and Configuration.UI_MODE_TYPE_MASK
            )
        ) {
            "androidtv"
        } else {
            "android"
        }
        sessionRepository = SessionRepository(
            store = sessionStore,
            apiFactory = { origin -> createApi(origin, client) },
            deviceName = deviceName(appContext),
            client = clientName,
            appVersion = appVersion,
            scope = appScope
        )
        repositoryRef = sessionRepository
        playbackRepository = PlaybackRepository(
            apiProvider = {
                sessionRepository.currentServer()?.let { origin -> createApi(origin, client) }
            }
        )
        libraryRepository = LibraryRepository(
            apiProvider = {
                sessionRepository.currentServer()?.let { origin -> createApi(origin, client) }
            },
            awaitPendingSaves = { playbackRepository.awaitPendingSaves() }
        )
        deviceProfileRepository = DeviceProfileRepository(
            apiProvider = {
                sessionRepository.currentServer()?.let { origin -> createApi(origin, client) }
            }
        )
        offlineDownloads = OfflineDownloads(appContext, client)
        downloadRepository = DownloadRepository(
            context = appContext,
            registry = DownloadRegistry(File(appContext.filesDir, "downloads.json")),
            playbackRepository = playbackRepository,
            sessionRepository = sessionRepository,
            client = client,
            offline = offlineDownloads,
            scope = appScope,
            caps = { caps }
        )
        appScope.launch {
            sessionRepository.state.first { it !is SessionState.Loading }
            downloadRepository.initialize()
        }
        // Al arrancar con sesión guardada, onResume llega antes que la sesión y
        // currentServer() aún es null; comprobar aquí evita perder ese primer chequeo.
        appScope.launch {
            sessionRepository.state.collect { state ->
                if (state is SessionState.SignedIn) {
                    appUpdater.check()
                }
            }
        }
        imageLoader = ImageLoader.Builder(appContext)
            .components {
                add(OkHttpNetworkFetcherFactory(callFactory = { client }))
                // El servidor devuelve las imágenes con rutas relativas a su origen.
                add(Mapper<String, String> { data, _ ->
                    if (data.startsWith("/")) {
                        sessionRepository.currentServer()?.resolve(data)?.toString()
                    } else {
                        null
                    }
                })
            }
            .memoryCache {
                MemoryCache.Builder()
                    .maxSizePercent(appContext, 0.25)
                    .build()
            }
            .diskCache {
                DiskCache.Builder()
                    .directory(File(appContext.cacheDir, "images"))
                    .maxSizeBytes(100L * 1024 * 1024)
                    .build()
            }
            .build()
        localNetworkMonitor.start()
    }
}

@SuppressLint("UnsafeOptInUsageError")
internal fun calculateCaps(context: Context): String {
    val uiModeType = context.resources.configuration.uiMode and Configuration.UI_MODE_TYPE_MASK
    return calculateCaps(uiModeType) { multichannel -> detectCapabilities(context, multichannel) }
}

internal fun calculateCaps(uiModeType: Int, detect: (Boolean) -> String): String =
    detect(isTelevision(uiModeType))
