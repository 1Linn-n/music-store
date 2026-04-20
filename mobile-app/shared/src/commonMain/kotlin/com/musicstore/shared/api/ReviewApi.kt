package com.musicstore.shared.api

import com.musicstore.shared.model.Review
import com.musicstore.shared.model.ReviewCreateRequest
import com.musicstore.shared.model.ReviewPage
import io.ktor.client.HttpClient
import io.ktor.client.request.delete
import io.ktor.client.request.forms.formData
import io.ktor.client.request.forms.submitFormWithBinaryData
import io.ktor.client.request.get
import io.ktor.client.request.parameter
import io.ktor.client.request.post
import io.ktor.client.request.setBody
import io.ktor.http.Headers
import io.ktor.http.HttpHeaders
import kotlinx.serialization.Serializable

@Serializable
data class ReviewPhotoResponse(val url: String)

class ReviewApi(private val client: HttpClient, private val baseUrl: String) {

    suspend fun byProduct(productId: String, limit: Int = 20, offset: Int = 0): ReviewPage =
        client.get("/api/v1/products/$productId/reviews") {
            parameter("limit", limit)
            parameter("offset", offset)
        }.orThrow()

    suspend fun mine(limit: Int = 20, offset: Int = 0): ReviewPage =
        client.get("/api/v1/reviews/my") {
            parameter("limit", limit)
            parameter("offset", offset)
        }.orThrow()

    suspend fun create(productId: String, req: ReviewCreateRequest): Review =
        client.post("/api/v1/products/$productId/reviews") { setBody(req) }.orThrow()

    suspend fun delete(reviewId: String) {
        client.delete("/api/v1/reviews/$reviewId").orThrowUnit()
    }

    // Загрузка фото к отзыву multipart/form-data, поле "photo". Возвращает публичный URL.
    suspend fun uploadPhoto(
        reviewId: String,
        bytes: ByteArray,
        fileName: String,
        contentType: String,
    ): ReviewPhotoResponse =
        client.submitFormWithBinaryData(
            url = "$baseUrl/api/v1/reviews/$reviewId/photos",
            formData = formData {
                append("photo", bytes, Headers.build {
                    append(HttpHeaders.ContentType, contentType)
                    append(HttpHeaders.ContentDisposition, "filename=\"$fileName\"")
                })
            }
        ).orThrow()
}
