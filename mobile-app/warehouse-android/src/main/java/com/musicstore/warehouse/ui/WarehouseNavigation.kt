package com.musicstore.warehouse.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.repository.AuthRepository
import com.musicstore.warehouse.ui.login.WarehouseLoginScreen
import com.musicstore.warehouse.ui.orders.WarehouseOrderDetailScreen
import com.musicstore.warehouse.ui.orders.WarehouseOrdersScreen
import kotlinx.coroutines.launch
import org.koin.compose.koinInject

private object Routes {
    const val LOGIN = "login"
    const val ORDERS = "orders"
    const val ORDER = "order/{id}"
}

@Composable
fun WarehouseNavigation() {
    val session = koinInject<AuthSession>()
    val authRepo = koinInject<AuthRepository>()
    val authenticated by session.authenticated.collectAsStateWithLifecycle()
    val role by session.role.collectAsStateWithLifecycle()

    // Подгружаем роль при холодном старте, если сессия сохранена в storage.
    LaunchedEffect(authenticated) {
        if (authenticated && session.role.value == null) {
            runCatching { authRepo.me() }.onFailure { session.clear() }
        }
    }

    val nav = rememberNavController()
    val scope = rememberCoroutineScope()

    when {
        !authenticated -> {
            NavHost(nav, startDestination = Routes.LOGIN) {
                composable(Routes.LOGIN) {
                    WarehouseLoginScreen(onLoggedIn = { /* authenticated -> выйдет в ветку ниже */ })
                }
            }
        }
        authenticated && role != null && role != "warehouse" -> {
            WrongRoleScreen(role = role ?: "") {
                scope.launch { authRepo.logout() }
            }
        }
        else -> {
            NavHost(nav, startDestination = Routes.ORDERS) {
                composable(Routes.ORDERS) {
                    WarehouseOrdersScreen(
                        onOpenOrder = { id -> nav.navigate("order/$id") },
                        onLogout = { scope.launch { authRepo.logout() } },
                    )
                }
                composable(Routes.ORDER) { entry ->
                    val id = entry.arguments?.getString("id") ?: return@composable
                    WarehouseOrderDetailScreen(
                        orderId = id,
                        onBack = { nav.popBackStack() },
                    )
                }
            }
        }
    }
}

@Composable
private fun WrongRoleScreen(role: String, onLogout: () -> Unit) {
    Column(
        modifier = Modifier.fillMaxSize().padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp, Alignment.CenterVertically),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(
            "Приложение склада доступно только сотрудникам.",
            style = MaterialTheme.typography.titleMedium,
        )
        Text(
            "Ваша роль: $role. Войдите под аккаунтом склада или используйте клиентское приложение.",
            style = MaterialTheme.typography.bodyMedium,
        )
        Button(onClick = onLogout) { Text("Выйти") }
    }
}
