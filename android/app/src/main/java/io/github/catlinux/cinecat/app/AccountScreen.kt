package io.github.catlinux.cinecat.app

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import io.github.catlinux.cinecat.app.update.AccountUpdateSection
import io.github.catlinux.cinecat.app.update.AppUpdater
import io.github.catlinux.cinecat.core.data.SessionRepository
import io.github.catlinux.cinecat.core.data.SessionState
import io.github.catlinux.cinecat.ui.common.theme.heading
import kotlinx.coroutines.launch

@Composable
fun AccountScreen(
    repository: SessionRepository,
    session: SessionState.SignedIn,
    updater: AppUpdater,
    deviceProfileViewModel: DeviceProfileViewModel,
    isTelevision: Boolean,
    onBack: () -> Unit,
    onOpenDownloads: (() -> Unit)?,
    onChangeServer: () -> Unit
) {
    val scope = rememberCoroutineScope()
    val server = session.server.toString().removeSuffix("/")
    val updateFocusRequester = remember { FocusRequester() }
    val deviceProfileState by deviceProfileViewModel.state.collectAsState()
    val showDeviceProfile = deviceProfileState is DeviceProfileUiState.Ready ||
        deviceProfileState is DeviceProfileUiState.Error

    LaunchedEffect(isTelevision) {
        if (isTelevision) {
            withFrameNanos { }
            runCatching { updateFocusRequester.requestFocus() }
        }
    }

    Box(
        modifier = Modifier.fillMaxSize(),
        contentAlignment = Alignment.TopCenter
    ) {
        if (isTelevision) {
            TextButton(
                onClick = onBack,
                modifier = Modifier
                    .align(Alignment.TopStart)
                    .padding(16.dp)
                    .focusRing(RoundedCornerShape(8.dp))
            ) {
                Text(stringResource(R.string.back))
            }
            Row(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(start = 64.dp, end = 64.dp, top = 64.dp, bottom = 16.dp),
                horizontalArrangement = Arrangement.spacedBy(48.dp),
                verticalAlignment = Alignment.Top
            ) {
                AccountCard(modifier = Modifier.weight(1f)) {
                    Text(
                        text = stringResource(R.string.account_title),
                        style = MaterialTheme.typography.headlineMedium,
                        color = MaterialTheme.colorScheme.heading
                    )
                    Text(
                        text = stringResource(R.string.home_signed_in_as, session.user),
                        style = MaterialTheme.typography.titleMedium
                    )
                    Text(
                        text = stringResource(R.string.home_server, server),
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    Spacer(Modifier.height(8.dp))
                    SecondaryActionButton(
                        isTelevision = true,
                        fillWidth = false,
                        label = stringResource(R.string.home_logout),
                        onClick = { scope.launch { repository.logout() } }
                    )
                    SecondaryActionButton(
                        isTelevision = true,
                        fillWidth = false,
                        label = stringResource(R.string.home_change_server),
                        onClick = onChangeServer
                    )
                    Spacer(Modifier.height(8.dp))
                    Text(
                        text = stringResource(R.string.account_tmdb_attribution),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                Column(
                    modifier = Modifier
                        .weight(1f)
                        .verticalScroll(rememberScrollState()),
                    verticalArrangement = Arrangement.spacedBy(24.dp)
                ) {
                    AccountCard(modifier = Modifier.fillMaxWidth()) {
                        AccountUpdateSection(
                            updater = updater,
                            isTelevision = true,
                            initialFocusRequester = updateFocusRequester
                        )
                    }
                    if (showDeviceProfile) {
                        AccountCard(modifier = Modifier.fillMaxWidth()) {
                            DeviceProfileSection(
                                viewModel = deviceProfileViewModel,
                                isTelevision = true
                            )
                        }
                    }
                }
            }
        } else {
            Column(
                modifier = Modifier
                    .widthIn(max = 560.dp)
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 24.dp, vertical = 16.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    TextButton(onClick = onBack) {
                        Text(stringResource(R.string.back))
                    }
                    Spacer(Modifier.weight(1f))
                    Text(
                        text = stringResource(R.string.account_title),
                        style = MaterialTheme.typography.titleLarge
                    )
                }
                Text(
                    text = stringResource(R.string.app_name),
                    style = MaterialTheme.typography.displayLarge,
                    color = MaterialTheme.colorScheme.heading
                )
                AccountCard(modifier = Modifier.fillMaxWidth()) {
                    Text(
                        text = stringResource(R.string.home_signed_in_as, session.user),
                        style = MaterialTheme.typography.titleLarge,
                        color = MaterialTheme.colorScheme.heading,
                        textAlign = TextAlign.Center,
                        modifier = Modifier.fillMaxWidth()
                    )
                    Text(
                        text = stringResource(R.string.home_server, server),
                        style = MaterialTheme.typography.bodyLarge,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        textAlign = TextAlign.Center,
                        modifier = Modifier.fillMaxWidth()
                    )
                    Spacer(Modifier.height(8.dp))
                    if (onOpenDownloads != null) {
                        SecondaryActionButton(
                            isTelevision = false,
                            label = stringResource(R.string.downloads_title),
                            modifier = Modifier.fillMaxWidth(),
                            onClick = onOpenDownloads
                        )
                    }
                    PrimaryActionButton(
                        isTelevision = false,
                        label = stringResource(R.string.home_logout),
                        modifier = Modifier.fillMaxWidth(),
                        onClick = { scope.launch { repository.logout() } }
                    )
                    SecondaryActionButton(
                        isTelevision = false,
                        label = stringResource(R.string.home_change_server),
                        modifier = Modifier.fillMaxWidth(),
                        onClick = onChangeServer
                    )
                    Text(
                        text = stringResource(R.string.account_tmdb_attribution),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        textAlign = TextAlign.Center,
                        modifier = Modifier.fillMaxWidth()
                    )
                }
                AccountCard(modifier = Modifier.fillMaxWidth()) {
                    AccountUpdateSection(updater = updater, isTelevision = false)
                }
                if (showDeviceProfile) {
                    AccountCard(modifier = Modifier.fillMaxWidth()) {
                        DeviceProfileSection(
                            viewModel = deviceProfileViewModel,
                            isTelevision = false
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun AccountCard(
    modifier: Modifier = Modifier,
    content: @Composable ColumnScope.() -> Unit
) {
    Surface(
        modifier = modifier,
        shape = RoundedCornerShape(14.dp),
        color = MaterialTheme.colorScheme.surfaceContainer,
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant)
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
            content = content
        )
    }
}
