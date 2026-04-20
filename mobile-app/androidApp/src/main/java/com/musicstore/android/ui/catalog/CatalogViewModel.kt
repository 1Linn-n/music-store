package com.musicstore.android.ui.catalog

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.model.Category
import com.musicstore.shared.model.Product
import com.musicstore.shared.repository.CatalogRepository
import com.musicstore.shared.repository.NotificationRepository
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class CatalogUiState(
    val categories: List<Category> = emptyList(),
    val products: List<Product> = emptyList(),
    val selectedCategory: Category? = null,
    val query: String = "",
    val loading: Boolean = false,
    val error: String? = null,
    val unreadCount: Int = 0,
)

class CatalogViewModel(
    private val catalogRepo: CatalogRepository,
    private val authSession: AuthSession,
    private val notificationRepo: NotificationRepository,
) : ViewModel() {

    private val _state = MutableStateFlow(CatalogUiState(loading = true))
    val state: StateFlow<CatalogUiState> = _state.asStateFlow()

    private var searchJob: Job? = null

    init {
        load()
        refreshUnread()
    }

    fun refreshUnread() {
        viewModelScope.launch {
            runCatching { notificationRepo.unreadCount() }
                .onSuccess { n -> _state.update { it.copy(unreadCount = n) } }
        }
    }

    fun load() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val cats = catalogRepo.categories()
                val prods = catalogRepo.products(
                    query = _state.value.query.ifBlank { null },
                    categoryId = _state.value.selectedCategory?.id,
                )
                _state.update { it.copy(categories = cats, products = prods.items, loading = false) }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка каталога") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }

    fun onQueryChange(q: String) {
        _state.update { it.copy(query = q) }
        searchJob?.cancel()
        searchJob = viewModelScope.launch {
            delay(350)
            reloadProducts()
        }
    }

    fun onCategorySelect(c: Category?) {
        _state.update { it.copy(selectedCategory = c) }
        reloadProducts()
    }

    fun logout() {
        authSession.clear()
    }

    private fun reloadProducts() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val prods = catalogRepo.products(
                    query = _state.value.query.ifBlank { null },
                    categoryId = _state.value.selectedCategory?.id,
                )
                _state.update { it.copy(products = prods.items, loading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка загрузки") }
            }
        }
    }
}
