package com.musicstore.shared.repository

import com.musicstore.shared.api.NotificationApi
import com.musicstore.shared.model.NotificationPage

class NotificationRepository(private val api: NotificationApi) {
    suspend fun list(unread: Boolean = false, limit: Int = 50, offset: Int = 0): NotificationPage =
        api.list(unread, limit, offset)

    suspend fun unreadCount(): Int = api.unreadCount().unread

    suspend fun markRead(id: String) = api.markRead(id)

    suspend fun markAllRead(): Int = api.markAllRead()
}
