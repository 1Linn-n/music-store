package com.musicstore.shared.api

import com.musicstore.shared.model.CreatePaymentRequest
import com.musicstore.shared.model.Payment
import io.ktor.client.HttpClient
import io.ktor.client.request.get
import io.ktor.client.request.post
import io.ktor.client.request.setBody

class PaymentApi(private val client: HttpClient) {
    suspend fun create(req: CreatePaymentRequest): Payment =
        client.post("/api/v1/payments") { setBody(req) }.orThrow()

    suspend fun get(id: String): Payment =
        client.get("/api/v1/payments/$id").orThrow()

    suspend fun sync(id: String): Payment =
        client.post("/api/v1/payments/$id/sync").orThrow()
}
