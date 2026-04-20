package com.musicstore.shared.di

import com.musicstore.shared.api.AuthApi
import com.musicstore.shared.api.CartApi
import com.musicstore.shared.api.CatalogApi
import com.musicstore.shared.api.HttpClientFactory
import com.musicstore.shared.api.NotificationApi
import com.musicstore.shared.api.OrderApi
import com.musicstore.shared.api.PaymentApi
import com.musicstore.shared.api.ReviewApi
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.repository.AuthRepository
import com.musicstore.shared.repository.CartRepository
import com.musicstore.shared.repository.CatalogRepository
import com.musicstore.shared.repository.NotificationRepository
import com.musicstore.shared.repository.OrderRepository
import com.musicstore.shared.repository.PaymentRepository
import com.musicstore.shared.repository.ReviewRepository
import org.koin.core.qualifier.named
import org.koin.dsl.module

/**
 * Конфиг Shared-модуля. Android/iOS добавляют свои Platform-модули
 * (TokenStorage + BaseUrl).
 */
object SharedModule {
    const val BASE_URL_QUALIFIER = "baseUrl"

    val module = module {
        single {
            AuthSession(storage = get())
        }
        single {
            HttpClientFactory.create(
                baseUrl = get(named(BASE_URL_QUALIFIER)),
                tokenProvider = { get<AuthSession>().currentAccessToken() },
            )
        }
        single { AuthApi(client = get()) }
        single { CatalogApi(client = get()) }
        single { CartApi(client = get()) }
        single { OrderApi(client = get()) }
        single { PaymentApi(client = get()) }
        single { ReviewApi(client = get(), baseUrl = get(named(BASE_URL_QUALIFIER))) }
        single { NotificationApi(client = get()) }
        single { AuthRepository(api = get(), session = get()) }
        single { CatalogRepository(api = get()) }
        single { CartRepository(api = get()) }
        single { OrderRepository(api = get()) }
        single { PaymentRepository(api = get()) }
        single { ReviewRepository(api = get()) }
        single { NotificationRepository(api = get()) }
    }
}
