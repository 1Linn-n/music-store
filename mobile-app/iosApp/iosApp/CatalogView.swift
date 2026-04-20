import SwiftUI
import shared

struct CatalogView: View {
    @EnvironmentObject var appState: AppState

    @State private var products: [Product] = []
    @State private var loading = true
    @State private var error: String? = nil
    @State private var query: String = ""

    var body: some View {
        NavigationStack {
            Group {
                if loading {
                    ProgressView("Загрузка…")
                } else if let err = error {
                    Text(err).foregroundColor(.red).padding()
                } else {
                    List(products, id: \.id) { p in
                        VStack(alignment: .leading, spacing: 4) {
                            Text(p.name).font(.headline)
                            if !p.brand.isEmpty {
                                Text(p.brand).font(.subheadline).foregroundColor(.secondary)
                            }
                            Text("\(Int(p.price)) ₽").font(.body)
                        }
                    }
                    .searchable(text: $query, prompt: "Поиск")
                    .onChange(of: query) { _ in load() }
                }
            }
            .navigationTitle("Каталог")
            .toolbar {
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button("Выход") { appState.logout() }
                }
            }
        }
        .onAppear(perform: load)
    }

    private func load() {
        loading = true
        error = nil
        appState.deps.catalogRepository.products(
            query: query.isEmpty ? nil : query,
            categoryId: nil,
            brand: nil,
            minPrice: nil,
            maxPrice: nil,
            limit: 20,
            offset: 0,
            sort: "created_at",
            order: "desc",
        ) { page, err in
            DispatchQueue.main.async {
                loading = false
                if let err = err {
                    error = (err as? KotlinThrowable)?.message ?? err.localizedDescription
                    return
                }
                products = page?.items ?? []
            }
        }
    }
}

#Preview {
    CatalogView().environmentObject(AppState())
}
