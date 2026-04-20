package com.musicstore.warehouse.ui.orders

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.musicstore.shared.model.OrderDetail
import com.musicstore.shared.model.OrderItem
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.jsonPrimitive
import org.koin.androidx.compose.koinViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WarehouseOrderDetailScreen(
    orderId: String,
    onBack: () -> Unit,
    viewModel: WarehouseOrderDetailViewModel = koinViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()

    LaunchedEffect(orderId) { viewModel.load(orderId) }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("Заказ") },
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Назад")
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
                state.order != null -> {
                    OrderBody(
                        order = state.order!!,
                        updating = state.updating,
                        error = state.error,
                        onUpdate = viewModel::updateStatus,
                    )
                }
                state.error != null -> {
                    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                        Text(state.error ?: "", color = MaterialTheme.colorScheme.error)
                    }
                }
            }
        }
    }
}

@Composable
private fun OrderBody(
    order: OrderDetail,
    updating: Boolean,
    error: String?,
    onUpdate: (String) -> Unit,
) {
    LazyColumn(
        modifier = Modifier.fillMaxSize().padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            Card(modifier = Modifier.fillMaxWidth()) {
                Column(
                    modifier = Modifier.padding(12.dp),
                    verticalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    Text("№ ${order.id.take(8)}", style = MaterialTheme.typography.titleMedium)
                    Text("Статус: ${localizeStatus(order.status)}",
                        style = MaterialTheme.typography.titleSmall)
                    Text("Сумма: ${order.total.toInt()} ₽",
                        style = MaterialTheme.typography.titleMedium)
                    Text("Доставка: ${localizeDelivery(order.delivery_method)}")
                    val addr = (order.delivery_address as? JsonObject)
                        ?.get("line")?.jsonPrimitive?.contentOrNull().orEmpty()
                    if (addr.isNotBlank()) Text("Адрес: $addr")
                    if (order.customer_name.isNotBlank()) Text("Получатель: ${order.customer_name}")
                    if (order.customer_phone.isNotBlank()) Text("Телефон: ${order.customer_phone}")
                    if (order.notes.isNotBlank()) Text("Комментарий: ${order.notes}")
                    if (order.created_at.isNotBlank()) Text("Создан: ${order.created_at.take(19).replace('T',' ')}")
                }
            }
        }
        item { Text("Товары", style = MaterialTheme.typography.titleSmall) }
        items(order.items, key = { it.id }) { item -> OrderItemRow(item) }
        item { HorizontalDivider() }
        val next = nextStatus(order.status)
        if (next != null) {
            item {
                Button(
                    onClick = { onUpdate(next) },
                    enabled = !updating,
                    modifier = Modifier.fillMaxWidth(),
                ) { Text(if (updating) "Сохраняем…" else transitionLabel(order.status, next)) }
            }
        }
        if (error != null) {
            item {
                Text(error, color = MaterialTheme.colorScheme.error)
            }
        }
    }
}

@Composable
private fun OrderItemRow(item: OrderItem) {
    Card(modifier = Modifier.fillMaxWidth()) {
        Column(modifier = Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(item.name, style = MaterialTheme.typography.bodyLarge)
            if (item.brand.isNotBlank()) {
                Text(item.brand, style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Text("SKU: ${item.sku}", style = MaterialTheme.typography.bodySmall)
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
            ) {
                Text("${item.price.toInt()} ₽ × ${item.qty}")
                Text("${(item.price * item.qty).toInt()} ₽",
                    style = MaterialTheme.typography.titleSmall)
            }
        }
    }
}

private fun nextStatus(current: String): String? = when (current) {
    "paid"    -> "packed"
    "packed"  -> "shipped"
    "shipped" -> "delivered"
    else -> null
}

private fun transitionLabel(from: String, to: String): String = when (to) {
    "packed"    -> "Собрано"
    "shipped"   -> "Отправить"
    "delivered" -> "Доставлено"
    else -> "$from → $to"
}

private fun localizeDelivery(method: String): String = when (method) {
    "courier" -> "Курьер"
    "pickup"  -> "Самовывоз"
    "post"    -> "Почта"
    else -> method
}

private fun JsonPrimitive.contentOrNull(): String? = if (isString) content else null
