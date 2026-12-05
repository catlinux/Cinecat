package io.github.catlinux.cinecat.app

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AccountCircle
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil3.compose.AsyncImage
import io.github.catlinux.cinecat.core.api.tmdbImage
import io.github.catlinux.cinecat.core.data.PortalEntry
import io.github.catlinux.cinecat.core.data.PortalRowData
import io.github.catlinux.cinecat.ui.common.theme.heading
import java.util.Locale

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PortalScreen(
    viewModel: PortalViewModel,
    isTelevision: Boolean,
    onOpenAccount: (() -> Unit)?,
    onOpenDownloads: (() -> Unit)?,
    onOpenMovie: (Long) -> Unit,
    onOpenSeries: (Long) -> Unit
) {
    val state by viewModel.state.collectAsState()
    ReloadOnResume(viewModel::refresh)
    val widthDp = LocalConfiguration.current.screenWidthDp
    val tablet = useNavigationRail(widthDp)
    val horizontalPadding = if (tablet) 28.dp else 16.dp
    val posterWidth = if (tablet) 150.dp else 104.dp
    val episodeWidth = if (tablet) 300.dp else 210.dp
    val refreshing = (state as? PortalUiState.Ready)?.refreshing == true
    val readyState = state as? PortalUiState.Ready
    val featured = remember(readyState?.data?.rows) {
        readyState?.data?.rows?.let(::featuredPortalEntry)
    }

    // Sin pantalla táctil no hay gesto de tirar; el indicador solo se veía moverse al navegar.
    val refreshContainer: @Composable (@Composable () -> Unit) -> Unit = if (isTelevision) {
        { content -> Box(Modifier.fillMaxSize()) { content() } }
    } else {
        { content ->
            PullToRefreshBox(
                isRefreshing = refreshing,
                onRefresh = viewModel::refresh,
                modifier = Modifier.fillMaxSize()
            ) { content() }
        }
    }
    refreshContainer {
        Column(modifier = Modifier.fillMaxSize()) {
            PortalHeader(
                onOpenAccount = onOpenAccount,
                modifier = Modifier.padding(
                    start = horizontalPadding,
                    end = horizontalPadding,
                    top = 6.dp,
                    bottom = 0.dp
                )
            )
            LazyColumn(
                modifier = Modifier.weight(1f).fillMaxWidth(),
                contentPadding = PaddingValues(
                    start = horizontalPadding,
                    end = horizontalPadding,
                    top = 4.dp,
                    bottom = 24.dp
                )
            ) {
                when (val current = state) {
                    PortalUiState.Loading -> item(key = "portal-loading") {
                        PortalStatus {
                            CircularProgressIndicator()
                        }
                    }
                    is PortalUiState.Error -> item(key = "portal-error") {
                        PortalStatus {
                            Text(
                                text = stringResource(R.string.portal_error),
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                            Button(onClick = viewModel::retry) {
                                Text(stringResource(R.string.retry))
                            }
                            if (onOpenDownloads != null) {
                                OutlinedButton(onClick = onOpenDownloads) {
                                    Text(stringResource(R.string.downloads_open))
                                }
                            }
                        }
                    }
                    PortalUiState.Empty -> item(key = "portal-empty") {
                        PortalStatus {
                            Text(
                                text = stringResource(R.string.portal_empty),
                                style = MaterialTheme.typography.bodyLarge,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                    is PortalUiState.Ready -> {
                        if (featured != null) {
                            item(key = "portal-hero") {
                                PortalHeroSpotlight(
                                    label = featured.first.title,
                                    entry = featured.second,
                                    height = if (tablet || isTelevision) 300.dp else 220.dp,
                                    isTelevision = isTelevision,
                                    onOpenMovie = onOpenMovie,
                                    onOpenSeries = onOpenSeries
                                )
                            }
                        }
                        items(current.data.rows, key = { it.id }) { row ->
                            PortalRowSection(
                                row = row,
                                posterWidth = posterWidth,
                                episodeWidth = episodeWidth,
                                onOpenMovie = onOpenMovie,
                                onOpenSeries = onOpenSeries
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PortalHeader(
    onOpenAccount: (() -> Unit)?,
    modifier: Modifier = Modifier
) {
    Row(
        modifier = modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = stringResource(R.string.app_name),
            style = MaterialTheme.typography.displayLarge.copy(
                fontSize = 36.sp,
                lineHeight = 40.sp,
                letterSpacing = 0.5.sp
            ),
            color = MaterialTheme.colorScheme.heading,
            modifier = Modifier.weight(1f)
        )
        if (onOpenAccount != null) {
            IconButton(onClick = onOpenAccount) {
                Icon(
                    imageVector = Icons.Filled.AccountCircle,
                    contentDescription = stringResource(R.string.account_title),
                    tint = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }
    }
}

private val portalHeroRowPriority = listOf(
    "continue_movies",
    "continue_series",
    "next_up",
    "recent_movies"
)

private fun featuredPortalEntry(rows: List<PortalRowData>): Pair<PortalRowData, PortalEntry>? =
    portalHeroRowPriority.firstNotNullOfOrNull { id ->
        rows.firstOrNull { it.id == id && it.entries.isNotEmpty() }
            ?.let { row -> row to row.entries.first() }
    }

@Composable
private fun PortalHeroSpotlight(
    label: String,
    entry: PortalEntry,
    height: Dp,
    isTelevision: Boolean,
    onOpenMovie: (Long) -> Unit,
    onOpenSeries: (Long) -> Unit
) {
    val item = (entry as? PortalEntry.Item)?.item
    val series = (entry as? PortalEntry.Series)?.series
    val title = when {
        item == null -> series?.title.orEmpty()
        item.kind == "episode" -> item.seriesTitle ?: item.title
        else -> item.title
    }
    val imageUrl = if (item != null) {
        tmdbImage(item.backdropUrl ?: item.posterUrl ?: item.stillUrl, "w1280")
    } else {
        tmdbImage(series?.posterUrl, "w1280")
    }
    val year = item?.year ?: series?.year
    val rating = item?.rating
    val episodeCode = item?.let { formatEpisodeCode(it.season, it.episode) }.orEmpty()
    val meta = listOfNotNull(
        year?.toString(),
        rating?.let {
            stringResource(R.string.rating_format, String.format(Locale.ROOT, "%.1f", it))
        },
        episodeCode.takeIf { it.isNotBlank() }
    ).joinToString(" · ")
    val onClick: () -> Unit = when (entry) {
        is PortalEntry.Series -> ({ onOpenSeries(entry.series.id) })
        is PortalEntry.Item -> {
            val media = entry.item
            when {
                media.kind == "episode" -> ({ onOpenSeries(media.seriesId ?: media.id) })
                media.kind == "series" -> ({ onOpenSeries(media.id) })
                else -> ({ onOpenMovie(media.id) })
            }
        }
    }
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(height)
            .clip(RoundedCornerShape(14.dp))
            .background(MaterialTheme.colorScheme.surfaceContainerHighest)
    ) {
        AsyncImage(
            model = imageUrl,
            contentDescription = stringResource(R.string.backdrop_description, title),
            contentScale = ContentScale.Crop,
            modifier = Modifier.fillMaxSize()
        )
        // El velo garantiza contraste del texto sobre cualquier fotograma.
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(
                    Brush.horizontalGradient(
                        0f to Color(0xEE120D0E),
                        0.55f to Color(0x99120D0E),
                        1f to Color.Transparent
                    )
                )
        )
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(
                    Brush.verticalGradient(
                        0f to Color.Transparent,
                        0.55f to Color(0x66120D0E),
                        1f to Color(0xEE120D0E)
                    )
                )
        )
        Column(
            modifier = Modifier
                .align(Alignment.BottomStart)
                .fillMaxWidth()
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            Text(
                text = label.uppercase(),
                style = MaterialTheme.typography.labelSmall.copy(
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 1.2.sp
                ),
                color = MaterialTheme.colorScheme.secondary,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis
            )
            Text(
                text = title,
                style = if (isTelevision) {
                    MaterialTheme.typography.headlineMedium
                } else {
                    MaterialTheme.typography.headlineSmall
                },
                color = Color(0xFFFDF7EA),
                maxLines = 2,
                overflow = TextOverflow.Ellipsis
            )
            if (meta.isNotBlank()) {
                Text(
                    text = meta,
                    style = MaterialTheme.typography.bodyMedium,
                    color = Color(0xFFFDF7EA).copy(alpha = 0.86f),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }
            Box(modifier = Modifier.widthIn(max = 220.dp)) {
                PrimaryActionButton(
                    isTelevision = isTelevision,
                    label = stringResource(R.string.portal_hero_open),
                    onClick = onClick
                )
            }
        }
    }
}

@Composable
private fun PortalRowSection(
    row: PortalRowData,
    posterWidth: Dp,
    episodeWidth: Dp,
    onOpenMovie: (Long) -> Unit,
    onOpenSeries: (Long) -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(bottom = 18.dp)
    ) {
        if (row.kicker.isNotBlank()) {
            Text(
                text = row.kicker.uppercase(),
                style = MaterialTheme.typography.labelSmall.copy(
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 1.2.sp
                ),
                color = MaterialTheme.colorScheme.secondary
            )
        }
        Text(
            text = row.title,
            style = MaterialTheme.typography.headlineSmall,
            color = MaterialTheme.colorScheme.heading
        )
        Spacer(Modifier.height(10.dp))
        LazyRow(
            horizontalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            items(
                items = row.entries,
                key = { entry ->
                    when (entry) {
                        is PortalEntry.Item -> "item-${entry.item.id}"
                        is PortalEntry.Series -> "series-${entry.series.id}"
                    }
                }
            ) { entry ->
                when (entry) {
                    is PortalEntry.Series -> SeriesPosterCard(
                        series = entry.series,
                        width = posterWidth,
                        onClick = { onOpenSeries(entry.series.id) }
                    )
                    is PortalEntry.Item -> {
                        val item = entry.item
                        if (item.kind == "episode") {
                            EpisodeCard(
                                item = item,
                                width = episodeWidth,
                                onClick = { onOpenSeries(item.seriesId ?: item.id) }
                            )
                        } else {
                            MediaPosterCard(
                                item = item,
                                width = posterWidth,
                                onClick = {
                                    if (item.kind == "series") {
                                        onOpenSeries(item.id)
                                    } else {
                                        onOpenMovie(item.id)
                                    }
                                }
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PortalStatus(content: @Composable () -> Unit) {
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .heightIn(min = 240.dp),
        contentAlignment = Alignment.Center
    ) {
        Column(
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            content()
        }
    }
}
