import AppKit
import SwiftUI

@MainActor func makeManager() -> any Manager { ManagerView(frame: .zero) }

@MainActor final class ManagerView: NSView, Manager {
    private var model: ManagerModel?
    func connect(backend: any Backend) {
        let model = ManagerModel(backend: backend)
        self.model = model
        let host = NSHostingView(rootView: PortManager(model: model))
        host.sizingOptions = []
        host.frame = bounds
        host.autoresizingMask = [.width, .height]
        addSubview(host)
    }

    func focusSearch() { model?.focusRequest += 1 }
    func refresh() { model?.refreshRequest += 1 }
}

extension Listener: Identifiable {
    public var id: String { "\(pid)-\(proto)-\(port)-\(family)-\(address)-\(identity)" }
    var endpoint: String { address.contains(":") ? "[\(address)]:\(port)" : "\(address):\(port)" }
}

struct AppNotice: Identifiable {
    let id = UUID()
    let message: String
}

@MainActor final class ManagerModel: ObservableObject {
    let backend: any Backend
    @Published var focusRequest = 0
    @Published var refreshRequest = 0
    @Published var notice: AppNotice?
    @Published var toast = ""
    private var toastTask: Task<Void, Never>?

    init(backend: any Backend) { self.backend = backend }

    func show(_ message: String) {
        toastTask?.cancel()
        toast = message
        toastTask = Task { [weak self] in
            try? await Task.sleep(nanoseconds: 2_500_000_000)
            if !Task.isCancelled { self?.toast = "" }
        }
    }

}

extension Error {
    var portMessage: String {
        if let native = self as? NativeError, case .go(let message) = native { return message }
        return localizedDescription
    }
}

func copyToClipboard(_ text: String) {
    NSPasteboard.general.clearContents()
    NSPasteboard.general.setString(text, forType: .string)
}
