package com.musicstore.android

import android.app.Application
import org.koin.android.ext.koin.androidContext
import org.koin.core.context.startKoin

/**
 * Корневой Application-класс. Инициализирует Koin DI.
 * Модули навешиваются по мере реализации фичей в этапах 1-3.
 */
class MusicStoreApp : Application() {
    override fun onCreate() {
        super.onCreate()
        startKoin {
            androidContext(this@MusicStoreApp)
            // modules(...) — добавятся в этапе 1 (auth, catalog)
        }
    }
}
