package com.musicstore.shared.api

import com.musicstore.shared.model.CreateOrderRequest
import com.musicstore.shared.model.OrderDetail
import com.musicstore.shared.model.OrderPage
import io.ktor.client.HttpClient
import io.ktor.client.request.get
import io.ktor.client.request.parameter
import io.ktor.client.request.post
import io.ktor.client.request.setBody

class OrderApi(private val client: HttpClient) {
    suspend fun list(status: String? = null, limit: Int = 20, offset: Int = 0): OrderPage =
        client.get("/api/v1/orders") {
            status?.takeIf { it.isNotBlank() }?.let { parameter("status", it) }
            parameter("limit", limit)
            parameter("offset", offset)
        }.orThrow()

    suspend fun get(id: String): OrderDetail =
        client.get("/api/v1/orders/$id").orThrow()

    suspend fun create(req: CreateOrderRequest): OrderDetail =
        client.post("/api/v1/orders") { setBody(req) }.orThrow()

    suspend fun cancel(id: String): OrderDetail =
        client.post("/api/v1/orders/$id/cancel").orThrow()
}
