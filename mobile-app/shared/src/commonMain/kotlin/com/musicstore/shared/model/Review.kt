package com.musicstore.shared.model

import kotlinx.serialization.Serializable

@Serializable
data class Review(
    val id: String,
    val product_id: String,
    val user_id: String,
    val rating: Int,
    val text: String = "",
    val photo_urls: List<String> = emptyList(),
    val hidden: Boolean = false,
    val created_at: String = "",
    val updated_at: String = "",
    val author_name: String = "",
    val product_name: String = "",
)

@Serializable
data class ReviewPage(
    val items: List<Review>,
    val total: Int,
    val limit: Int,
    val offset: Int,
)

@Serializable
data class ReviewCreateRequest(
    val rating: Int,
    val text: String = "",
)
