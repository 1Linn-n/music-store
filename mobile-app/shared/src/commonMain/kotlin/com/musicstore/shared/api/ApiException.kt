package com.musicstore.shared.api

/**
 * Ошибка API: содержит HTTP-статус и сообщение из поля "error" ответа (если есть).
 */
class ApiException(
    val status: Int,
    message: String,
) : RuntimeException(message)
