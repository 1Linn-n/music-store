package com.musicstore.shared

import kotlin.test.Test
import kotlin.test.assertTrue

class GreetingTest {
    @Test
    fun greeting_contains_platform_name() {
        val result = Greeting().greet()
        assertTrue(result.startsWith("Hello, MusicStore from "))
    }
}
