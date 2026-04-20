package com.musicstore.android.ui

import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.musicstore.android.ui.cart.CartScreen
import com.musicstore.android.ui.catalog.CatalogScreen
import com.musicstore.android.ui.checkout.CheckoutScreen
import com.musicstore.android.ui.login.LoginScreen
import com.musicstore.android.ui.orders.OrderDetailScreen
import com.musicstore.android.ui.orders.OrdersScreen
import com.musicstore.android.ui.product.ProductDetailScreen
import com.musicstore.android.ui.register.RegisterScreen
import com.musicstore.shared.auth.AuthSession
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
    fun product(id: String) = "product/$id"
    fun orderDetail(id: String) = "order/$id"
}

@Composable
fun AppNavigation() {
    val nav = rememberNavController()
    val session: AuthSession = koinInject()
    val authenticated by session.authenticated.collectAsState()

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
            )
        }
    }
}
