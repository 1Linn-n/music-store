package com.musicstore.shared.repository

import com.musicstore.shared.api.CatalogApi
import com.musicstore.shared.model.Category
import com.musicstore.shared.model.Product
import com.musicstore.shared.model.ProductPage

class CatalogRepository(private val api: CatalogApi) {
    suspend fun categories(): List<Category> = api.categories().categories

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
    ): ProductPage = api.products(
        query = query,
        categoryId = categoryId,
        brand = brand,
        minPrice = minPrice,
        maxPrice = maxPrice,
        limit = limit,
        offset = offset,
        sort = sort,
        order = order,
    )

    suspend fun product(id: String): Product = api.product(id)
}
