package com.musicstore.shared.repository

import com.musicstore.shared.api.OrderApi
import com.musicstore.shared.model.CreateOrderRequest
import com.musicstore.shared.model.OrderDetail
import com.musicstore.shared.model.OrderPage

class OrderRepository(private val api: OrderApi) {
    suspend fun list(status: String? = null, limit: Int = 20, offset: Int = 0): OrderPage =
        api.list(status, limit, offset)
    suspend fun get(id: String): OrderDetail = api.get(id)
    suspend fun create(req: CreateOrderRequest): OrderDetail = api.create(req)
    suspend fun cancel(id: String): OrderDetail = api.cancel(id)
}
