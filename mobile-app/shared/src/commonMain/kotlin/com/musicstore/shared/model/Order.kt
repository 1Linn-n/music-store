package com.musicstore.shared.model

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

@Serializable
data class OrderItem(
    val id: String,
    val order_id: String,
    val product_id: String,
    val sku: String,
    val name: String,
    val brand: String = "",
    val price: Double,
    val qty: Int,
    val created_at: String = "",
)

@Serializable
data class OrderSummary(
    val id: String,
    val user_id: String,
    val status: String,
    val total: Double,
    val currency: String = "RUB",
    val delivery_method: String = "",
    val customer_name: String = "",
    val customer_phone: String = "",
    val notes: String = "",
    val created_at: String = "",
    val updated_at: String = "",
)

@Serializable
data class OrderDetail(
    val id: String,
    val user_id: String,
    val status: String,
    val total: Double,
    val currency: String = "RUB",
    val delivery_method: String = "",
    val delivery_address: JsonElement? = null,
    val customer_name: String = "",
    val customer_phone: String = "",
    val notes: String = "",
    val created_at: String = "",
    val updated_at: String = "",
    val items: List<OrderItem> = emptyList(),
)

@Serializable
data class OrderPage(
    val items: List<OrderSummary>,
    val total: Int,
    val limit: Int,
    val offset: Int,
)

@Serializable
data class CreateOrderRequest(
    val delivery_method: String,
    val delivery_address: JsonElement? = null,
    val customer_name: String,
    val customer_phone: String,
    val notes: String = "",
)
