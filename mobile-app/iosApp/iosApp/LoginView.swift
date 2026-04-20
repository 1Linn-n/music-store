import SwiftUI
import shared

struct LoginView: View {
    @EnvironmentObject var appState: AppState

    @State private var email = ""
    @State private var password = ""
    @State private var error: String? = nil
    @State private var loading = false

    var body: some View {
        VStack(spacing: 16) {
            Text("MusicStore").font(.largeTitle).bold()

            TextField("Email", text: $email)
                .keyboardType(.emailAddress)
                .autocapitalization(.none)
                .disableAutocorrection(true)
                .textFieldStyle(.roundedBorder)

            SecureField("Пароль", text: $password)
                .textFieldStyle(.roundedBorder)

            if let err = error {
                Text(err).foregroundColor(.red).font(.footnote)
            }

            Button(action: submit) {
                HStack {
                    if loading { ProgressView() }
                    Text("Войти")
                }.frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .disabled(loading || email.isEmpty || password.isEmpty)

            Text("iOS-клиент: минимальный набор — вход и каталог.")
                .font(.caption)
                .foregroundColor(.secondary)
        }
        .padding()
    }

    private func submit() {
        loading = true
        error = nil
        appState.deps.authRepository.login(email: email, password: password) { user, err in
            DispatchQueue.main.async {
                loading = false
                if let err = err {
                    error = (err as? KotlinThrowable)?.message ?? err.localizedDescription
                    return
                }
                _ = user
                appState.onAuthenticated()
            }
        }
    }
}

#Preview {
    LoginView().environmentObject(AppState())
}
