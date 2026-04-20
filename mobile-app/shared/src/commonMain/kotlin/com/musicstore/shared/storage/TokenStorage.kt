package com.musicstore.shared.storage

/**
 * Персистентное хранилище токенов. На Android реализовано через
 * EncryptedSharedPreferences, на iOS — через NSUserDefaults
 * (минимальная реализация для учебного этапа; для прода нужен Keychain).
 */
interface TokenStorage {
    fun saveAccessToken(token: String)
    fun saveRefreshToken(token: String)
    fun loadAccessToken(): String?
    fun loadRefreshToken(): String?
    fun clear()
}
