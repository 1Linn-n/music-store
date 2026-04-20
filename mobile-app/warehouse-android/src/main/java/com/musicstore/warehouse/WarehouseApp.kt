package com.musicstore.warehouse

import android.app.Application
import com.musicstore.shared.di.SharedModule
import com.musicstore.warehouse.di.warehouseModule
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin

class WarehouseApp : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@WarehouseApp)
            modules(warehouseModule, SharedModule.module)
        }
    }
}
