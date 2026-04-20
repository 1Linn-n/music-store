package com.musicstore.android.ui.review

import android.content.Context
import android.net.Uri
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Star
import androidx.compose.material.icons.outlined.Star
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil.compose.AsyncImage
import org.koin.androidx.compose.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WriteReviewScreen(
    productId: String,
    onBack: () -> Unit,
    viewModel: WriteReviewViewModel = koinViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current

    val pickPhoto = rememberLauncherForActivityResult(
        ActivityResultContracts.GetContent(),
    ) { uri: Uri? ->
        if (uri != null) {
            val (bytes, name, mime) = readUri(context, uri) ?: return@rememberLauncherForActivityResult
            viewModel.uploadPhoto(bytes, name, mime)
        }
    }

    LaunchedEffect(state.success) {
        // Остаёмся на экране после создания — пользователь может добавить фото, потом назад.
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("Отзыв") },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Назад")
                    }
                },
            )
        },
    ) { padding ->
        Column(
            modifier = Modifier.fillMaxSize().padding(padding).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Text("Ваша оценка", style = MaterialTheme.typography.titleMedium)
            Row {
                for (i in 1..5) {
                    IconButton(onClick = { viewModel.onRating(i) }) {
                        if (i <= state.rating) {
                            Icon(Icons.Filled.Star, contentDescription = "$i", tint = Color(0xFFFFC107))
                        } else {
                            Icon(Icons.Outlined.Star, contentDescription = "$i")
                        }
                    }
                }
            }

            OutlinedTextField(
                value = state.text,
                onValueChange = viewModel::onText,
                label = { Text("Текст отзыва (необязательно)") },
                modifier = Modifier.fillMaxWidth().height(140.dp),
            )

            state.error?.let {
                Text(it, color = MaterialTheme.colorScheme.error)
            }

            if (state.reviewId == null) {
                Button(
                    onClick = { viewModel.submit(productId) },
                    enabled = !state.loading,
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    if (state.loading) CircularProgressIndicator(strokeWidth = 2.dp)
                    else Text("Опубликовать")
                }
            } else {
                Text(
                    "Отзыв опубликован. Можно добавить до 3 фото.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.primary,
                )
                OutlinedButton(
                    onClick = { pickPhoto.launch("image/*") },
                    enabled = !state.loading && state.uploadedPhotos.size < 3,
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Text(
                        if (state.uploadedPhotos.size >= 3) "Лимит фото достигнут"
                        else "Добавить фото (${state.uploadedPhotos.size}/3)",
                    )
                }
                if (state.uploadedPhotos.isNotEmpty()) {
                    Spacer(Modifier.height(8.dp))
                    LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        items(state.uploadedPhotos) { url ->
                            AsyncImage(
                                model = url,
                                contentDescription = null,
                                modifier = Modifier.height(96.dp),
                            )
                        }
                    }
                }
                Button(
                    onClick = onBack,
                    modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
                ) { Text("Готово") }
            }
        }
    }
}

private data class UriPayload(val bytes: ByteArray, val name: String, val mime: String)

private fun readUri(context: Context, uri: Uri): Triple<ByteArray, String, String>? {
    val resolver = context.contentResolver
    val mime = resolver.getType(uri) ?: "image/jpeg"
    val bytes = resolver.openInputStream(uri)?.use { it.readBytes() } ?: return null
    val ext = when (mime) {
        "image/png" -> "png"
        "image/webp" -> "webp"
        else -> "jpg"
    }
    return Triple(bytes, "review.$ext", mime)
}
