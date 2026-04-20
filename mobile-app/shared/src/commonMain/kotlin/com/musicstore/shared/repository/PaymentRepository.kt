package com.musicstore.shared.repository

import com.musicstore.shared.api.PaymentApi
import com.musicstore.shared.model.CreatePaymentRequest
import com.musicstore.shared.model.Payment

class PaymentRepository(private val api: PaymentApi) {
    suspend fun create(orderId: String, returnUrl: String = ""): Payment =
        api.create(CreatePaymentRequest(orderId, returnUrl))
    suspend fun get(id: String): Payment = api.get(id)
    suspend fun sync(id: String): Payment = api.sync(id)
}
