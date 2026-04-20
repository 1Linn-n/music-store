package com.musicstore.android.ui.orders

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.model.OrderDetail
import com.musicstore.shared.model.OrderSummary
import com.musicstore.shared.repository.OrderRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class OrdersUiState(
    val items: List<OrderSummary> = emptyList(),
    val loading: Boolean = true,
    val error: String? = null,
)

class OrdersViewModel(private val orderRepo: OrderRepository) : ViewModel() {
    private val _state = MutableStateFlow(OrdersUiState())
    val state: StateFlow<OrdersUiState> = _state.asStateFlow()

    init { reload() }

    fun reload() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val page = orderRepo.list(limit = 50)
                _state.update { OrdersUiState(items = page.items, loading = false, error = null) }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка загрузки") }
            }
        }
    }
}

data class OrderDetailUiState(
    val order: OrderDetail? = null,
    val loading: Boolean = true,
    val error: String? = null,
    val cancelling: Boolean = false,
)

class OrderDetailViewModel(
    private val orderRepo: OrderRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(OrderDetailUiState())
    val state: StateFlow<OrderDetailUiState> = _state.asStateFlow()

    fun load(id: String) {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val o = orderRepo.get(id)
                _state.update { it.copy(order = o, loading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка загрузки") }
            }
        }
    }

    fun cancel() {
        val id = _state.value.order?.id ?: return
        _state.update { it.copy(cancelling = true) }
        viewModelScope.launch {
            try {
                orderRepo.cancel(id)
                load(id)
            } catch (e: Exception) {
                _state.update { it.copy(cancelling = false, error = e.message ?: "Не удалось отменить") }
            }
        }
    }
}
