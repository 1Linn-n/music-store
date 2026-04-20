package com.musicstore.android.ui.product

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.model.Product
import com.musicstore.shared.model.Review
import com.musicstore.shared.repository.CartRepository
import com.musicstore.shared.repository.CatalogRepository
import com.musicstore.shared.repository.ReviewRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class ProductDetailUiState(
    val product: Product? = null,
    val loading: Boolean = true,
    val error: String? = null,
    val adding: Boolean = false,
    val addedMessage: String? = null,
    val reviews: List<Review> = emptyList(),
    val reviewsLoading: Boolean = false,
)

class ProductDetailViewModel(
    private val catalogRepo: CatalogRepository,
    private val cartRepo: CartRepository,
    private val reviewRepo: ReviewRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(ProductDetailUiState())
    val state: StateFlow<ProductDetailUiState> = _state.asStateFlow()

    fun load(id: String) {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val p = catalogRepo.product(id)
                _state.update { it.copy(product = p, loading = false) }
                loadReviews(id)
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Товар не найден") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }

    private fun loadReviews(id: String) {
        _state.update { it.copy(reviewsLoading = true) }
        viewModelScope.launch {
            try {
                val page = reviewRepo.byProduct(id, limit = 20)
                _state.update { it.copy(reviews = page.items, reviewsLoading = false) }
            } catch (_: Exception) {
                _state.update { it.copy(reviewsLoading = false) }
            }
        }
    }

    fun addToCart() {
        val product = _state.value.product ?: return
        _state.update { it.copy(adding = true, addedMessage = null, error = null) }
        viewModelScope.launch {
            try {
                cartRepo.add(product.id, qty = 1)
                _state.update { it.copy(adding = false, addedMessage = "Добавлено в корзину") }
            } catch (e: ApiException) {
                _state.update { it.copy(adding = false, error = e.message ?: "Не удалось добавить") }
            } catch (e: Exception) {
                _state.update { it.copy(adding = false, error = "Сеть недоступна") }
            }
        }
    }

    fun dismissMessage() {
        _state.update { it.copy(addedMessage = null, error = null) }
    }
}
