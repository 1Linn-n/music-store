import SwiftUI

/// Совместимость с шаблоном Xcode. Приложение запускается через iOSApp → RootView.
struct ContentView: View {
    var body: some View {
        RootView()
    }
}

#Preview {
    ContentView().environmentObject(AppState())
}
