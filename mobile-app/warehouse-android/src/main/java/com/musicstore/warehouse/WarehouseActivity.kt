package com.musicstore.warehouse

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text

/**
 * Warehouse App — приложение сотрудника склада.
 * На этапе 0 — пустой экран-заглушка. Список заказов и комплектация — этап 3 (US 3.1, 3.2).
 */
class WarehouseActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            MaterialTheme {
                Surface {
                    Text("Warehouse App — заглушка (этап 3)")
                }
            }
        }
    }
}
