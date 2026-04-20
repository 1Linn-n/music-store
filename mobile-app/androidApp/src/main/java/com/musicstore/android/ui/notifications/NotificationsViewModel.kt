package com.musicstore.android.ui.notifications

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.model.Notification
import com.musicstore.shared.repository.NotificationRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class NotificationsUiState(
    val items: List<Notification> = emptyList(),
    val loading: Boolean = false,
    val error: String? = null,
)

class NotificationsViewModel(
    private val repo: NotificationRepository,
) : ViewModel() {

    private val _state = MutableStateFlow(NotificationsUiState(loading = true))
    val state: StateFlow<NotificationsUiState> = _state.asStateFlow()

    init { load() }

    fun load() {
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val page = repo.list(limit = 50)
                _state.update { it.copy(items = page.items, loading = false) }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка загрузки") }
            }
        }
    }

    fun markRead(id: String) {
        viewModelScope.launch {
            runCatching { repo.markRead(id) }
            load()
        }
    }

    fun markAllRead() {
        viewModelScope.launch {
            runCatching { repo.markAllRead() }
            load()
        }
    }
}
