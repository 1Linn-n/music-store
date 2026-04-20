package com.musicstore.android.ui.product

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.layout.Row
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.ui.graphics.Color
import com.musicstore.shared.model.Review
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil.compose.AsyncImage
import org.koin.androidx.compose.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ProductDetailScreen(
    productId: String,
    onBack: () -> Unit,
    viewModel: ProductDetailViewModel = koinViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val scroll = remember { rememberScrollState() }

    LaunchedEffect(productId) { viewModel.load(productId) }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(state.product?.name ?: "Товар") },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Назад")
                    }
                },
            )
        },
    ) { padding ->
        when {
            state.loading -> {
                Box(modifier = Modifier.padding(padding).fillMaxSize(), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator()
                }
            }

            state.error != null -> {
                Box(modifier = Modifier.padding(padding).fillMaxSize(), contentAlignment = Alignment.Center) {
                    Text(state.error ?: "", color = MaterialTheme.colorScheme.error)
                }
            }

            else -> state.product?.let { p ->
                Column(
                    modifier = Modifier
                        .padding(padding)
                        .fillMaxSize()
                        .verticalScroll(scroll)
                        .padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    p.image_urls.firstOrNull()?.let { url ->
                        AsyncImage(
                            model = url,
                            contentDescription = p.name,
                            modifier = Modifier.fillMaxWidth().height(220.dp),
                        )
                    }
                    Text(p.name, style = MaterialTheme.typography.headlineSmall)
                    if (p.brand.isNotBlank()) {
                        Text(p.brand, style = MaterialTheme.typography.titleMedium)
                    }
                    if (p.reviews_count > 0) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Filled.Star, contentDescription = null, tint = Color(0xFFFFC107))
                            Spacer(Modifier.height(0.dp))
                            Text(
                                " ${"%.1f".format(p.rating)} · ${p.reviews_count} отзывов",
                                style = MaterialTheme.typography.bodyMedium,
                            )
                        }
                    }
                    Text("${p.price} ₽", style = MaterialTheme.typography.headlineMedium)
                    Text("Остаток: ${p.stock} шт.", style = MaterialTheme.typography.bodyMedium)
                    Text("SKU: ${p.sku}", style = MaterialTheme.typography.bodySmall)
                    if (p.description.isNotBlank()) {
                        Spacer(Modifier.height(4.dp))
                        Text(p.description, style = MaterialTheme.typography.bodyMedium)
                    }
                    Spacer(Modifier.height(12.dp))
                    Button(
                        onClick = { viewModel.addToCart() },
                        enabled = p.stock > 0 && !state.adding,
                        modifier = Modifier.fillMaxWidth(),
                    ) {
                        Text(
                            when {
                                state.adding -> "Добавляем…"
                                p.stock <= 0 -> "Нет в наличии"
                                else -> "В корзину"
                            },
                        )
                    }
                    state.addedMessage?.let {
                        Text(it, color = MaterialTheme.colorScheme.primary)
                    }

                    HorizontalDivider(modifier = Modifier.padding(vertical = 8.dp))
                    Text("Отзывы (${state.reviews.size})", style = MaterialTheme.typography.titleMedium)
                    if (state.reviewsLoading) {
                        CircularProgressIndicator(strokeWidth = 2.dp)
                    } else if (state.reviews.isEmpty()) {
                        Text(
                            "Отзывов пока нет",
                            style = MaterialTheme.typography.bodyMedium,
                            color = Color.Gray,
                        )
                    } else {
                        state.reviews.forEach { ReviewCard(it) }
                    }
                }
            }
        }
    }
}

@Composable
private fun ReviewCard(r: Review) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(modifier = Modifier.padding(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                repeat(r.rating) {
                    Icon(
                        Icons.Filled.Star,
                        contentDescription = null,
                        tint = Color(0xFFFFC107),
                        modifier = Modifier.height(16.dp),
                    )
                }
                Text(
                    "  ${r.author_name.ifBlank { "Покупатель" }}",
                    style = MaterialTheme.typography.bodySmall,
                    modifier = Modifier.padding(start = 6.dp),
                )
            }
            if (r.text.isNotBlank()) {
                Spacer(Modifier.height(4.dp))
                Text(r.text, style = MaterialTheme.typography.bodyMedium)
            }
            if (r.photo_urls.isNotEmpty()) {
                Spacer(Modifier.height(6.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    r.photo_urls.forEach { url ->
                        AsyncImage(
                            model = url,
                            contentDescription = null,
                            modifier = Modifier.height(64.dp),
                        )
                    }
                }
            }
        }
    }
}
