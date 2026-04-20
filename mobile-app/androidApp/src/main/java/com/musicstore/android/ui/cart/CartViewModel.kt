package com.musicstore.android.ui.cart

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.model.CartView
import com.musicstore.shared.repository.CartRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class CartUiState(
    val cart: CartView = CartView(),
    val loading: Boolean = true,
    val error: String? = null,
)

class CartViewModel(private val cartRepo: CartRepository) : ViewModel() {
    private val _state = MutableStateFlow(CartUiState())
    val state: StateFlow<CartUiState> = _state.asStateFlow()

    init { reload() }

    fun reload() = perform { cartRepo.cart() }
    fun setQty(productId: String, qty: Int) = perform { cartRepo.setQty(productId, qty) }
    fun remove(productId: String) = perform { cartRepo.remove(productId) }
    fun clear() = perform { cartRepo.clear() }

    private fun perform(block: suspend () -> CartView) {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val cart = block()
                _state.update { CartUiState(cart = cart, loading = false, error = null) }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }
}
