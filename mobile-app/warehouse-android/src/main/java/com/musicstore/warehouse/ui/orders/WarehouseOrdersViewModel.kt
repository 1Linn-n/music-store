package com.musicstore.warehouse.ui.orders

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.model.OrderSummary
import com.musicstore.shared.repository.OrderRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class WarehouseOrdersUiState(
    val items: List<OrderSummary> = emptyList(),
    val filter: String = "paid",
    val loading: Boolean = true,
    val error: String? = null,
)

/**
 * Склад работает с заказами в статусах paid → packed → shipped → delivered.
 * По умолчанию показываем paid — то, что нужно собрать.
 */
class WarehouseOrdersViewModel(
    private val orderRepo: OrderRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(WarehouseOrdersUiState())
    val state: StateFlow<WarehouseOrdersUiState> = _state.asStateFlow()

    init { reload() }

    fun setFilter(filter: String) {
        if (_state.value.filter == filter) return
        _state.update { it.copy(filter = filter) }
        reload()
    }

    fun reload() {
        val filter = _state.value.filter
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val page = orderRepo.listAdmin(status = filter, limit = 100)
                _state.update { it.copy(items = page.items, loading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка загрузки") }
            }
        }
    }
}
