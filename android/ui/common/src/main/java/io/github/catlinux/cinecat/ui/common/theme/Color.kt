package io.github.catlinux.cinecat.ui.common.theme

import androidx.compose.material3.ColorScheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance

internal val NightBackground = Color(0xFF0C0D11)
internal val NightSurface = Color(0xFF15161E)
internal val NightSurfaceLow = Color(0xFF111218)
internal val NightSurfaceVariant = Color(0xFF1B1D27)
internal val NightSurfaceHigh = Color(0xFF242736)
internal val NightPrimary = Color(0xFFD8B25C)
internal val NightPrimaryContainer = Color(0xFF2B2416)
internal val NightGold = Color(0xFFD8B25C)
internal val NightGoldContainer = Color(0xFF2A2417)
internal val NightGoldOnContainer = Color(0xFFF3E2B5)
internal val NightTertiary = Color(0xFFE5C476)
internal val NightTertiaryContainer = Color(0xFF2E271A)
internal val NightText = Color(0xFFF4F2EE)
internal val NightTextSoft = Color(0xFF9E9B95)
internal val NightOutline = Color(0xFF333647)
internal val NightOutlineVariant = Color(0xFF222532)

// Sin superficies y contenedores propios Material rellena con su paleta base
// (lila y rosa), que asoma en la pastilla del menú lateral y en los diálogos.
internal val LightColors = lightColorScheme(
    primary = Color(0xFF18181B),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFE4E4E7),
    onPrimaryContainer = Color(0xFF0F172A),
    secondary = Color(0xFFB8891E),
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFFDF3D7),
    onSecondaryContainer = Color(0xFF5C4308),
    tertiary = Color(0xFFB8891E),
    onTertiary = Color(0xFFFFFFFF),
    tertiaryContainer = Color(0xFFF5E9C8),
    onTertiaryContainer = Color(0xFF4A3506),
    background = Color(0xFFF4F6F9),
    onBackground = Color(0xFF0F172A),
    surface = Color(0xFFFFFFFF),
    onSurface = Color(0xFF0F172A),
    surfaceVariant = Color(0xFFEEF1F6),
    onSurfaceVariant = Color(0xFF475569),
    surfaceTint = Color(0xFF18181B),
    surfaceContainerLowest = Color(0xFFFFFFFF),
    surfaceContainerLow = Color(0xFFF8FAFC),
    surfaceContainer = Color(0xFFF1F5F9),
    surfaceContainerHigh = Color(0xFFE8EDF5),
    surfaceContainerHighest = Color(0xFFE2E8F0),
    outline = Color(0xFFCBD5E1),
    outlineVariant = Color(0xFFE2E8F0)
)

internal val DarkColors = darkColorScheme(
    primary = NightPrimary,
    onPrimary = Color(0xFF14120C),
    primaryContainer = NightPrimaryContainer,
    onPrimaryContainer = NightText,
    secondary = NightGold,
    onSecondary = NightBackground,
    secondaryContainer = NightGoldContainer,
    onSecondaryContainer = NightGoldOnContainer,
    tertiary = NightTertiary,
    onTertiary = Color(0xFF14120C),
    tertiaryContainer = NightTertiaryContainer,
    onTertiaryContainer = NightText,
    background = NightBackground,
    onBackground = NightText,
    surface = NightSurface,
    onSurface = NightText,
    surfaceVariant = NightSurfaceVariant,
    onSurfaceVariant = NightTextSoft,
    surfaceTint = NightPrimary,
    surfaceContainerLowest = NightBackground,
    surfaceContainerLow = NightSurfaceLow,
    surfaceContainer = NightSurface,
    surfaceContainerHigh = NightSurfaceVariant,
    surfaceContainerHighest = NightSurfaceHigh,
    outline = NightOutline,
    outlineVariant = NightOutlineVariant
)

// Titulares legibles sobre fondo oscuro sin depender de que primary sea claro.
val ColorScheme.heading: Color
    get() = if (background.luminance() < 0.5f) Color(0xFFF4F2EE) else Color(0xFF0F172A)
