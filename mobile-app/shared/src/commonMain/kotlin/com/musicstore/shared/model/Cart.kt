package com.musicstore.shared.model

import kotlinx.serialization.Serializable

@Serializable
data class CartItemView(
    val product_id: String,
    val sku: String,
    val name: String,
    val brand: String = "",
    val price: Double,
    val stock: Int = 0,
    val image_url: String = "",
    val qty: Int,
    val subtotal: Double,
    val active: Boolean = true,
)

@Serializable
data class CartView(
    val items: List<CartItemView> = emptyList(),
    val total: Double = 0.0,
    val quantity: Int = 0,
)

@Serializable
data class AddCartItemRequest(val product_id: String, val qty: Int)

@Serializable
data class SetCartQtyRequest(val qty: Int)
