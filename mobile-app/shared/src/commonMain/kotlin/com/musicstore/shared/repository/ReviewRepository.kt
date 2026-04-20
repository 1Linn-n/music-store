package com.musicstore.shared.repository

import com.musicstore.shared.api.ReviewApi
import com.musicstore.shared.api.ReviewPhotoResponse
import com.musicstore.shared.model.Review
import com.musicstore.shared.model.ReviewCreateRequest
import com.musicstore.shared.model.ReviewPage

class ReviewRepository(private val api: ReviewApi) {
    suspend fun byProduct(productId: String, limit: Int = 20, offset: Int = 0): ReviewPage =
        api.byProduct(productId, limit, offset)

    suspend fun mine(limit: Int = 50, offset: Int = 0): ReviewPage =
        api.mine(limit, offset)

    suspend fun create(productId: String, rating: Int, text: String): Review =
        api.create(productId, ReviewCreateRequest(rating = rating, text = text))

    suspend fun delete(reviewId: String) = api.delete(reviewId)

    suspend fun uploadPhoto(
        reviewId: String,
        bytes: ByteArray,
        fileName: String,
        contentType: String,
    ): ReviewPhotoResponse = api.uploadPhoto(reviewId, bytes, fileName, contentType)
}
