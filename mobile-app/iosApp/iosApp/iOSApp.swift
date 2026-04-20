import SwiftUI
import shared

@main
struct iOSApp: App {
    @StateObject private var appState = AppState()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environmentObject(appState)
        }
    }
}

/// Корневой ObservableObject, держит IosDependencies и authenticated-флаг.
final class AppState: ObservableObject {
    // Для симулятора используется localhost; для устройства/прода меняется через Info.plist.
    static let baseUrl = Bundle.main.object(forInfoDictionaryKey: "API_BASE_URL") as? String
        ?? "http://localhost:8080"

    let deps = IosDependencies(baseUrl: AppState.baseUrl)

    @Published var authenticated: Bool

    init() {
        self.authenticated = deps.session.currentAccessToken() != nil
    }

    func onAuthenticated() {
        authenticated = true
    }

    func logout() {
        deps.session.clear()
        authenticated = false
    }
}

struct RootView: View {
    @EnvironmentObject var state: AppState

    var body: some View {
        if state.authenticated {
            CatalogView()
        } else {
            LoginView()
        }
    }
}
