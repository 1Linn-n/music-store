package com.musicstore.shared.api

import com.musicstore.shared.model.AddCartItemRequest
import com.musicstore.shared.model.CartView
import com.musicstore.shared.model.SetCartQtyRequest
import io.ktor.client.HttpClient
import io.ktor.client.request.delete
import io.ktor.client.request.get
import io.ktor.client.request.patch
import io.ktor.client.request.post
import io.ktor.client.request.setBody

class CartApi(private val client: HttpClient) {
    suspend fun get(): CartView =
        client.get("/api/v1/cart").orThrow()

    suspend fun add(req: AddCartItemRequest): CartView =
        client.post("/api/v1/cart/items") { setBody(req) }.orThrow()

    suspend fun setQty(productId: String, qty: Int): CartView =
        client.patch("/api/v1/cart/items/$productId") {
            setBody(SetCartQtyRequest(qty))
        }.orThrow()

    suspend fun remove(productId: String): CartView =
        client.delete("/api/v1/cart/items/$productId").orThrow()

    suspend fun clear(): CartView =
        client.delete("/api/v1/cart").orThrow()
}
