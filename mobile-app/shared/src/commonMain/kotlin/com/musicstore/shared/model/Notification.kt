package com.musicstore.shared.model

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

@Serializable
data class Notification(
    val id: String,
    val user_id: String,
    val type: String = "",
    val title: String,
    val body: String = "",
    val data: JsonObject? = null,
    val read_at: String? = null,
    val created_at: String = "",
)

@Serializable
data class NotificationPage(
    val items: List<Notification> = emptyList(),
    val total: Int = 0,
    val limit: Int = 0,
    val offset: Int = 0,
)

@Serializable
data class UnreadCount(val unread: Int)
