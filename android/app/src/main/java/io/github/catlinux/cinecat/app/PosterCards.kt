package io.github.catlinux.cinecat.app

import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil3.compose.AsyncImage
import coil3.request.ImageRequest
import coil3.request.crossfade
import io.github.catlinux.cinecat.core.api.MediaItem
import io.github.catlinux.cinecat.core.api.PlaybackProgress
import io.github.catlinux.cinecat.core.api.Series
import io.github.catlinux.cinecat.core.api.tmdbImage

@Composable
fun MediaPosterCard(
    item: MediaItem,
    width: Dp,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    compact: Boolean = false
) {
    PosterCard(
        title = item.title,
        year = item.year,
        posterUrl = tmdbImage(item.posterUrl, "w342"),
        progress = item.progress,
        width = width,
        onClick = onClick,
        modifier = modifier,
        compact = compact
    )
}

@Composable
fun SeriesPosterCard(
    series: Series,
    width: Dp,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    compact: Boolean = false
) {
    PosterCard(
        title = series.title,
        year = series.year,
        posterUrl = tmdbImage(series.posterUrl, "w342"),
        progress = null,
        width = width,
        onClick = onClick,
        modifier = modifier,
        compact = compact
    )
}

@Composable
fun EpisodeCard(
    item: MediaItem,
    width: Dp,
    onClick: () -> Unit
) {
    val imageUrl = tmdbImage(
        item.stillUrl ?: item.seriesBackdropUrl ?: item.backdropUrl,
        "w780"
    )
    val seriesTitle = item.seriesTitle ?: item.title
    Column(
        modifier = Modifier
            .width(width)
            .clickable(onClick = onClick)
            .tvFocusPadding()
    ) {
        Artwork(
            url = imageUrl,
            title = item.title,
            description = stringResource(R.string.episode_image_description, item.title),
            modifier = Modifier
                .fillMaxWidth()
                .aspectRatio(16f / 9f)
        ) {
            EpisodeProgress(item.progress)
        }
        Spacer(Modifier.height(8.dp))
        Text(
            text = seriesTitle,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            style = MaterialTheme.typography.titleLarge.copy(
                fontSize = 16.sp,
                lineHeight = 20.sp,
                fontWeight = FontWeight.SemiBold
            ),
            color = MaterialTheme.colorScheme.onBackground
        )
        val code = formatEpisodeCode(item.season, item.episode)
        if (code.isNotEmpty()) {
            Text(
                text = code,
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.secondary
            )
        }
        Text(
            text = item.episodeTitle ?: item.title,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )
    }
}

@Composable
private fun PosterCard(
    title: String,
    year: Int?,
    posterUrl: String?,
    progress: PlaybackProgress?,
    width: Dp,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    compact: Boolean = false
) {
    val titleLineHeight = 15.sp
    val titleHeight = with(LocalDensity.current) { titleLineHeight.toDp() * 3f }
    Column(
        modifier = modifier
            .width(width)
            .clickable(onClick = onClick)
            .tvFocusPadding()
    ) {
        Artwork(
            url = posterUrl,
            title = title,
            description = stringResource(R.string.poster_description, title),
            modifier = Modifier
                .fillMaxWidth()
                .aspectRatio(2f / 3f)
        ) {
            MediaProgress(progress)
        }
        Spacer(Modifier.height(8.dp))
        Text(
            text = title,
            modifier = if (compact) Modifier.heightIn(min = titleHeight) else Modifier,
            maxLines = if (compact) 3 else 2,
            overflow = TextOverflow.Ellipsis,
            style = MaterialTheme.typography.titleLarge.copy(
                fontSize = if (compact) 12.sp else 15.sp,
                lineHeight = if (compact) titleLineHeight else 19.sp,
                fontWeight = FontWeight.SemiBold
            ),
            color = MaterialTheme.colorScheme.onBackground
        )
        year?.let {
            Text(
                text = it.toString(),
                style = if (compact) {
                    MaterialTheme.typography.labelSmall.copy(fontSize = 10.sp, lineHeight = 12.sp)
                } else {
                    MaterialTheme.typography.labelMedium
                },
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}

@Composable
private fun Artwork(
    url: String?,
    title: String,
    description: String,
    modifier: Modifier,
    overlay: @Composable () -> Unit = {}
) {
    val shape = RoundedCornerShape(10.dp)
    var loading by remember(url) { mutableStateOf(url != null) }
    var failed by remember(url) { mutableStateOf(false) }
    Box(
        modifier = modifier
            .clip(shape)
            .background(MaterialTheme.colorScheme.surface)
            .border(
                width = 1.dp,
                color = MaterialTheme.colorScheme.outlineVariant.copy(alpha = 0.35f),
                shape = shape
            )
    ) {
        if (url == null || failed) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .fillMaxHeight()
                    .padding(12.dp),
                contentAlignment = Alignment.Center
            ) {
                Text(
                    text = title,
                    style = MaterialTheme.typography.titleMedium,
                    color = MaterialTheme.colorScheme.onSurface,
                    maxLines = 4,
                    overflow = TextOverflow.Ellipsis
                )
            }
        }
        if (url != null && !failed) {
            if (loading) {
                ArtworkPlaceholder(
                    modifier = Modifier.fillMaxWidth().fillMaxHeight()
                )
            }
            AsyncImage(
                model = ImageRequest.Builder(LocalContext.current)
                    .data(url)
                    .crossfade(true)
                    .build(),
                contentDescription = description,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxWidth().fillMaxHeight(),
                onLoading = { loading = true },
                onSuccess = { loading = false },
                onError = {
                    loading = false
                    failed = true
                }
            )
        }
        Box(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
        ) {
            overlay()
        }
    }
}

@Composable
private fun ArtworkPlaceholder(modifier: Modifier = Modifier) {
    val transition = rememberInfiniteTransition(label = "artwork-placeholder")
    val alpha by transition.animateFloat(
        initialValue = 0.4f,
        targetValue = 0.75f,
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 900),
            repeatMode = RepeatMode.Reverse
        ),
        label = "artwork-placeholder-alpha"
    )
    Box(
        modifier = modifier.background(
            MaterialTheme.colorScheme.surfaceVariant.copy(alpha = alpha)
        )
    )
}

@Composable
private fun MediaProgress(progress: PlaybackProgress?) {
    val fraction = progressFraction(progress)
    if (fraction > 0f) {
        ProgressBar(fraction)
    }
}

@Composable
private fun EpisodeProgress(progress: PlaybackProgress?) {
    val fraction = progressFraction(progress)
    if (fraction > 0f) {
        ProgressBar(fraction)
    }
}

@Composable
private fun ProgressBar(fraction: Float) {
    val shape = RoundedCornerShape(2.dp)
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(4.dp)
            .clip(shape)
            .background(Color.Black.copy(alpha = 0.45f))
    ) {
        Box(
            modifier = Modifier
                .fillMaxWidth(fraction)
                .fillMaxHeight()
                .background(MaterialTheme.colorScheme.secondary)
        )
    }
}

private fun progressFraction(progress: PlaybackProgress?): Float {
    if (progress == null || progress.durationSeconds <= 0.0) {
        return 0f
    }
    return (progress.positionSeconds / progress.durationSeconds)
        .coerceIn(0.0, 1.0)
        .toFloat()
}
