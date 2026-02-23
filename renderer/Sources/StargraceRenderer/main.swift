import Foundation
import SwiftUI

@MainActor
final class RendererRuntime: ObservableObject {
    @Published var message: String = "受信待機中..."
    @Published var socketPath: String

    private let server: UnixSocketServer
    private let bootstrapper = ControllerBootstrapper()
    private var hasStarted = false

    init() {
        let env = ProcessInfo.processInfo.environment
        let configuredSocketPath = env["STARGRACE_SOCKET_PATH"] ?? "/tmp/stargrace.sock"
        socketPath = configuredSocketPath
        server = UnixSocketServer(socketPath: configuredSocketPath)
    }

    func start() {
        guard !hasStarted else {
            return
        }
        hasStarted = true

        do {
            try server.start { [weak self] incomingMessage in
                Task { @MainActor in
                    self?.message = incomingMessage
                }
            }
            message = "接続待機中: \(socketPath)"
        } catch {
            message = "ソケット起動に失敗: \(error.localizedDescription)"
            return
        }

        bootstrapper.launchIfConfigured(socketPath: socketPath)
    }

}

struct ContentView: View {
    @EnvironmentObject private var runtime: RendererRuntime

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Stargrace Renderer")
                .font(.system(size: 24, weight: .bold))
            Text("Socket: \(runtime.socketPath)")
                .font(.system(size: 13, weight: .medium))
            Divider()
            Text(runtime.message)
                .font(.system(size: 18, weight: .regular))
                .frame(maxWidth: .infinity, alignment: .leading)
            Spacer()
        }
        .padding(24)
        .frame(minWidth: 520, minHeight: 240)
    }
}

@main
struct StargraceRendererApp: App {
    @StateObject private var runtime = RendererRuntime()

    var body: some Scene {
        WindowGroup {
            ContentView()
                .environmentObject(runtime)
                .task {
                    runtime.start()
                }
        }
    }
}

final class ControllerBootstrapper {
    private var process: Process?

    func launchIfConfigured(socketPath: String) {
        let env = ProcessInfo.processInfo.environment
        guard let executablePath = env["STARGRACE_CONTROLLER_PATH"], !executablePath.isEmpty else {
            return
        }

        let launchMessage = env["STARGRACE_BOOTSTRAP_MESSAGE"] ?? "Hello Stargrace from Go Controller"
        let process = Process()
        process.executableURL = URL(fileURLWithPath: executablePath)
        process.arguments = [
            "--socket", socketPath,
            "--message", launchMessage,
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

    func stop() {
        guard let process else {
            return
        }

        if process.isRunning {
            process.terminate()
        }
        self.process = nil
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

    func start(onMessage: @escaping @Sendable (String) -> Void) throws {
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

    private func acceptLoop(onMessage: @escaping @Sendable (String) -> Void) {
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

            let text = String(decoding: messageBytes, as: UTF8.self)
                .trimmingCharacters(in: .whitespacesAndNewlines)
            onMessage(text)
        }
    }
}
