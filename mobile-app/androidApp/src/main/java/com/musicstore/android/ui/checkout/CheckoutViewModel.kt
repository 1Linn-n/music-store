package com.musicstore.android.ui.checkout

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.model.CartView
import com.musicstore.shared.model.CreateOrderRequest
import com.musicstore.shared.model.OrderDetail
import com.musicstore.shared.model.Payment
import com.musicstore.shared.repository.CartRepository
import com.musicstore.shared.repository.OrderRepository
import com.musicstore.shared.repository.PaymentRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject

data class CheckoutUiState(
    val cart: CartView = CartView(),
    val deliveryMethod: String = "courier",
    val addressLine: String = "",
    val customerName: String = "",
    val customerPhone: String = "",
    val notes: String = "",
    val loading: Boolean = true,
    val placing: Boolean = false,
    val error: String? = null,
    val order: OrderDetail? = null,
    val payment: Payment? = null,
)

class CheckoutViewModel(
    private val cartRepo: CartRepository,
    private val orderRepo: OrderRepository,
    private val paymentRepo: PaymentRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(CheckoutUiState())
    val state: StateFlow<CheckoutUiState> = _state.asStateFlow()

    init { load() }

    fun load() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val cart = cartRepo.cart()
                _state.update { it.copy(cart = cart, loading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = e.message ?: "Не удалось загрузить корзину") }
            }
        }
    }

    fun setDelivery(method: String) = _state.update { it.copy(deliveryMethod = method) }
    fun setAddress(v: String) = _state.update { it.copy(addressLine = v) }
    fun setName(v: String) = _state.update { it.copy(customerName = v) }
    fun setPhone(v: String) = _state.update { it.copy(customerPhone = v) }
    fun setNotes(v: String) = _state.update { it.copy(notes = v) }

    fun place() {
        val s = _state.value
        if (s.cart.items.isEmpty()) return
        if (s.customerName.isBlank() || s.customerPhone.isBlank()) {
            _state.update { it.copy(error = "Укажите имя и телефон получателя.") }
            return
        }
        _state.update { it.copy(placing = true, error = null) }
        viewModelScope.launch {
            try {
                val address = buildJsonObject {
                    put("line", JsonPrimitive(s.addressLine))
                }
                val req = CreateOrderRequest(
                    delivery_method = s.deliveryMethod,
                    delivery_address = address,
                    customer_name = s.customerName,
                    customer_phone = s.customerPhone,
                    notes = s.notes,
                )
                val order = orderRepo.create(req)
                val payment = paymentRepo.create(order.id)
                _state.update { it.copy(placing = false, order = order, payment = payment) }
            } catch (e: ApiException) {
                _state.update { it.copy(placing = false, error = e.message ?: "Не удалось оформить заказ") }
            } catch (e: Exception) {
                _state.update { it.copy(placing = false, error = "Сеть недоступна") }
            }
        }
    }
}
