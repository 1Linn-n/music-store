# iOS App

SwiftUI-клиент MusicStore. Использует KMM shared-модуль для общения с backend.

## Требования

- macOS 13+, Xcode 15+
- iOS 12.0+ (по НФТ из ПР 4)
- Android Studio / IntelliJ с плагином KMM — для сборки shared-фреймворка

## Сборка shared-фреймворка

Перед первым запуском iOS-проекта нужно собрать shared-модуль:

```bash
cd ../
./gradlew :shared:assembleXCFramework
```

После этого открыть `iosApp.xcodeproj` в Xcode и добавить собранный
`shared.xcframework` через **Frameworks, Libraries, and Embedded Content**.

## Структура

```
iosApp/
├── iosApp.xcodeproj/        # Xcode проект (будет добавлен при открытии в Xcode)
└── iosApp/
    ├── iOSApp.swift         # точка входа @main
    ├── ContentView.swift    # корневой экран (этап 0 — Greeting)
    ├── Assets.xcassets/     # иконка и ресурсы
    └── Info.plist
```

## Этапы развития

- **Этап 0**: базовая структура, `ContentView` с Greeting из shared-модуля.
- **Этап 1**: экраны Login и Catalog, реальный API-клиент из shared.
- **Этапы 2-3**: заглушки корзины, заказов, отзывов (только навигация).

## Примечание

Полноценный iOS-билд не запускается на Windows (нужен Xcode). Код
выложен как артефакт, соответствующий заявленному в ПР 4 (iOS 12.0+)
и ПР 7 (KMM + SwiftUI).
