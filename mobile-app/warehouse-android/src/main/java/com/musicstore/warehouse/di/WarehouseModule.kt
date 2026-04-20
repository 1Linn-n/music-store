package com.musicstore.warehouse.di

import com.musicstore.shared.di.SharedModule
import com.musicstore.shared.storage.AndroidTokenStorage
import com.musicstore.shared.storage.TokenStorage
import com.musicstore.warehouse.BuildConfig
import com.musicstore.warehouse.ui.login.WarehouseLoginViewModel
import com.musicstore.warehouse.ui.orders.WarehouseOrderDetailViewModel
import com.musicstore.warehouse.ui.orders.WarehouseOrdersViewModel
import org.koin.androidx.viewmodel.dsl.viewModel
import org.koin.core.qualifier.named
import org.koin.dsl.module

val warehouseModule = module {
    single(named(SharedModule.BASE_URL_QUALIFIER)) { BuildConfig.API_BASE_URL }
    single<TokenStorage> { AndroidTokenStorage(get()) }

    viewModel { WarehouseLoginViewModel(authRepo = get()) }
    viewModel { WarehouseOrdersViewModel(orderRepo = get()) }
    viewModel { WarehouseOrderDetailViewModel(orderRepo = get()) }
}
