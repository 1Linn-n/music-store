package com.musicstore.shared

/**
 * Тестовый класс для проверки интеграции shared-модуля с Android и iOS клиентами.
 * На этапе 1 заменяется на реальные use-cases.
 */
class Greeting {
    fun greet(): String = "Hello, MusicStore from ${platform().name}!"
}
