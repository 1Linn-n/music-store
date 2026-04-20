package com.musicstore.android.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.musicstore.android.ui.cart.CartScreen
import com.musicstore.android.ui.catalog.CatalogScreen
import com.musicstore.android.ui.checkout.CheckoutScreen
import com.musicstore.android.ui.login.LoginScreen
import com.musicstore.android.ui.notifications.NotificationsScreen
import com.musicstore.android.ui.orders.OrderDetailScreen
import com.musicstore.android.ui.orders.OrdersScreen
import com.musicstore.android.ui.product.ProductDetailScreen
import com.musicstore.android.ui.register.RegisterScreen
import com.musicstore.android.ui.review.WriteReviewScreen
import com.musicstore.shared.auth.AuthSession
import com.musicstore.shared.repository.AuthRepository
import org.koin.compose.koinInject

object Routes {
    const val LOGIN = "login"
    const val REGISTER = "register"
    const val CATALOG = "catalog"
    const val PRODUCT = "product/{id}"
    const val CART = "cart"
    const val CHECKOUT = "checkout"
    const val ORDERS = "orders"
    const val ORDER_DETAIL = "order/{id}"
    const val NOTIFICATIONS = "notifications"
    const val WRITE_REVIEW = "review/write/{productId}"
    fun product(id: String) = "product/$id"
    fun orderDetail(id: String) = "order/$id"
    fun writeReview(productId: String) = "review/write/$productId"
}

@Composable
fun AppNavigation() {
    val nav = rememberNavController()
    val session: AuthSession = koinInject()
    val authRepo: AuthRepository = koinInject()
    val authenticated by session.authenticated.collectAsState()
    val role by session.role.collectAsState()

    // Холодный старт с валидным токеном: роль неизвестна — подтягиваем через /me().
    var roleLoaded by remember { mutableStateOf(false) }
    LaunchedEffect(authenticated) {
        if (authenticated && session.role.value == null) {
            runCatching { authRepo.me() }
                .onFailure { session.clear() }
        }
        roleLoaded = true
    }

    if (authenticated && role != null && role != "customer") {
        // Приложение — для покупателей; сотрудники склада/админы должны
        // использовать специализированные клиенты (warehouse-android / admin-web).
        WrongRoleScreen(role = role!!, onLogout = {
            authRepo // touch to avoid unused warning
            session.clear()
        })
        return
    }

    val startDestination = if (authenticated) Routes.CATALOG else Routes.LOGIN

    NavHost(navController = nav, startDestination = startDestination) {
        composable(Routes.LOGIN) {
            LoginScreen(
                onLoggedIn = {
                    nav.navigate(Routes.CATALOG) {
                        popUpTo(Routes.LOGIN) { inclusive = true }
                    }
                },
                onOpenRegister = { nav.navigate(Routes.REGISTER) },
            )
        }
        composable(Routes.REGISTER) {
            RegisterScreen(
                onRegistered = {
                    nav.navigate(Routes.CATALOG) {
                        popUpTo(Routes.LOGIN) { inclusive = true }
                    }
                },
                onBack = { nav.popBackStack() },
            )
        }
        composable(Routes.CATALOG) {
            CatalogScreen(
                onProduct = { id -> nav.navigate(Routes.product(id)) },
                onOpenCart = { nav.navigate(Routes.CART) },
                onOpenOrders = { nav.navigate(Routes.ORDERS) },
                onOpenNotifications = { nav.navigate(Routes.NOTIFICATIONS) },
                onLogout = {
                    nav.navigate(Routes.LOGIN) {
                        popUpTo(Routes.CATALOG) { inclusive = true }
                    }
                },
            )
        }
        composable(Routes.PRODUCT) { entry ->
            val id = entry.arguments?.getString("id") ?: return@composable
            ProductDetailScreen(
                productId = id,
                onBack = { nav.popBackStack() },
            )
        }
        composable(Routes.CART) {
            CartScreen(
                onBack = { nav.popBackStack() },
                onCheckout = { nav.navigate(Routes.CHECKOUT) },
            )
        }
        composable(Routes.CHECKOUT) {
            CheckoutScreen(
                onBack = { nav.popBackStack() },
                onDone = {
                    nav.navigate(Routes.ORDERS) {
                        popUpTo(Routes.CATALOG)
                    }
                },
            )
        }
        composable(Routes.ORDERS) {
            OrdersScreen(
                onBack = { nav.popBackStack() },
                onOpenOrder = { id -> nav.navigate(Routes.orderDetail(id)) },
            )
        }
        composable(Routes.ORDER_DETAIL) { entry ->
            val id = entry.arguments?.getString("id") ?: return@composable
            OrderDetailScreen(
                orderId = id,
                onBack = { nav.popBackStack() },
                onWriteReview = { productId -> nav.navigate(Routes.writeReview(productId)) },
            )
        }
        composable(Routes.NOTIFICATIONS) {
            NotificationsScreen(onBack = { nav.popBackStack() })
        }
        composable(Routes.WRITE_REVIEW) { entry ->
            val productId = entry.arguments?.getString("productId") ?: return@composable
            WriteReviewScreen(productId = productId, onBack = { nav.popBackStack() })
        }
    }
}

@Composable
private fun WrongRoleScreen(role: String, onLogout: () -> Unit) {
    Column(
        modifier = Modifier.fillMaxSize().padding(24.dp),
        verticalArrangement = Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text("Этот аккаунт — не покупатель", style = MaterialTheme.typography.titleLarge)
        Text(
            "Роль: $role. Для входа используйте соответствующее приложение (warehouse-android или admin-web).",
            style = MaterialTheme.typography.bodyMedium,
        )
        Button(onClick = onLogout) { Text("Выйти") }
    }
}
