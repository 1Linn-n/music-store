package com.musicstore.shared.api

import com.musicstore.shared.model.AuthResponse
import com.musicstore.shared.model.LoginRequest
import com.musicstore.shared.model.MeResponse
import com.musicstore.shared.model.RefreshRequest
import com.musicstore.shared.model.RefreshResponse
import com.musicstore.shared.model.RegisterRequest
import io.ktor.client.HttpClient
import io.ktor.client.call.body
import io.ktor.client.request.get
import io.ktor.client.request.post
import io.ktor.client.request.setBody
import io.ktor.client.statement.HttpResponse
import io.ktor.client.statement.bodyAsText
import io.ktor.http.HttpStatusCode
import io.ktor.http.isSuccess
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonPrimitive

class AuthApi(private val client: HttpClient) {
    suspend fun register(req: RegisterRequest): AuthResponse =
        client.post("/api/v1/auth/register") { setBody(req) }.orThrow()

    suspend fun login(req: LoginRequest): AuthResponse =
        client.post("/api/v1/auth/login") { setBody(req) }.orThrow()

    suspend fun refresh(req: RefreshRequest): RefreshResponse =
        client.post("/api/v1/auth/refresh") { setBody(req) }.orThrow()

    suspend fun me(): MeResponse =
        client.get("/api/v1/auth/me").orThrow()

    suspend fun logout() {
        val resp: HttpResponse = client.post("/api/v1/auth/logout")
        if (!resp.status.isSuccess() && resp.status != HttpStatusCode.NoContent) {
            throw ApiException(resp.status.value, "logout failed")
        }
    }
}

internal suspend inline fun <reified T> HttpResponse.orThrow(): T {
    if (status.isSuccess()) return body()
    val text = runCatching { bodyAsText() }.getOrNull().orEmpty()
    val msg = runCatching {
        (HttpClientFactory.json.parseToJsonElement(text) as? JsonObject)
            ?.get("error")?.jsonPrimitive?.content
    }.getOrNull() ?: text.ifBlank { status.description }
    throw ApiException(status.value, msg)
}

internal suspend fun HttpResponse.orThrowUnit() {
    if (status.isSuccess() || status == HttpStatusCode.NoContent) return
    val text = runCatching { bodyAsText() }.getOrNull().orEmpty()
    val msg = runCatching {
        (HttpClientFactory.json.parseToJsonElement(text) as? JsonObject)
            ?.get("error")?.jsonPrimitive?.content
    }.getOrNull() ?: text.ifBlank { status.description }
    throw ApiException(status.value, msg)
}
