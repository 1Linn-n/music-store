package com.musicstore.shared.model

import kotlinx.serialization.Serializable

@Serializable
data class User(
    val id: String,
    val email: String,
    val full_name: String = "",
    val phone: String = "",
    val role: String = "customer",
    val is_active: Boolean = true,
    val oauth_provider: String? = null,
    val created_at: String = "",
    val updated_at: String = "",
)
