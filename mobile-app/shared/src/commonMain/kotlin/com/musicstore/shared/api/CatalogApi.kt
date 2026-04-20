package com.musicstore.shared.api

import com.musicstore.shared.model.CategoryList
import com.musicstore.shared.model.Product
import com.musicstore.shared.model.ProductPage
import io.ktor.client.HttpClient
import io.ktor.client.request.get
import io.ktor.client.request.parameter

class CatalogApi(private val client: HttpClient) {
    suspend fun categories(): CategoryList =
        client.get("/api/v1/categories").orThrow()

    suspend fun products(
        query: String? = null,
        categoryId: String? = null,
        brand: String? = null,
        minPrice: Double? = null,
        maxPrice: Double? = null,
        limit: Int = 20,
        offset: Int = 0,
        sort: String = "created_at",
        order: String = "desc",
    ): ProductPage = client.get("/api/v1/products") {
        query?.takeIf { it.isNotBlank() }?.let { parameter("q", it) }
        categoryId?.let { parameter("category_id", it) }
        brand?.takeIf { it.isNotBlank() }?.let { parameter("brand", it) }
        minPrice?.let { parameter("min_price", it) }
        maxPrice?.let { parameter("max_price", it) }
        parameter("limit", limit)
        parameter("offset", offset)
        parameter("sort", sort)
        parameter("order", order)
    }.orThrow()

    suspend fun product(id: String): Product =
        client.get("/api/v1/products/$id").orThrow()
}
