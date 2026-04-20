package com.musicstore.shared

/**
 * Идентифицирует текущую платформу (Android / iOS) для логирования и аналитики.
 * Реализации платформо-специфичные, лежат в androidMain и iosMain.
 */
interface Platform {
    val name: String
}

expect fun platform(): Platform
