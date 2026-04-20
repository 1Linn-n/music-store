package com.musicstore.shared.auth

import com.musicstore.shared.storage.TokenStorage
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

/**
 * Потокобезопасный держатель сессии. Токены в памяти + персистентное хранилище.
 * HttpClientFactory читает текущий access через tokenProvider().
 *
 * Роль (customer/warehouse/admin) нужна для ветвления навигации после логина (US 3.4).
 * При холодном старте приложения она неизвестна — её подхватит первый вызов /me().
 */
class AuthSession(private val storage: TokenStorage) {
    private val _authenticated = MutableStateFlow(storage.loadAccessToken() != null)
    val authenticated: StateFlow<Boolean> = _authenticated.asStateFlow()

    private val _role = MutableStateFlow<String?>(null)
    val role: StateFlow<String?> = _role.asStateFlow()

    @Volatile
    private var accessInMemory: String? = storage.loadAccessToken()

    @Volatile
    private var refreshInMemory: String? = storage.loadRefreshToken()

    fun currentAccessToken(): String? = accessInMemory

    fun currentRefreshToken(): String? = refreshInMemory

    fun setTokens(access: String, refresh: String) {
        accessInMemory = access
        refreshInMemory = refresh
        storage.saveAccessToken(access)
        storage.saveRefreshToken(refresh)
        _authenticated.value = true
    }

    fun setRole(role: String?) {
        _role.value = role
    }

    fun clear() {
        accessInMemory = null
        refreshInMemory = null
        _role.value = null
        storage.clear()
        _authenticated.value = false
    }
}
