package com.musicstore.android.ui.checkout

import android.content.Intent
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.core.net.toUri
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import org.koin.androidx.compose.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CheckoutScreen(
    onBack: () -> Unit,
    onDone: () -> Unit,
    viewModel: CheckoutViewModel = koinViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val scroll = remember { rememberScrollState() }

    LaunchedEffect(state.payment) {
        val url = state.payment?.confirm_url
        if (!url.isNullOrBlank()) {
            context.startActivity(Intent(Intent.ACTION_VIEW, url.toUri()))
            onDone()
        }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("Оформление заказа") },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.Default.ArrowBack, contentDescription = "Назад")
                    }
                },
            )
        },
    ) { padding ->
        Box(modifier = Modifier.padding(padding).fillMaxSize()) {
            when {
                state.loading -> {
                    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator()
                    }
                }
                state.cart.items.isEmpty() -> {
                    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                        Text("Корзина пуста.")
                    }
                }
                else -> {
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .verticalScroll(scroll)
                            .padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                    ) {
                        Text("Товаров: ${state.cart.quantity}",
                            style = MaterialTheme.typography.titleMedium)
                        Text("Сумма: ${state.cart.total.toInt()} ₽",
                            style = MaterialTheme.typography.titleLarge)
                        HorizontalDivider()

                        Text("Способ доставки", style = MaterialTheme.typography.titleSmall)
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            DeliveryChip("courier", "Курьер", state.deliveryMethod, viewModel::setDelivery)
                            DeliveryChip("pickup",  "Самовывоз", state.deliveryMethod, viewModel::setDelivery)
                            DeliveryChip("post",    "Почта",   state.deliveryMethod, viewModel::setDelivery)
                        }

                        OutlinedTextField(
                            value = state.addressLine,
                            onValueChange = viewModel::setAddress,
                            label = { Text("Адрес (или пункт выдачи)") },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true,
                        )
                        OutlinedTextField(
                            value = state.customerName,
                            onValueChange = viewModel::setName,
                            label = { Text("Имя получателя") },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true,
                        )
                        OutlinedTextField(
                            value = state.customerPhone,
                            onValueChange = viewModel::setPhone,
                            label = { Text("Телефон") },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true,
                        )
                        OutlinedTextField(
                            value = state.notes,
                            onValueChange = viewModel::setNotes,
                            label = { Text("Комментарий к заказу") },
                            modifier = Modifier.fillMaxWidth(),
                            minLines = 2,
                        )

                        state.error?.let {
                            Text(it, color = MaterialTheme.colorScheme.error)
                        }

                        Button(
                            onClick = { viewModel.place() },
                            enabled = !state.placing,
                            modifier = Modifier.fillMaxWidth(),
                        ) {
                            Text(if (state.placing) "Оформляем…" else "Оформить и оплатить")
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun DeliveryChip(
    value: String,
    label: String,
    selected: String,
    onSelect: (String) -> Unit,
) {
    FilterChip(
        selected = selected == value,
        onClick = { onSelect(value) },
        label = { Text(label) },
    )
}
