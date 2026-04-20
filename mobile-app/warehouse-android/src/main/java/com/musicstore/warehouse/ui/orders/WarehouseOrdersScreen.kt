package com.musicstore.warehouse.ui.orders

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.musicstore.shared.model.OrderSummary
import org.koin.androidx.compose.koinViewModel

private val STATUSES = listOf("paid", "packed", "shipped", "delivered", "cancelled")

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WarehouseOrdersScreen(
    onOpenOrder: (String) -> Unit,
    onLogout: () -> Unit,
    viewModel: WarehouseOrdersViewModel = koinViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("Склад · Заказы") },
                actions = {
                    IconButton(onClick = { viewModel.reload() }) {
                        Icon(Icons.Default.Refresh, contentDescription = "Обновить")
                    }
                    TextButton(onClick = onLogout) { Text("Выйти") }
                },
            )
        },
    ) { padding ->
        Column(modifier = Modifier.padding(padding).fillMaxSize()) {
            LazyRow(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                items(STATUSES) { s ->
                    FilterChip(
                        selected = state.filter == s,
                        onClick = { viewModel.setFilter(s) },
                        label = { Text(localizeStatus(s)) },
                        colors = FilterChipDefaults.filterChipColors(),
                    )
                }
            }
            Box(modifier = Modifier.fillMaxSize()) {
                when {
                    state.loading -> {
                        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                            CircularProgressIndicator()
                        }
                    }
                    state.error != null -> {
                        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                            Text(state.error ?: "", color = MaterialTheme.colorScheme.error)
                        }
                    }
                    state.items.isEmpty() -> {
                        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                            Text("Нет заказов в статусе «${localizeStatus(state.filter)}»")
                        }
                    }
                    else -> {
                        LazyColumn(
                            modifier = Modifier.fillMaxSize().padding(12.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            items(state.items, key = { it.id }) { o ->
                                OrderRow(o, onClick = { onOpenOrder(o.id) })
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun OrderRow(order: OrderSummary, onClick: () -> Unit) {
    Card(modifier = Modifier.fillMaxWidth().clickable(onClick = onClick)) {
        Column(modifier = Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                Text("№ ${order.id.take(8)}", style = MaterialTheme.typography.titleSmall)
                Text(localizeStatus(order.status), style = MaterialTheme.typography.labelLarge)
            }
            if (order.customer_name.isNotBlank()) {
                Text("Получатель: ${order.customer_name}", style = MaterialTheme.typography.bodyMedium)
            }
            Text("${order.total.toInt()} ₽", style = MaterialTheme.typography.titleMedium)
            Text(order.created_at.take(19).replace('T', ' '), style = MaterialTheme.typography.bodySmall)
        }
    }
}

internal fun localizeStatus(status: String): String = when (status) {
    "pending"   -> "Ожидают оплаты"
    "paid"      -> "Оплачены"
    "packed"    -> "Собраны"
    "shipped"   -> "Отправлены"
    "delivered" -> "Доставлены"
    "cancelled" -> "Отменены"
    else -> status
}
