package com.musicstore.shared.repository

import com.musicstore.shared.api.AuthApi
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.model.AuthResponse
import com.musicstore.shared.model.LoginRequest
import com.musicstore.shared.model.RegisterRequest
import com.musicstore.shared.model.User

class AuthRepository(
    private val api: AuthApi,
    private val session: AuthSession,
) {
    suspend fun register(email: String, password: String, fullName: String, phone: String): User {
        val resp: AuthResponse = api.register(
            RegisterRequest(email = email, password = password, full_name = fullName, phone = phone),
        )
        session.setTokens(resp.tokens.access_token, resp.tokens.refresh_token)
        session.setRole(resp.user.role)
        return resp.user
    }

    suspend fun login(email: String, password: String): User {
        val resp: AuthResponse = api.login(LoginRequest(email = email, password = password))
        session.setTokens(resp.tokens.access_token, resp.tokens.refresh_token)
        session.setRole(resp.user.role)
        return resp.user
    }

    suspend fun me(): User {
        val u = api.me().user
        session.setRole(u.role)
        return u
    }

    suspend fun logout() {
        runCatching { api.logout() }
        session.clear()
    }
}
