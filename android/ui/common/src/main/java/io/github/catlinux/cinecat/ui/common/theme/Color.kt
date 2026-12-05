package io.github.catlinux.cinecat.ui.common.theme

import androidx.compose.material3.ColorScheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance

internal val Cream = Color(0xFFFBF7EE)
internal val CreamLight = Color(0xFFFFFDF8)
internal val CreamSoft = Color(0xFFF3ECDD)
internal val CreamContainer = Color(0xFFF6EFE2)
internal val CreamContainerHigh = Color(0xFFEFE6D5)
internal val CreamContainerHighest = Color(0xFFE8DEC9)
internal val Maroon = Color(0xFF5A1A1F)
internal val MaroonDark = Color(0xFF3A1013)
internal val Gold = Color(0xFFC99A2E)
internal val GoldSoft = Color(0xFFF2E2B8)
internal val Orange = Color(0xFFA64618)
internal val OrangeSoft = Color(0xFFF4D3BD)
internal val Ink = Color(0xFF2B1719)
internal val InkSoft = Color(0xFF6B4442)
internal val TextOnDark = Color(0xFFFDF7EA)
internal val Line = Color(0xFFD8CBB8)
internal val LineSoft = Color(0xFFE6DCC9)

internal val NightBackground = Color(0xFF120D0E)
internal val NightSurface = Color(0xFF1C1416)
internal val NightSurfaceVariant = Color(0xFF261B1E)
internal val NightSurfaceLow = Color(0xFF181113)
internal val NightSurfaceHigh = Color(0xFF322327)
internal val NightPrimary = Color(0xFF8C2D36)
internal val NightPrimaryContainer = Color(0xFF5A1A1F)
internal val NightGold = Color(0xFFE0B54A)
internal val NightGoldContainer = Color(0xFF3D3018)
internal val NightGoldOnContainer = Color(0xFFF5DF9E)
internal val NightTertiary = Color(0xFFFFD27A)
internal val NightTertiaryContainer = Color(0xFF5C2A14)
internal val NightText = Color(0xFFF4E6D2)
internal val NightTextSoft = Color(0xFFC6AB99)
internal val NightOutline = Color(0xFF594549)
internal val NightOutlineVariant = Color(0xFF3B2B2F)

// Sin superficies y contenedores propios Material rellena con su paleta base
// (lila y rosa), que asoma en la pastilla del menú lateral y en los diálogos.
internal val LightColors = lightColorScheme(
    primary = Maroon,
    onPrimary = TextOnDark,
    primaryContainer = MaroonDark,
    onPrimaryContainer = TextOnDark,
    secondary = Gold,
    onSecondary = Ink,
    secondaryContainer = GoldSoft,
    onSecondaryContainer = Maroon,
    tertiary = Orange,
    onTertiary = TextOnDark,
    tertiaryContainer = OrangeSoft,
    onTertiaryContainer = MaroonDark,
    background = Cream,
    onBackground = Ink,
    surface = CreamLight,
    onSurface = Ink,
    surfaceVariant = CreamSoft,
    onSurfaceVariant = InkSoft,
    surfaceTint = Maroon,
    surfaceContainerLowest = CreamLight,
    surfaceContainerLow = Cream,
    surfaceContainer = CreamContainer,
    surfaceContainerHigh = CreamContainerHigh,
    surfaceContainerHighest = CreamContainerHighest,
    outline = Line,
    outlineVariant = LineSoft
)

internal val DarkColors = darkColorScheme(
    primary = NightPrimary,
    onPrimary = TextOnDark,
    primaryContainer = NightPrimaryContainer,
    onPrimaryContainer = TextOnDark,
    secondary = NightGold,
    onSecondary = NightBackground,
    secondaryContainer = NightGoldContainer,
    onSecondaryContainer = NightGoldOnContainer,
    tertiary = NightTertiary,
    onTertiary = NightBackground,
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

// Titulares legibles sobre fondo oscuro sin depender de que primary sea claro:
// el burdeos de Marquesina Noir no tiene contraste suficiente como texto.
val ColorScheme.heading: Color
    get() = if (background.luminance() < 0.5f) Color(0xFFF6EAD9) else Maroon
