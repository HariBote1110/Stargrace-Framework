import Foundation
import AppKit
import SwiftUI

struct RenderDocument: Decodable {
    let type: String
    let root: ComponentNode?
}

enum ComponentKind: String, Decodable {
    case vstack
    case hstack
    case list
    case scrollview
    case text
    case textfield
    case button
}

struct ComponentNode: Decodable {
    let kind: ComponentKind
    let id: String?
    let text: String?
    let placeholder: String?
    let value: String?
    let action: String?
    let spacing: Double?
    let children: [ComponentNode]?
}

struct EventMessage: Encodable {
    let type: String
    let action: String
    let value: String?

    init(action: String, value: String? = nil) {
        self.type = "event"
        self.action = action
        self.value = value
    }
}

enum AppearanceMode: String, CaseIterable {
    case system
    case light
    case dark

    var title: String {
        switch self {
        case .system:
            return "システム"
        case .light:
            return "ライト"
        case .dark:
            return "ダーク"
        }
    }

    var colourScheme: ColorScheme? {
        switch self {
        case .system:
            return nil
        case .light:
            return .light
        case .dark:
            return .dark
        }
    }
}

@MainActor
final class RendererRuntime: ObservableObject {
    @Published var socketPath: String
    @Published var eventSocketPath: String
    @Published var statusMessage: String = "初期化中..."
    @Published var fallbackMessage: String?
    @Published var document: RenderDocument?
    @Published var lastAction: String?

    private let server: UnixSocketServer
    private let eventForwarder: EventForwarder
    private let bootstrapper = ControllerBootstrapper()
    private var hasStarted = false
    private let decoder = PropertyListDecoder()

    init() {
        let env = ProcessInfo.processInfo.environment
        let configuredSocketPath = env["STARGRACE_SOCKET_PATH"] ?? "/tmp/stargrace.sock"
        let configuredEventSocketPath = env["STARGRACE_EVENT_SOCKET_PATH"] ?? "/tmp/stargrace-events.sock"

        socketPath = configuredSocketPath
        eventSocketPath = configuredEventSocketPath
        server = UnixSocketServer(socketPath: configuredSocketPath)
        eventForwarder = EventForwarder(socketPath: configuredEventSocketPath)
    }

    func start() {
        guard !hasStarted else {
            return
        }
        hasStarted = true

        do {
            try server.start { [weak self] incomingPayload in
                Task { @MainActor in
                    self?.applyIncomingPayload(incomingPayload)
                }
            }
            statusMessage = "接続待機中: \(socketPath)"
        } catch {
            statusMessage = "ソケット起動に失敗: \(error.localizedDescription)"
            return
        }

        bootstrapper.launchIfConfigured(socketPath: socketPath, eventSocketPath: eventSocketPath)
    }

    func handleAction(_ action: String?, value: String? = nil) {
        guard let action, !action.isEmpty else {
            lastAction = "Button タップ (action 未定義)"
            return
        }

        do {
            try eventForwarder.sendAction(action, value: value)
            if let value, !value.isEmpty {
                lastAction = "イベント送信: \(action) [\(value)]"
            } else {
                lastAction = "イベント送信: \(action)"
            }
            statusMessage = "イベントを送信しました"
        } catch {
            lastAction = "イベント送信失敗: \(action)"
            statusMessage = "イベント送信に失敗: \(error.localizedDescription)"
        }
    }

    private func applyIncomingPayload(_ incomingPayload: Data) {
        if let decoded = try? decoder.decode(RenderDocument.self, from: incomingPayload),
           decoded.type == "render",
           decoded.root != nil {
            document = decoded
            fallbackMessage = nil
            statusMessage = "SDUI ドキュメントを受信しました"
            return
        }

        fallbackMessage = String(data: incomingPayload, encoding: .utf8)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        document = nil
        if fallbackMessage?.isEmpty == false {
            statusMessage = "プレーンテキストを受信しました"
        } else {
            statusMessage = "未対応フォーマットを受信しました"
        }
    }
}

struct ContentView: View {
    @EnvironmentObject private var runtime: RendererRuntime

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Stargrace Renderer")
                .font(.system(size: 24, weight: .bold))
            Text("Render Socket: \(runtime.socketPath)")
                .font(.system(size: 12, weight: .regular))
            Text("Event Socket: \(runtime.eventSocketPath)")
                .font(.system(size: 12, weight: .regular))
            Text(runtime.statusMessage)
                .font(.system(size: 13, weight: .regular))
                .foregroundStyle(.secondary)
            if let lastAction = runtime.lastAction {
                Text(lastAction)
                    .font(.system(size: 12, weight: .regular))
                    .foregroundStyle(.secondary)
            }
            Divider()

            Group {
                if let root = runtime.document?.root {
                    DynamicNodeView(node: root, onAction: runtime.handleAction)
                } else if let fallbackMessage = runtime.fallbackMessage {
                    Text(fallbackMessage)
                        .font(.system(size: 18, weight: .regular))
                } else {
                    Text("受信待機中...")
                        .font(.system(size: 18, weight: .regular))
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        }
        .padding(24)
        .frame(minWidth: 640, minHeight: 420)
        .onAppear {
            NSApplication.shared.activate(ignoringOtherApps: true)
        }
    }
}

struct DynamicNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?) -> Void

    var body: some View {
        renderNode(node)
    }

    private func renderNode(_ node: ComponentNode) -> AnyView {
        switch node.kind {
        case .vstack:
            return AnyView(
                VStack(alignment: .leading, spacing: node.spacing ?? 8) {
                    renderChildren(node.children ?? [])
                }
            )
        case .hstack:
            return AnyView(
                HStack(alignment: .center, spacing: node.spacing ?? 8) {
                    renderChildren(node.children ?? [])
                }
            )
        case .list:
            return AnyView(
                List {
                    renderChildren(node.children ?? [])
                }
                .frame(minHeight: 140, maxHeight: 220)
            )
        case .scrollview:
            return AnyView(
                ScrollView {
                    VStack(alignment: .leading, spacing: node.spacing ?? 8) {
                        renderChildren(node.children ?? [])
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                .frame(minHeight: 120, maxHeight: 200)
            )
        case .text:
            return AnyView(
                Text(node.text ?? "")
                    .font(.system(size: 16, weight: .regular))
            )
        case .textfield:
            return AnyView(
                TextFieldNodeView(node: node, onAction: onAction)
            )
        case .button:
            return AnyView(
                Button(node.text ?? "Button") {
                    onAction(node.action, nil)
                }
                .buttonStyle(.borderedProminent)
            )
        }
    }

    @ViewBuilder
    private func renderChildren(_ children: [ComponentNode]) -> some View {
        ForEach(Array(children.enumerated()), id: \.offset) { _, child in
            DynamicNodeView(node: child, onAction: onAction)
        }
    }
}

struct TextFieldNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?) -> Void

    @State private var text: String

    init(node: ComponentNode, onAction: @escaping (String?, String?) -> Void) {
        self.node = node
        self.onAction = onAction
        _text = State(initialValue: node.value ?? "")
    }

    var body: some View {
        TextField(node.placeholder ?? "", text: $text)
            .textFieldStyle(.roundedBorder)
            .onSubmit {
                onAction(node.action, text)
                text = ""
            }
    }
}

final class AppLifecycleDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        let app = NSApplication.shared
        _ = app.setActivationPolicy(.regular)

        DispatchQueue.main.asyncAfter(deadline: .now() + 0.1) {
            app.activate(ignoringOtherApps: true)
            for window in app.windows {
                window.collectionBehavior.insert(.moveToActiveSpace)
                window.center()
                window.makeKeyAndOrderFront(nil)
                window.orderFrontRegardless()
            }
        }
    }
}

@main
struct StargraceRendererApp: App {
    @NSApplicationDelegateAdaptor(AppLifecycleDelegate.self) private var appDelegate
    @StateObject private var runtime = RendererRuntime()
    @AppStorage("stargrace.appearance_mode") private var appearanceModeRawValue = AppearanceMode.system.rawValue

    private var appearanceMode: AppearanceMode {
        get {
            AppearanceMode(rawValue: appearanceModeRawValue) ?? .system
        }
        set {
            appearanceModeRawValue = newValue.rawValue
        }
    }

    init() {
        _ = NSApplication.shared.setActivationPolicy(.regular)
    }

    var body: some Scene {
        WindowGroup {
            ContentView()
                .environmentObject(runtime)
                .preferredColorScheme(appearanceMode.colourScheme)
                .task {
                    runtime.start()
                }
        }
        .commands {
            CommandMenu("Stargrace") {
                Button("+1") {
                    runtime.handleAction("increment")
                }
                .keyboardShortcut("=", modifiers: [.command])

                Button("-1") {
                    runtime.handleAction("decrement")
                }
                .keyboardShortcut("-", modifiers: [.command])

                Button("Reset") {
                    runtime.handleAction("reset")
                }
                .keyboardShortcut("0", modifiers: [.command])

                Divider()

                Picker("外観", selection: $appearanceModeRawValue) {
                    ForEach(AppearanceMode.allCases, id: \.rawValue) { mode in
                        Text(mode.title).tag(mode.rawValue)
                    }
                }
            }
        }
    }
}

final class ControllerBootstrapper {
    private var process: Process?

    func launchIfConfigured(socketPath: String, eventSocketPath: String) {
        let env = ProcessInfo.processInfo.environment
        guard let executablePath = resolveControllerPath(environment: env) else {
            NSLog("Controller を検出できなかったため起動を省略します")
            return
        }

        let launchMessage = env["STARGRACE_BOOTSTRAP_MESSAGE"] ?? "Stargrace Counter"
        let launchMode = env["STARGRACE_BOOTSTRAP_MODE"] ?? "counter"

        let process = Process()
        process.executableURL = URL(fileURLWithPath: executablePath)
        process.arguments = [
            "--socket", socketPath,
            "--event-socket", eventSocketPath,
            "--message", launchMessage,
            "--mode", launchMode,
        ]

        let stdioPipe = Pipe()
        process.standardOutput = stdioPipe
        process.standardError = stdioPipe

        do {
            try process.run()
            self.process = process
            consumeLogs(from: stdioPipe.fileHandleForReading)
        } catch {
            NSLog("Controller の起動に失敗しました: %@", error.localizedDescription)
        }
    }

    private func consumeLogs(from fileHandle: FileHandle) {
        fileHandle.readabilityHandler = { handle in
            let data = handle.availableData
            guard !data.isEmpty, let text = String(data: data, encoding: .utf8) else {
                return
            }
            NSLog("%@", text.trimmingCharacters(in: .newlines))
        }
    }

    private func resolveControllerPath(environment: [String: String]) -> String? {
        if let configuredPath = environment["STARGRACE_CONTROLLER_PATH"], !configuredPath.isEmpty {
            return configuredPath
        }

        if let executablePath = Bundle.main.executablePath {
            let siblingControllerPath = URL(fileURLWithPath: executablePath)
                .deletingLastPathComponent()
                .appendingPathComponent("stargrace-controller")
                .path
            if FileManager.default.isExecutableFile(atPath: siblingControllerPath) {
                return siblingControllerPath
            }
        }

        return nil
    }

    func stop() {
        guard let process else {
            return
        }

        if process.isRunning {
            process.terminate()
        }
        self.process = nil
    }

    deinit {
        stop()
    }
}

enum EventForwarderError: LocalizedError {
    case socketCreationFailed(code: Int32)
    case pathTooLong
    case connectFailed(code: Int32)
    case writeFailed(code: Int32)

    var errorDescription: String? {
        switch self {
        case let .socketCreationFailed(code):
            return "event socket 作成に失敗しました (errno=\(code))"
        case .pathTooLong:
            return "event socket パスが長すぎます"
        case let .connectFailed(code):
            return "event socket 接続に失敗しました (errno=\(code))"
        case let .writeFailed(code):
            return "event 送信に失敗しました (errno=\(code))"
        }
    }
}

final class EventForwarder {
    private let socketPath: String
    private let encoder: PropertyListEncoder

    init(socketPath: String) {
        self.socketPath = socketPath
        let encoder = PropertyListEncoder()
        encoder.outputFormat = .binary
        self.encoder = encoder
    }

    func sendAction(_ action: String, value: String? = nil) throws {
        let event = EventMessage(action: action, value: value)
        let payload = try encoder.encode(event)
        try send(payload)
    }

    private func send(_ payload: Data) throws {
        let fd = socket(AF_UNIX, SOCK_STREAM, 0)
        guard fd >= 0 else {
            throw EventForwarderError.socketCreationFailed(code: errno)
        }
        defer {
            close(fd)
        }

        var address = sockaddr_un()
        address.sun_family = sa_family_t(AF_UNIX)

        let pathCString = socketPath.utf8CString
        let pathMaxLength = MemoryLayout.size(ofValue: address.sun_path)
        guard pathCString.count <= pathMaxLength else {
            throw EventForwarderError.pathTooLong
        }

        socketPath.withCString { cString in
            withUnsafeMutablePointer(to: &address.sun_path) { sunPathPointer in
                let destination = UnsafeMutableRawPointer(sunPathPointer).assumingMemoryBound(to: CChar.self)
                _ = strncpy(destination, cString, pathMaxLength - 1)
            }
        }

        let connectResult = withUnsafePointer(to: &address) { pointer in
            pointer.withMemoryRebound(to: sockaddr.self, capacity: 1) { sockaddrPointer in
                connect(fd, sockaddrPointer, socklen_t(MemoryLayout<sockaddr_un>.size))
            }
        }

        guard connectResult == 0 else {
            throw EventForwarderError.connectFailed(code: errno)
        }

        let didWriteAll = payload.withUnsafeBytes { rawBuffer -> Bool in
            guard let baseAddress = rawBuffer.baseAddress else {
                return false
            }

            var offset = 0
            while offset < payload.count {
                let written = write(fd, baseAddress.advanced(by: offset), payload.count - offset)
                if written <= 0 {
                    return false
                }
                offset += written
            }
            return true
        }

        guard didWriteAll else {
            throw EventForwarderError.writeFailed(code: errno)
        }
    }
}

enum UnixSocketServerError: LocalizedError {
    case socketCreationFailed(code: Int32)
    case pathTooLong
    case bindFailed(code: Int32)
    case listenFailed(code: Int32)

    var errorDescription: String? {
        switch self {
        case let .socketCreationFailed(code):
            return "socket 作成に失敗しました (errno=\(code))"
        case .pathTooLong:
            return "ソケットパスが長すぎます"
        case let .bindFailed(code):
            return "bind に失敗しました (errno=\(code))"
        case let .listenFailed(code):
            return "listen に失敗しました (errno=\(code))"
        }
    }
}

final class UnixSocketServer: @unchecked Sendable {
    private let socketPath: String
    private let queue = DispatchQueue(label: "stargrace.renderer.socket")
    private var serverFD: Int32 = -1
    private var isRunning = false

    init(socketPath: String) {
        self.socketPath = socketPath
    }

    func start(onMessage: @escaping @Sendable (Data) -> Void) throws {
        guard !isRunning else {
            return
        }
        isRunning = true

        unlink(socketPath)

        let fd = socket(AF_UNIX, SOCK_STREAM, 0)
        guard fd >= 0 else {
            throw UnixSocketServerError.socketCreationFailed(code: errno)
        }
        serverFD = fd

        var address = sockaddr_un()
        address.sun_family = sa_family_t(AF_UNIX)

        let pathCString = socketPath.utf8CString
        let pathMaxLength = MemoryLayout.size(ofValue: address.sun_path)
        guard pathCString.count <= pathMaxLength else {
            throw UnixSocketServerError.pathTooLong
        }

        socketPath.withCString { cString in
            withUnsafeMutablePointer(to: &address.sun_path) { sunPathPointer in
                let destination = UnsafeMutableRawPointer(sunPathPointer).assumingMemoryBound(to: CChar.self)
                _ = strncpy(destination, cString, pathMaxLength - 1)
            }
        }

        let bindResult = withUnsafePointer(to: &address) { pointer in
            pointer.withMemoryRebound(to: sockaddr.self, capacity: 1) { sockaddrPointer in
                bind(fd, sockaddrPointer, socklen_t(MemoryLayout<sockaddr_un>.size))
            }
        }

        guard bindResult == 0 else {
            stop()
            throw UnixSocketServerError.bindFailed(code: errno)
        }

        guard listen(fd, SOMAXCONN) == 0 else {
            stop()
            throw UnixSocketServerError.listenFailed(code: errno)
        }

        queue.async { [weak self] in
            self?.acceptLoop(onMessage: onMessage)
        }
    }

    func stop() {
        isRunning = false

        if serverFD >= 0 {
            _ = shutdown(serverFD, SHUT_RDWR)
            close(serverFD)
            serverFD = -1
        }

        unlink(socketPath)
    }

    deinit {
        stop()
    }

    private func acceptLoop(onMessage: @escaping @Sendable (Data) -> Void) {
        while isRunning {
            let clientFD = accept(serverFD, nil, nil)
            if clientFD < 0 {
                if isRunning && errno != EINTR {
                    NSLog("accept 失敗: errno=%d", errno)
                }
                continue
            }

            var bytes = [UInt8](repeating: 0, count: 4096)
            var messageBytes: [UInt8] = []

            while true {
                let count = read(clientFD, &bytes, bytes.count)
                if count > 0 {
                    messageBytes.append(contentsOf: bytes[0..<count])
                    continue
                }
                break
            }

            close(clientFD)

            guard !messageBytes.isEmpty else {
                continue
            }

            onMessage(Data(messageBytes))
        }
    }
}
