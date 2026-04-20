package com.musicstore.shared.model

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

@Serializable
data class Category(
    val id: String,
    val parent_id: String? = null,
    val name: String,
    val slug: String,
    val created_at: String = "",
)

@Serializable
data class Product(
    val id: String,
    val category_id: String,
    val sku: String,
    val name: String,
    val brand: String = "",
    val description: String = "",
    val price: Double,
    val stock: Int = 0,
    val image_urls: List<String> = emptyList(),
    val attrs: JsonObject? = null,
    val active: Boolean = true,
    val rating: Double = 0.0,
    val reviews_count: Int = 0,
    val created_at: String = "",
    val updated_at: String = "",
)

@Serializable
data class ProductPage(
    val items: List<Product>,
    val total: Int,
    val limit: Int,
    val offset: Int,
)

@Serializable
data class CategoryList(
    val categories: List<Category>,
)
