package com.musicstore.android.ui.register

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.repository.AuthRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class RegisterUiState(
    val email: String = "",
    val password: String = "",
    val fullName: String = "",
    val phone: String = "",
    val loading: Boolean = false,
    val error: String? = null,
    val success: Boolean = false,
)

class RegisterViewModel(private val authRepo: AuthRepository) : ViewModel() {
    private val _state = MutableStateFlow(RegisterUiState())
    val state: StateFlow<RegisterUiState> = _state.asStateFlow()

    fun onEmail(v: String) = _state.update { it.copy(email = v, error = null) }
    fun onPassword(v: String) = _state.update { it.copy(password = v, error = null) }
    fun onFullName(v: String) = _state.update { it.copy(fullName = v) }
    fun onPhone(v: String) = _state.update { it.copy(phone = v) }

    fun submit() {
        val s = _state.value
        if (s.email.isBlank() || s.password.length < 8) {
            _state.update { it.copy(error = "Email обязателен, пароль — от 8 символов") }
            return
        }
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                authRepo.register(
                    email = s.email.trim(),
                    password = s.password,
                    fullName = s.fullName.trim(),
                    phone = s.phone.trim(),
                )
                _state.update { it.copy(loading = false, success = true) }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка регистрации") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }
}
