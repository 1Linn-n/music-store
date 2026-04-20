package com.musicstore.shared

import com.musicstore.shared.api.AuthApi
import com.musicstore.shared.api.CatalogApi
import com.musicstore.shared.api.HttpClientFactory
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.repository.AuthRepository
import com.musicstore.shared.repository.CatalogRepository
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

    private val authApi = AuthApi(client)
    private val catalogApi = CatalogApi(client)

    val authRepository = AuthRepository(authApi, session)
    val catalogRepository = CatalogRepository(catalogApi)
}
