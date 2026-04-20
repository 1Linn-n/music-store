import SwiftUI
import shared

/// Стартовый экран iOS-клиента MusicStore.
///
/// Использует shared (KMM) модуль для общения с backend.
/// На этапе 0 показывает только результат `Greeting().greet()`,
/// реальные экраны Login/Catalog появляются на этапе 1.
struct ContentView: View {
    let greeting = Greeting().greet()

    var body: some View {
        VStack(spacing: 16) {
            Text("MusicStore")
                .font(.largeTitle)
                .bold()
            Text(greeting)
                .foregroundColor(.secondary)
        }
        .padding()
    }
}

#Preview {
    ContentView()
}
