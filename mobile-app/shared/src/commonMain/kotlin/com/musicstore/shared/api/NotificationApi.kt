package com.musicstore.shared.api

import com.musicstore.shared.model.NotificationPage
import com.musicstore.shared.model.UnreadCount
import io.ktor.client.HttpClient
import io.ktor.client.request.get
import io.ktor.client.request.parameter
import io.ktor.client.request.post
import kotlinx.serialization.Serializable

@Serializable
internal data class MarkAllResponse(val marked: Int = 0)

class NotificationApi(private val client: HttpClient) {

    suspend fun list(unread: Boolean = false, limit: Int = 50, offset: Int = 0): NotificationPage =
        client.get("/api/v1/notifications/my") {
            if (unread) parameter("unread", "true")
            parameter("limit", limit)
            parameter("offset", offset)
        }.orThrow()

    suspend fun unreadCount(): UnreadCount =
        client.get("/api/v1/notifications/unread-count").orThrow()

    suspend fun markRead(id: String) {
        client.post("/api/v1/notifications/$id/read").orThrowUnit()
    }

    suspend fun markAllRead(): Int {
        val resp: MarkAllResponse = client.post("/api/v1/notifications/read-all").orThrow()
        return resp.marked
    }
}
