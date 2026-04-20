package com.musicstore.android.di

import com.musicstore.android.BuildConfig
import com.musicstore.android.ui.cart.CartViewModel
import com.musicstore.android.ui.catalog.CatalogViewModel
import com.musicstore.android.ui.checkout.CheckoutViewModel
import com.musicstore.android.ui.login.LoginViewModel
import com.musicstore.android.ui.notifications.NotificationsViewModel
import com.musicstore.android.ui.orders.OrderDetailViewModel
import com.musicstore.android.ui.orders.OrdersViewModel
import com.musicstore.android.ui.product.ProductDetailViewModel
import com.musicstore.android.ui.register.RegisterViewModel
import com.musicstore.android.ui.review.WriteReviewViewModel
import com.musicstore.shared.di.SharedModule
import com.musicstore.shared.storage.AndroidTokenStorage
import com.musicstore.shared.storage.TokenStorage
import org.koin.androidx.viewmodel.dsl.viewModel
import org.koin.core.qualifier.named
import org.koin.dsl.module

val androidModule = module {
    single(named(SharedModule.BASE_URL_QUALIFIER)) { BuildConfig.API_BASE_URL }
    single<TokenStorage> { AndroidTokenStorage(get()) }

    viewModel { LoginViewModel(authRepo = get()) }
    viewModel { RegisterViewModel(authRepo = get()) }
    viewModel {
        CatalogViewModel(
            catalogRepo = get(),
            authSession = get(),
            notificationRepo = get(),
        )
    }
    viewModel {
        ProductDetailViewModel(
            catalogRepo = get(),
            cartRepo = get(),
            reviewRepo = get(),
        )
    }
    viewModel { CartViewModel(cartRepo = get()) }
    viewModel { CheckoutViewModel(cartRepo = get(), orderRepo = get(), paymentRepo = get()) }
    viewModel { OrdersViewModel(orderRepo = get()) }
    viewModel { OrderDetailViewModel(orderRepo = get()) }
    viewModel { NotificationsViewModel(repo = get()) }
    viewModel { WriteReviewViewModel(repo = get()) }
}
