package com.musicstore.warehouse.ui.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.repository.AuthRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class WarehouseLoginUiState(
    val email: String = "",
    val password: String = "",
    val loading: Boolean = false,
    val error: String? = null,
    val success: Boolean = false,
)

/**
 * Логин для сотрудника склада. Если роль пользователя != "warehouse" —
 * сессия очищается, показывается ошибка. Это отсекает клиентов,
 * случайно установивших warehouse-apk (US 3.4).
 */
class WarehouseLoginViewModel(
    private val authRepo: AuthRepository,
) : ViewModel() {
    private val _state = MutableStateFlow(WarehouseLoginUiState())
    val state: StateFlow<WarehouseLoginUiState> = _state.asStateFlow()

    fun onEmail(v: String) = _state.update { it.copy(email = v, error = null) }
    fun onPassword(v: String) = _state.update { it.copy(password = v, error = null) }

    fun submit() {
        val s = _state.value
        if (s.email.isBlank() || s.password.isBlank()) {
            _state.update { it.copy(error = "Заполните email и пароль") }
            return
        }
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val user = authRepo.login(s.email.trim(), s.password)
                if (user.role != "warehouse") {
                    authRepo.logout()
                    _state.update {
                        it.copy(
                            loading = false,
                            error = "Этот аккаунт не для склада. Используйте другое приложение.",
                        )
                    }
                    return@launch
                }
                _state.update { it.copy(loading = false, success = true) }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка входа") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }
}
