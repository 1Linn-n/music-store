package com.musicstore.shared

import com.musicstore.shared.api.AuthApi
import com.musicstore.shared.api.CartApi
import com.musicstore.shared.api.CatalogApi
import com.musicstore.shared.api.HttpClientFactory
import com.musicstore.shared.api.OrderApi
import com.musicstore.shared.api.PaymentApi
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.repository.AuthRepository
import com.musicstore.shared.repository.CartRepository
import com.musicstore.shared.repository.CatalogRepository
import com.musicstore.shared.repository.OrderRepository
import com.musicstore.shared.repository.PaymentRepository
import com.musicstore.shared.storage.IosTokenStorage

/**
 * Entry point для Swift-части. Из iOS проще собрать зависимости вручную,
 * чем тянуть Koin в SwiftUI. Возвращает репозитории и session.
 */
class IosDependencies(baseUrl: String) {
    private val storage = IosTokenStorage()
    val session: AuthSession = AuthSession(storage)

    private val client = HttpClientFactory.create(
        baseUrl = baseUrl,
        tokenProvider = { session.currentAccessToken() },
    )

    val authRepository = AuthRepository(AuthApi(client), session)
    val catalogRepository = CatalogRepository(CatalogApi(client))
    val cartRepository = CartRepository(CartApi(client))
    val orderRepository = OrderRepository(OrderApi(client))
    val paymentRepository = PaymentRepository(PaymentApi(client))
}
