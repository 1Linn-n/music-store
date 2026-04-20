# Mobile App (KMM)

Клиентские приложения MusicStore под Android и iOS, собранные на
**Kotlin Multiplatform Mobile (KMM)** с общим бизнес-слоем.

## Модули

| Модуль | Описание | Платформа |
|---|---|---|
| `shared/` | Общий код: модели, API-клиент (Ktor), use-cases, DI | Android + iOS |
| `androidApp/` | Покупательское приложение на Jetpack Compose | Android 8.0+ |
| `iosApp/` | Покупательское приложение на SwiftUI | iOS 12.0+ |
| `warehouse-android/` | Приложение сотрудника склада | Android 8.0+ |

## Требования

- JDK 17+
- Android Studio Koala / IntelliJ 2024.1+ с KMM-плагином
- Android SDK 34, min SDK 26
- Для iOS: macOS, Xcode 15+

## Сборка

```bash
# Android (debug)
./gradlew :androidApp:assembleDebug
# APK: androidApp/build/outputs/apk/debug/

# Warehouse App
./gradlew :warehouse-android:assembleDebug

# shared для iOS (требует macOS)
./gradlew :shared:assembleXCFramework

# Unit-тесты shared
./gradlew :shared:allTests

# Линт
./gradlew ktlintCheck
```

## Структура shared-модуля

```
shared/src/
├── commonMain/kotlin/com/musicstore/shared/
│   ├── data/       # DTO, репозитории, API-клиент (Ktor)
│   ├── domain/     # модели бизнес-сущностей, use-cases
│   └── di/         # Koin-модули
├── androidMain/kotlin/com/musicstore/shared/   # платформо-специфика Android
└── iosMain/kotlin/com/musicstore/shared/        # платформо-специфика iOS
```

## Этапы развития

- **Этап 0**: skeleton с экраном Greeting.
- **Этап 1**: Login, Register, Catalog, ProductDetail (US 1.1-1.4).
- **Этап 2**: Cart, Checkout, Payment WebView, Order Status (US 1.5-1.7, 1.9).
- **Этап 3**: Review, FCM push, Warehouse App (US 1.8, 1.10, 3.1-3.2).
- **Этап 5**: Google OAuth.
