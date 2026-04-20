package com.musicstore.warehouse.ui.orders

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.model.OrderDetail
import com.musicstore.shared.repository.OrderRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class WarehouseOrderDetailUiState(
    val order: OrderDetail? = null,
    val loading: Boolean = true,
    val error: String? = null,
    val updating: Boolean = false,
)

class WarehouseOrderDetailViewModel(
    private val orderRepo: OrderRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(WarehouseOrderDetailUiState())
    val state: StateFlow<WarehouseOrderDetailUiState> = _state.asStateFlow()

    fun load(id: String) {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val o = orderRepo.get(id)
                _state.update { it.copy(order = o, loading = false) }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Заказ не найден") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }

    fun updateStatus(next: String) {
        val id = _state.value.order?.id ?: return
        _state.update { it.copy(updating = true, error = null) }
        viewModelScope.launch {
            try {
                val o = orderRepo.updateStatus(id, next)
                _state.update { it.copy(order = o, updating = false) }
            } catch (e: ApiException) {
                _state.update { it.copy(updating = false, error = e.message ?: "Не удалось обновить статус") }
            } catch (e: Exception) {
                _state.update { it.copy(updating = false, error = "Сеть недоступна") }
            }
        }
    }
}
