package com.musicstore.android.ui.review

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.musicstore.shared.api.ApiException
import com.musicstore.shared.repository.ReviewRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class WriteReviewUiState(
    val rating: Int = 5,
    val text: String = "",
    val loading: Boolean = false,
    val error: String? = null,
    val success: Boolean = false,
    val reviewId: String? = null,
    val uploadedPhotos: List<String> = emptyList(),
)

class WriteReviewViewModel(
    private val repo: ReviewRepository,
) : ViewModel() {

    private val _state = MutableStateFlow(WriteReviewUiState())
    val state: StateFlow<WriteReviewUiState> = _state.asStateFlow()

    fun onRating(v: Int) = _state.update { it.copy(rating = v, error = null) }
    fun onText(v: String) = _state.update { it.copy(text = v, error = null) }

    fun submit(productId: String) {
        val s = _state.value
        if (s.rating !in 1..5) {
            _state.update { it.copy(error = "Выберите оценку 1..5") }
            return
        }
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val rv = repo.create(productId, s.rating, s.text)
                _state.update { it.copy(loading = false, success = true, reviewId = rv.id) }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка отправки") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }

    fun uploadPhoto(bytes: ByteArray, fileName: String, contentType: String) {
        val reviewId = _state.value.reviewId ?: return
        _state.update { it.copy(loading = true, error = null) }
        viewModelScope.launch {
            try {
                val resp = repo.uploadPhoto(reviewId, bytes, fileName, contentType)
                _state.update {
                    it.copy(loading = false, uploadedPhotos = it.uploadedPhotos + resp.url)
                }
            } catch (e: ApiException) {
                _state.update { it.copy(loading = false, error = e.message ?: "Ошибка загрузки фото") }
            } catch (e: Exception) {
                _state.update { it.copy(loading = false, error = "Сеть недоступна") }
            }
        }
    }
}
