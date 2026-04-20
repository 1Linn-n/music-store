package com.musicstore.shared.model

import kotlinx.serialization.Serializable

@Serializable
data class TokenPair(
    val access_token: String,
    val refresh_token: String,
    val expires_in: Int,
)

@Serializable
data class AuthResponse(
    val user: User,
    val tokens: TokenPair,
)

@Serializable
data class RegisterRequest(
    val email: String,
    val password: String,
    val full_name: String = "",
    val phone: String = "",
)

@Serializable
data class LoginRequest(
    val email: String,
    val password: String,
)

@Serializable
data class RefreshRequest(
    val refresh_token: String,
)

@Serializable
data class RefreshResponse(
    val tokens: TokenPair,
)

@Serializable
data class MeResponse(
    val user: User,
)
