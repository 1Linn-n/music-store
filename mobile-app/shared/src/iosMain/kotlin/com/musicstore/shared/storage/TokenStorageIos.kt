package com.musicstore.shared.storage

import platform.Foundation.NSUserDefaults

/**
 * iOS-реализация: NSUserDefaults (минимально для учебного iOS-приложения).
 * В проде нужно хранить токены в Keychain.
 */
class IosTokenStorage : TokenStorage {
    private val defaults = NSUserDefaults.standardUserDefaults

    override fun saveAccessToken(token: String) {
        defaults.setObject(token, KEY_ACCESS)
    }

    override fun saveRefreshToken(token: String) {
        defaults.setObject(token, KEY_REFRESH)
    }

    override fun loadAccessToken(): String? = defaults.stringForKey(KEY_ACCESS)

    override fun loadRefreshToken(): String? = defaults.stringForKey(KEY_REFRESH)

    override fun clear() {
        defaults.removeObjectForKey(KEY_ACCESS)
        defaults.removeObjectForKey(KEY_REFRESH)
    }

    companion object {
        private const val KEY_ACCESS = "access_token"
        private const val KEY_REFRESH = "refresh_token"
    }
}
