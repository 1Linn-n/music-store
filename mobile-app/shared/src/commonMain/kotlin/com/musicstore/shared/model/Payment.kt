package com.musicstore.shared.model

import kotlinx.serialization.Serializable

@Serializable
data class Payment(
    val id: String,
    val order_id: String,
    val provider: String,
    val external_id: String,
    val status: String,
    val amount: Double,
    val currency: String = "RUB",
    val confirm_url: String = "",
    val created_at: String = "",
    val updated_at: String = "",
    val paid_at: String? = null,
)

@Serializable
data class CreatePaymentRequest(
    val order_id: String,
    val return_url: String = "",
)
