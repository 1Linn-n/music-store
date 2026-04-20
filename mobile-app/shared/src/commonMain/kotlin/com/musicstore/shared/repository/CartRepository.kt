package com.musicstore.shared.repository

import com.musicstore.shared.api.CartApi
import com.musicstore.shared.model.AddCartItemRequest
import com.musicstore.shared.model.CartView

class CartRepository(private val api: CartApi) {
    suspend fun cart(): CartView = api.get()
    suspend fun add(productId: String, qty: Int = 1): CartView =
        api.add(AddCartItemRequest(productId, qty))
    suspend fun setQty(productId: String, qty: Int): CartView =
        api.setQty(productId, qty)
    suspend fun remove(productId: String): CartView = api.remove(productId)
    suspend fun clear(): CartView = api.clear()
}
