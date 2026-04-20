package com.musicstore.android

import android.app.Application
import com.musicstore.android.di.androidModule
import com.musicstore.shared.di.SharedModule
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin

class MusicStoreApp : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@MusicStoreApp)
            modules(androidModule, SharedModule.module)
        }
    }
}
