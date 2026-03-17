import Foundation
import SwiftUI
#if os(macOS)
import AppKit
#endif

struct RenderDocument: Codable, Sendable {
    let type: String
    let root: ComponentNode?
}

struct RenderPatchDocument: Codable, Sendable {
    let type: String
    let updates: [NodeUpdate]
}

struct NodeUpdate: Codable, Sendable {
    let id: String
    let node: ComponentNode?
}

enum ComponentKind: String, Codable, Sendable {
    case vstack
    case hstack
    case list
    case scrollview
    case linechart
    case text
    case textfield
    case button
    case navigationstack
    case screen
    case toggle
    case picker
    case slider
    case datepicker
    case asyncstate
    case validation
}

struct SelectOption: Codable, Sendable {
    let value: String
    let label: String?
}

struct ComponentNode: Codable, Sendable {
    let kind: ComponentKind
    let id: String?
    let title: String?
    let text: String?
    let placeholder: String?
    let value: String?
    let bool: Bool?
    let number: Double?
    let step: Double?
    let dateValue: String?
    let state: String?
    let options: [SelectOption]?
    let values: [Double]?
    let min: Double?
    let max: Double?
    let unit: String?
    let series: [LineChartSeries]?
    let thresholds: [LineChartThreshold]?
    let chartXAxisMode: String?
    let chartXAxisWindow: Int?
    let action: String?
    let spacing: Double?
    let children: [ComponentNode]?
    let padding: Double?
    let alignment: String?
    let font: String?
    let colour: String?
    let colourToken: String?
    let accessibilityLabel: String?
    let accessibilityHint: String?
    let accessibilityValue: String?
    let size: Double?

    private enum CodingKeys: String, CodingKey {
        case kind
        case id
        case title
        case text
        case placeholder
        case value
        case bool
        case number
        case step
        case dateValue = "date_value"
        case state
        case options
        case values
        case min
        case max
        case unit
        case series
        case thresholds
        case chartXAxisMode = "chart_x_axis_mode"
        case chartXAxisWindow = "chart_x_axis_window"
        case action
        case spacing
        case children
        case padding
        case alignment
        case font
        case colour
        case colourToken = "colour_token"
        case accessibilityLabel = "accessibility_label"
        case accessibilityHint = "accessibility_hint"
        case accessibilityValue = "accessibility_value"
        case size
    }

    init(
        kind: ComponentKind,
        id: String? = nil,
        title: String? = nil,
        text: String? = nil,
        placeholder: String? = nil,
        value: String? = nil,
        bool: Bool? = nil,
        number: Double? = nil,
        step: Double? = nil,
        dateValue: String? = nil,
        state: String? = nil,
        options: [SelectOption]? = nil,
        values: [Double]? = nil,
        min: Double? = nil,
        max: Double? = nil,
        unit: String? = nil,
        series: [LineChartSeries]? = nil,
        thresholds: [LineChartThreshold]? = nil,
        chartXAxisMode: String? = nil,
        chartXAxisWindow: Int? = nil,
        action: String? = nil,
        spacing: Double? = nil,
        children: [ComponentNode]? = nil,
        padding: Double? = nil,
        alignment: String? = nil,
        font: String? = nil,
        colour: String? = nil,
        colourToken: String? = nil,
        accessibilityLabel: String? = nil,
        accessibilityHint: String? = nil,
        accessibilityValue: String? = nil,
        size: Double? = nil
    ) {
        self.kind = kind
        self.id = id
        self.title = title
        self.text = text
        self.placeholder = placeholder
        self.value = value
        self.bool = bool
        self.number = number
        self.step = step
        self.dateValue = dateValue
        self.state = state
        self.options = options
        self.values = values
        self.min = min
        self.max = max
        self.unit = unit
        self.series = series
        self.thresholds = thresholds
        self.chartXAxisMode = chartXAxisMode
        self.chartXAxisWindow = chartXAxisWindow
        self.action = action
        self.spacing = spacing
        self.children = children
        self.padding = padding
        self.alignment = alignment
        self.font = font
        self.colour = colour
        self.colourToken = colourToken
        self.accessibilityLabel = accessibilityLabel
        self.accessibilityHint = accessibilityHint
        self.accessibilityValue = accessibilityValue
        self.size = size
    }
}

struct LineChartSeries: Codable, Sendable {
    let name: String?
    let values: [Double]
    let colour: String?
}

struct LineChartThreshold: Codable, Sendable {
    let value: Double
    let label: String?
    let colour: String?
}

struct EventPayload: Encodable, Sendable {
    let string: String?
    let number: Double?
    let bool: Bool?

    init(string: String? = nil, number: Double? = nil, bool: Bool? = nil) {
        self.string = string
        self.number = number
        self.bool = bool
    }
}

struct EventMessage: Encodable, Sendable {
    let type: String
    let action: String
    let value: String?
    let payload: EventPayload?

    init(action: String, value: String? = nil, payload: EventPayload? = nil) {
        self.type = "event"
        self.action = action
        self.value = value
        if let payload {
            self.payload = payload
        } else if let value, !value.isEmpty {
            self.payload = EventPayload(string: value)
        } else {
            self.payload = nil
        }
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

enum RuntimeTransportMode: String {
    case auto
    case socket
    case tcp
    case embedded

    static func resolve(environment: [String: String]) -> RuntimeTransportMode {
        let rawValue = environment["STARGRACE_RUNTIME_MODE"]?
            .trimmingCharacters(in: .whitespacesAndNewlines)
            .lowercased() ?? "auto"
        let configured = RuntimeTransportMode(rawValue: rawValue) ?? .auto
        if configured != .auto {
            return configured
        }

#if os(macOS)
        return .socket
#else
        return .embedded
#endif
    }

    var title: String {
        switch self {
        case .auto:
            return "auto"
        case .socket:
            return "socket"
        case .tcp:
            return "tcp"
        case .embedded:
            return "embedded"
        }
    }
}

extension ComponentNode {
    static func vstack(id: String? = nil, spacing: Double? = nil, children: [ComponentNode] = []) -> ComponentNode {
        ComponentNode(
            kind: .vstack,
            id: id,
            text: nil,
            placeholder: nil,
            value: nil,
            values: nil,
            action: nil,
            spacing: spacing,
            children: children
        )
    }

    static func hstack(id: String? = nil, spacing: Double? = nil, children: [ComponentNode] = []) -> ComponentNode {
        ComponentNode(
            kind: .hstack,
            id: id,
            text: nil,
            placeholder: nil,
            value: nil,
            values: nil,
            action: nil,
            spacing: spacing,
            children: children
        )
    }

    static func list(id: String? = nil, children: [ComponentNode] = []) -> ComponentNode {
        ComponentNode(
            kind: .list,
            id: id,
            text: nil,
            placeholder: nil,
            value: nil,
            values: nil,
            action: nil,
            spacing: nil,
            children: children
        )
    }

    static func scrollView(id: String? = nil, children: [ComponentNode] = []) -> ComponentNode {
        ComponentNode(
            kind: .scrollview,
            id: id,
            text: nil,
            placeholder: nil,
            value: nil,
            values: nil,
            action: nil,
            spacing: nil,
            children: children
        )
    }

    static func lineChart(id: String? = nil, values: [Double] = []) -> ComponentNode {
        ComponentNode(
            kind: .linechart,
            id: id,
            text: nil,
            placeholder: nil,
            value: nil,
            values: values,
            min: nil,
            max: nil,
            unit: nil,
            series: nil,
            thresholds: nil,
            action: nil,
            spacing: nil,
            children: nil
        )
    }

    static func text(_ value: String, id: String? = nil) -> ComponentNode {
        ComponentNode(
            kind: .text,
            id: id,
            text: value,
            placeholder: nil,
            value: nil,
            values: nil,
            action: nil,
            spacing: nil,
            children: nil
        )
    }

    static func textField(
        id: String? = nil,
        placeholder: String? = nil,
        value: String? = nil,
        action: String? = nil
    ) -> ComponentNode {
        ComponentNode(
            kind: .textfield,
            id: id,
            text: nil,
            placeholder: placeholder,
            value: value,
            values: nil,
            action: action,
            spacing: nil,
            children: nil
        )
    }

    static func button(_ label: String, action: String? = nil, id: String? = nil) -> ComponentNode {
        ComponentNode(
            kind: .button,
            id: id,
            text: label,
            placeholder: nil,
            value: nil,
            values: nil,
            action: action,
            spacing: nil,
            children: nil
        )
    }
}

final class EmbeddedCounterController {
    private enum Action {
        static let increment = "increment"
        static let decrement = "decrement"
        static let reset = "reset"
        static let addNote = "add_note"
    }

    private let title: String
    private let encoder = JSONEncoder()
    private var counter = 0
    private var notes = ["Stargrace Framework", "Phase 4"]
    private var eventLog: [String] = []
    private var onPayload: ((Data) -> Void)?

    init(title: String) {
        self.title = title.isEmpty ? "Stargrace Counter" : title
    }

    func start(onPayload: @escaping (Data) -> Void) throws {
        self.onPayload = onPayload
        try emitRenderDocument()
    }

    func sendAction(_ action: String, value: String?) throws {
        guard applyAction(action: action, value: value) else {
            return
        }
        try emitRenderDocument()
    }

    private func applyAction(action: String, value: String?) -> Bool {
        let trimmedAction = action.trimmingCharacters(in: .whitespacesAndNewlines)
        switch trimmedAction {
        case Action.increment:
            counter += 1
            appendEventLog("+1 -> \(counter)")
            return true
        case Action.decrement:
            counter -= 1
            appendEventLog("-1 -> \(counter)")
            return true
        case Action.reset:
            counter = 0
            appendEventLog("reset -> 0")
            return true
        case Action.addNote:
            let note = value?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
            guard !note.isEmpty else {
                return false
            }
            notes.append(note)
            appendEventLog("note: \(note)")
            return true
        default:
            return false
        }
    }

    private func emitRenderDocument() throws {
        guard let onPayload else {
            return
        }

        let payload = try encoder.encode(buildDocument())
        onPayload(payload)
    }

    private func buildDocument() -> RenderDocument {
        RenderDocument(
            type: "render",
            root: .vstack(
                id: "root",
                spacing: 14,
                children: [
                    .text(title, id: "title"),
                    .hstack(
                        id: "counter_actions",
                        spacing: 12,
                        children: [
                            .text("Count: \(counter)", id: "count"),
                            .button("+1", action: Action.increment),
                            .button("-1", action: Action.decrement),
                            .button("Reset", action: Action.reset),
                        ]
                    ),
                    .textField(
                        id: "note_input",
                        placeholder: "メモを入力して Enter",
                        value: "",
                        action: Action.addNote
                    ),
                    .text("Notes", id: "notes_title"),
                    renderNotes(),
                    .text("Event Log", id: "event_title"),
                    renderEventLog(),
                ]
            )
        )
    }

    private func renderNotes() -> ComponentNode {
        let noteChildren = notes.isEmpty
            ? [ComponentNode.text("まだメモはありません")]
            : notes.map { ComponentNode.text($0) }
        return .list(id: "notes_list", children: noteChildren)
    }

    private func renderEventLog() -> ComponentNode {
        let entries = eventLog.isEmpty
            ? [ComponentNode.text("イベント待機中")]
            : eventLog.reversed().map { ComponentNode.text($0) }

        return .scrollView(
            id: "event_log",
            children: [
                .vstack(spacing: 6, children: entries),
            ]
        )
    }

    private func appendEventLog(_ entry: String) {
        eventLog.append(entry)
        let maxEventLogSize = 30
        if eventLog.count > maxEventLogSize {
            eventLog = Array(eventLog.suffix(maxEventLogSize))
        }
    }
}

private enum DecodedPayload: Sendable {
    case render(RenderDocument)
    case patch(RenderPatchDocument)
    case fallback(String?)
}

private enum RenderUpdateThrottle {
    static let defaultMaxFPS = 30
    static let maxAllowedFPS = 120

    static func resolveMaxFPS(environment: [String: String]) -> Int {
        guard let rawValue = environment["STARGRACE_RENDER_MAX_FPS"]?
            .trimmingCharacters(in: .whitespacesAndNewlines),
              !rawValue.isEmpty,
              let parsedValue = Int(rawValue) else {
            return defaultMaxFPS
        }

        return max(1, min(parsedValue, maxAllowedFPS))
    }
}

@MainActor
final class RendererRuntime: ObservableObject {
    @Published var socketPath: String
    @Published var eventSocketPath: String
    @Published var transportModeName: String
    @Published var statusMessage: String = "初期化中..."
    @Published var fallbackMessage: String?
    @Published var document: RenderDocument?
    @Published var lastAction: String?
    @Published var inspectorIncomingHistory: [String] = []
    @Published var inspectorEventHistory: [String] = []
    @Published var inspectorLastPayloadDump: String = ""

    private let transportMode: RuntimeTransportMode
    private let server: UnixSocketServer?
    private let tcpServer: TCPSocketServer?
    private let eventForwarder: EventForwarder?
    private let tcpEventForwarder: TCPEventForwarder?
    private let embeddedController: EmbeddedCounterController?
#if os(macOS)
    private let bootstrapper: ControllerBootstrapper?
#endif
    private let renderMaxFPS: Int
    private var hasStarted = false
    private var pendingPayload: Data?
    private var isPayloadFlushScheduled = false
    private var lastRenderApplyUptimeNanoseconds: UInt64 = 0
    private var hasReceivedRenderableDocument = false

    init() {
        let env = ProcessInfo.processInfo.environment
        let configuredSocketPath = env["STARGRACE_SOCKET_PATH"] ?? "/tmp/stargrace.sock"
        let configuredEventSocketPath = env["STARGRACE_EVENT_SOCKET_PATH"] ?? "/tmp/stargrace-events.sock"
        let launchMessage = env["STARGRACE_BOOTSTRAP_MESSAGE"] ?? "Stargrace Counter"
        let tcpPort = Int(env["STARGRACE_TCP_PORT"] ?? "19800") ?? 19800
        let resolvedTransportMode = RuntimeTransportMode.resolve(environment: env)

        socketPath = configuredSocketPath
        eventSocketPath = configuredEventSocketPath
        transportMode = resolvedTransportMode
        transportModeName = resolvedTransportMode.title
        renderMaxFPS = RenderUpdateThrottle.resolveMaxFPS(environment: env)

        switch resolvedTransportMode {
        case .socket:
            server = UnixSocketServer(socketPath: configuredSocketPath)
            eventForwarder = EventForwarder(socketPath: configuredEventSocketPath)
            tcpServer = nil
            tcpEventForwarder = nil
            embeddedController = nil
#if os(macOS)
            bootstrapper = ControllerBootstrapper()
#endif
        case .tcp:
            tcpServer = TCPSocketServer(port: tcpPort)
            tcpEventForwarder = TCPEventForwarder(host: "127.0.0.1", port: tcpPort + 1)
            server = nil
            eventForwarder = nil
            embeddedController = nil
#if os(macOS)
            bootstrapper = ControllerBootstrapper()
#endif
        case .embedded, .auto:
            server = nil
            eventForwarder = nil
            tcpServer = nil
            tcpEventForwarder = nil
            embeddedController = EmbeddedCounterController(title: launchMessage)
#if os(macOS)
            bootstrapper = nil
#endif
        }
    }

    func start() {
        guard !hasStarted else {
            return
        }
        hasStarted = true

        switch transportMode {
        case .socket:
            guard let server else {
                statusMessage = "socket backend の初期化に失敗しました"
                return
            }

            do {
                try server.start { [weak self] incomingPayload in
                    Task { @MainActor in
                        self?.enqueueIncomingPayload(incomingPayload)
                    }
                }
                statusMessage = "接続待機中(\(transportModeName)): \(socketPath)"
            } catch {
                statusMessage = "ソケット起動に失敗: \(error.localizedDescription)"
                return
            }

#if os(macOS)
            bootstrapper?.launchIfConfigured(socketPath: socketPath, eventSocketPath: eventSocketPath)
#endif

        case .tcp:
            guard let tcpServer else {
                statusMessage = "TCP backend の初期化に失敗しました"
                return
            }

            do {
                try tcpServer.start { [weak self] incomingPayload in
                    Task { @MainActor in
                        self?.enqueueIncomingPayload(incomingPayload)
                    }
                }
                statusMessage = "TCP 接続待機中: port \(tcpServer.port)"
            } catch {
                statusMessage = "TCP 起動に失敗: \(error.localizedDescription)"
                return
            }

#if os(macOS)
            bootstrapper?.launchIfConfigured(socketPath: socketPath, eventSocketPath: eventSocketPath, transport: "tcp", port: tcpServer.port)
#endif

        case .embedded, .auto:
            guard let embeddedController else {
                statusMessage = "embedded backend の初期化に失敗しました"
                return
            }

            do {
                try embeddedController.start { [weak self] incomingPayload in
                    Task { @MainActor in
                        self?.enqueueIncomingPayload(incomingPayload)
                    }
                }
                statusMessage = "埋め込み Controller を起動しました"
            } catch {
                statusMessage = "埋め込み Controller の起動に失敗: \(error.localizedDescription)"
            }
        }
    }

    func handleAction(_ action: String?, value: String? = nil, payload: EventPayload? = nil) {
        guard let action, !action.isEmpty else {
            lastAction = "Button タップ (action 未定義)"
            return
        }

        switch transportMode {
        case .socket:
            guard let eventForwarder else {
                lastAction = "イベント送信失敗: \(action)"
                statusMessage = "socket backend の初期化に失敗しました"
                return
            }

            do {
                try eventForwarder.sendAction(action, value: value, payload: payload)
                if let value, !value.isEmpty {
                    lastAction = "イベント送信: \(action) [\(value)]"
                } else {
                    lastAction = "イベント送信: \(action)"
                }
                appendInspectorEvent(lastAction ?? action)
                statusMessage = "イベントを送信しました"
            } catch {
                lastAction = "イベント送信失敗: \(action)"
                statusMessage = "イベント送信に失敗: \(error.localizedDescription)"
            }

        case .tcp:
            guard let tcpEventForwarder else {
                lastAction = "イベント送信失敗: \(action)"
                statusMessage = "TCP backend の初期化に失敗しました"
                return
            }

            do {
                try tcpEventForwarder.sendAction(action, value: value, payload: payload)
                if let value, !value.isEmpty {
                    lastAction = "イベント送信: \(action) [\(value)]"
                } else {
                    lastAction = "イベント送信: \(action)"
                }
                appendInspectorEvent(lastAction ?? action)
                statusMessage = "イベントを送信しました (TCP)"
            } catch {
                lastAction = "イベント送信失敗: \(action)"
                statusMessage = "TCP イベント送信に失敗: \(error.localizedDescription)"
            }

        case .embedded, .auto:
            guard let embeddedController else {
                lastAction = "イベント適用失敗: \(action)"
                statusMessage = "embedded backend の初期化に失敗しました"
                return
            }

            do {
                try embeddedController.sendAction(action, value: value)
                if let value, !value.isEmpty {
                    lastAction = "イベント適用: \(action) [\(value)]"
                } else {
                    lastAction = "イベント適用: \(action)"
                }
                appendInspectorEvent(lastAction ?? action)
                statusMessage = "埋め込み Controller を更新しました"
            } catch {
                statusMessage = "イベント適用に失敗: \(error.localizedDescription)"
            }
        }
    }

    private func enqueueIncomingPayload(_ incomingPayload: Data) {
        pendingPayload = incomingPayload
        schedulePayloadFlushIfNeeded()
    }

    private func schedulePayloadFlushIfNeeded() {
        guard !isPayloadFlushScheduled else {
            return
        }
        isPayloadFlushScheduled = true

        let delayNanoseconds = computeFlushDelayNanoseconds()
        Task { [weak self] in
            if delayNanoseconds > 0 {
                try? await Task.sleep(nanoseconds: delayNanoseconds)
            }
            await self?.flushPendingPayload()
        }
    }

    private func computeFlushDelayNanoseconds() -> UInt64 {
        guard renderMaxFPS > 0 else {
            return 0
        }

        let renderIntervalNanoseconds = UInt64(1_000_000_000 / renderMaxFPS)
        let now = DispatchTime.now().uptimeNanoseconds
        let nextAvailableTime = lastRenderApplyUptimeNanoseconds &+ renderIntervalNanoseconds
        if now >= nextAvailableTime {
            return 0
        }
        return nextAvailableTime - now
    }

    private func flushPendingPayload() async {
        isPayloadFlushScheduled = false
        guard let incomingPayload = pendingPayload else {
            return
        }
        pendingPayload = nil

        let decodedPayload = await RendererRuntime.decodeIncomingPayload(incomingPayload)
        recordIncomingPayload(payload: incomingPayload, decodedPayload: decodedPayload)
        applyDecodedPayload(decodedPayload)

        if case .render = decodedPayload {
            lastRenderApplyUptimeNanoseconds = DispatchTime.now().uptimeNanoseconds
        } else if case .patch = decodedPayload {
            lastRenderApplyUptimeNanoseconds = DispatchTime.now().uptimeNanoseconds
        }

        if pendingPayload != nil {
            schedulePayloadFlushIfNeeded()
        }
    }

    private func appendInspectorIncoming(_ entry: String) {
        inspectorIncomingHistory.insert(entry, at: 0)
        let maxHistory = 30
        if inspectorIncomingHistory.count > maxHistory {
            inspectorIncomingHistory = Array(inspectorIncomingHistory.prefix(maxHistory))
        }
    }

    private func appendInspectorEvent(_ entry: String) {
        inspectorEventHistory.insert(entry, at: 0)
        let maxHistory = 30
        if inspectorEventHistory.count > maxHistory {
            inspectorEventHistory = Array(inspectorEventHistory.prefix(maxHistory))
        }
    }

    private func recordIncomingPayload(payload: Data, decodedPayload: DecodedPayload) {
        switch decodedPayload {
        case let .render(document):
            let rootKind = document.root?.kind.rawValue ?? "nil"
            appendInspectorIncoming("render root=\(rootKind)")
        case let .patch(document):
            appendInspectorIncoming("patch updates=\(document.updates.count)")
        case let .fallback(text):
            let fallbackLength = text?.count ?? 0
            appendInspectorIncoming("fallback length=\(fallbackLength)")
        }

        inspectorLastPayloadDump = RendererRuntime.makePayloadDump(payload)
    }

    private func applyDecodedPayload(_ decodedPayload: DecodedPayload) {
        switch decodedPayload {
        case let .render(decodedDocument):
            document = decodedDocument
            fallbackMessage = nil
            if !hasReceivedRenderableDocument {
                statusMessage = "SDUI ドキュメントを受信しました"
                hasReceivedRenderableDocument = true
            }
        case let .patch(patchDocument):
            guard let currentDocument = document,
                  let patchedDocument = RendererRuntime.applyPatch(patchDocument, to: currentDocument) else {
                return
            }

            document = patchedDocument
            fallbackMessage = nil
            if !hasReceivedRenderableDocument {
                statusMessage = "SDUI ドキュメントを受信しました"
                hasReceivedRenderableDocument = true
            }
        case let .fallback(textMessage):
            fallbackMessage = textMessage
            document = nil
            hasReceivedRenderableDocument = false
            if textMessage?.isEmpty == false {
                statusMessage = "プレーンテキストを受信しました"
            } else {
                statusMessage = "未対応フォーマットを受信しました"
            }
        }
    }

    nonisolated private static func decodeIncomingPayload(_ incomingPayload: Data) async -> DecodedPayload {
        await Task.detached(priority: .userInitiated) {
            let decoder = JSONDecoder()
            if let decodedDocument = try? decoder.decode(RenderDocument.self, from: incomingPayload),
               decodedDocument.type == "render",
               decodedDocument.root != nil {
                return DecodedPayload.render(decodedDocument)
            }

            if let decodedPatch = try? decoder.decode(RenderPatchDocument.self, from: incomingPayload),
               decodedPatch.type == "patch",
               !decodedPatch.updates.isEmpty {
                return DecodedPayload.patch(decodedPatch)
            }

            let fallbackMessage = String(data: incomingPayload, encoding: .utf8)?
                .trimmingCharacters(in: .whitespacesAndNewlines)
            return DecodedPayload.fallback(fallbackMessage)
        }.value
    }

    nonisolated private static func makePayloadDump(_ payload: Data) -> String {
        if payload.isEmpty {
            return "(empty)"
        }

        let bytes = payload.prefix(96)
        let hex = bytes.map { String(format: "%02x", $0) }.joined(separator: " ")
        if payload.count > 96 {
            return "\(hex) ..."
        }
        return hex
    }

    nonisolated private static func applyPatch(_ patch: RenderPatchDocument, to document: RenderDocument) -> RenderDocument? {
        guard let root = document.root else {
            return nil
        }

        let updateMap = Dictionary(uniqueKeysWithValues: patch.updates.map { ($0.id, $0) })
        guard let nextRoot = applyNodePatch(root, updates: updateMap) else {
            return nil
        }

        return RenderDocument(type: "render", root: nextRoot)
    }

    nonisolated private static func applyNodePatch(_ node: ComponentNode, updates: [String: NodeUpdate]) -> ComponentNode? {
        if let nodeID = node.id,
           let update = updates[nodeID] {
            guard let replacementNode = update.node else {
                return nil
            }
            return normaliseNodeID(replacementNode, fallbackID: nodeID)
        }

        let nextChildren = node.children?.compactMap { child in
            applyNodePatch(child, updates: updates)
        }

        return cloneNode(node, children: nextChildren)
    }

    nonisolated private static func normaliseNodeID(_ node: ComponentNode, fallbackID: String) -> ComponentNode {
        if let nodeID = node.id, !nodeID.isEmpty {
            return node
        }
        return cloneNode(node, id: fallbackID)
    }

    nonisolated private static func cloneNode(
        _ node: ComponentNode,
        id: String? = nil,
        children: [ComponentNode]? = nil
    ) -> ComponentNode {
        ComponentNode(
            kind: node.kind,
            id: id ?? node.id,
            title: node.title,
            text: node.text,
            placeholder: node.placeholder,
            value: node.value,
            bool: node.bool,
            number: node.number,
            step: node.step,
            dateValue: node.dateValue,
            state: node.state,
            options: node.options,
            values: node.values,
            min: node.min,
            max: node.max,
            unit: node.unit,
            series: node.series,
            thresholds: node.thresholds,
            action: node.action,
            spacing: node.spacing,
            children: children ?? node.children,
            padding: node.padding,
            alignment: node.alignment,
            font: node.font,
            colour: node.colour,
            colourToken: node.colourToken,
            accessibilityLabel: node.accessibilityLabel,
            accessibilityHint: node.accessibilityHint,
            accessibilityValue: node.accessibilityValue,
            size: node.size
        )
    }
}

struct ContentView: View {
    @EnvironmentObject private var runtime: RendererRuntime
#if os(iOS)
    @Environment(\.horizontalSizeClass) private var horizontalSizeClass
#endif
    @State private var isInspectorPresented = false

    var body: some View {
        Group {
#if os(iOS)
            ScrollView {
                mainContent
                    .frame(maxWidth: .infinity, alignment: .topLeading)
            }
            .scrollDismissesKeyboard(.interactively)
#else
            mainContent
                .frame(minWidth: 640, minHeight: 420)
#endif
        }
        .onAppear {
#if os(macOS)
            NSApplication.shared.activate(ignoringOtherApps: true)
#endif
        }
        .sheet(isPresented: $isInspectorPresented) {
            InspectorView()
                .environmentObject(runtime)
        }
    }

    private var mainContent: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Stargrace Renderer")
                .font(.system(size: 24, weight: .bold))
            Text("Transport: \(runtime.transportModeName)")
                .font(.system(size: 12, weight: .regular))
            if !isCompactLayout {
                Text("Render Socket: \(runtime.socketPath)")
                    .font(.system(size: 12, weight: .regular))
                    .lineLimit(1)
                    .truncationMode(.middle)
                Text("Event Socket: \(runtime.eventSocketPath)")
                    .font(.system(size: 12, weight: .regular))
                    .lineLimit(1)
                    .truncationMode(.middle)
            }
            Text(runtime.statusMessage)
                .font(.system(size: 13, weight: .regular))
                .foregroundStyle(.secondary)
            Button("Inspector") {
                isInspectorPresented = true
            }
            .buttonStyle(.bordered)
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
            .frame(maxWidth: .infinity, alignment: .topLeading)
#if os(macOS)
            .frame(maxHeight: .infinity, alignment: .topLeading)
#endif
        }
        .padding(isCompactLayout ? 16 : 24)
    }

    private var isCompactLayout: Bool {
#if os(iOS)
        horizontalSizeClass == .compact
#else
        false
#endif
    }
}

struct InspectorView: View {
    @EnvironmentObject private var runtime: RendererRuntime

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("Stargrace Inspector")
                .font(.system(size: 20, weight: .bold))

            Text("受信履歴")
                .font(.system(size: 13, weight: .medium))
            ScrollView {
                VStack(alignment: .leading, spacing: 6) {
                    ForEach(Array(runtime.inspectorIncomingHistory.enumerated()), id: \.offset) { _, entry in
                        Text(entry)
                            .font(.system(size: 12))
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                }
            }
            .frame(minHeight: 90, maxHeight: 140)

            Text("送信イベント履歴")
                .font(.system(size: 13, weight: .medium))
            ScrollView {
                VStack(alignment: .leading, spacing: 6) {
                    ForEach(Array(runtime.inspectorEventHistory.enumerated()), id: \.offset) { _, entry in
                        Text(entry)
                            .font(.system(size: 12))
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                }
            }
            .frame(minHeight: 90, maxHeight: 140)

            Text("最終 payload dump")
                .font(.system(size: 13, weight: .medium))
            Text(runtime.inspectorLastPayloadDump)
                .font(.system(size: 11, weight: .regular, design: .monospaced))
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(8)
                .background(Color.secondary.opacity(0.1))
                .clipShape(RoundedRectangle(cornerRadius: 8))

            Spacer()
        }
        .padding(16)
        .frame(minWidth: 420, minHeight: 520)
    }
}

struct NavigationStackNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    @State private var selectedRoute: String

    init(node: ComponentNode, onAction: @escaping (String?, String?, EventPayload?) -> Void) {
        self.node = node
        self.onAction = onAction
        let screenNodes = (node.children ?? []).filter { $0.kind == .screen }
        let initialRoute = node.value ?? screenNodes.first?.id ?? ""
        _selectedRoute = State(initialValue: initialRoute)
    }

    var body: some View {
        let screens = (node.children ?? []).filter { $0.kind == .screen }
        return VStack(alignment: .leading, spacing: 10) {
            if screens.count > 1 {
                Picker("Screen", selection: $selectedRoute) {
                    ForEach(Array(screens.enumerated()), id: \.offset) { index, screen in
                        let route = routeID(for: screen, index: index)
                        Text(screen.title ?? route).tag(route)
                    }
                }
                .pickerStyle(.segmented)
            }

            if let screen = selectedScreen(from: screens) {
                DynamicNodeView(node: screen, onAction: onAction)
            } else {
                Text("表示する画面がありません")
                    .foregroundStyle(.secondary)
            }
        }
        .onAppear {
            if let route = node.value, !route.isEmpty {
                selectedRoute = route
            }
        }
        .onChange(of: selectedRoute) { route in
            onAction(node.action, route, EventPayload(string: route))
        }
    }

    private func selectedScreen(from screens: [ComponentNode]) -> ComponentNode? {
        if let matched = screens.first(where: { $0.id == selectedRoute }) {
            return matched
        }
        return screens.first
    }

    private func routeID(for screen: ComponentNode, index: Int) -> String {
        if let route = screen.id, !route.isEmpty {
            return route
        }
        return "screen_\(index)"
    }
}

struct ToggleNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    @State private var isOn: Bool

    init(node: ComponentNode, onAction: @escaping (String?, String?, EventPayload?) -> Void) {
        self.node = node
        self.onAction = onAction
        _isOn = State(initialValue: node.bool ?? false)
    }

    var body: some View {
        Toggle(node.text ?? "Toggle", isOn: $isOn)
            .onChange(of: isOn) { value in
                onAction(node.action, value ? "true" : "false", EventPayload(bool: value))
            }
    }
}

struct PickerNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    @State private var selection: String

    init(node: ComponentNode, onAction: @escaping (String?, String?, EventPayload?) -> Void) {
        self.node = node
        self.onAction = onAction
        let initial = node.value ?? node.options?.first?.value ?? ""
        _selection = State(initialValue: initial)
    }

    var body: some View {
        let options = node.options ?? []
        return VStack(alignment: .leading, spacing: 6) {
            if let label = node.text, !label.isEmpty {
                Text(label)
                    .font(.system(size: 12))
                    .foregroundStyle(.secondary)
            }
            if options.count <= 3 {
                Picker("", selection: $selection) {
                    ForEach(Array(options.enumerated()), id: \.offset) { _, option in
                        Text(option.label ?? option.value).tag(option.value)
                    }
                }
                .labelsHidden()
                .pickerStyle(.segmented)
            } else {
                Picker("", selection: $selection) {
                    ForEach(Array(options.enumerated()), id: \.offset) { _, option in
                        Text(option.label ?? option.value).tag(option.value)
                    }
                }
                .labelsHidden()
                .pickerStyle(.menu)
            }
        }
        .onChange(of: selection) { value in
            onAction(node.action, value, EventPayload(string: value))
        }
    }
}

struct SliderNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    @State private var currentValue: Double

    init(node: ComponentNode, onAction: @escaping (String?, String?, EventPayload?) -> Void) {
        self.node = node
        self.onAction = onAction
        _currentValue = State(initialValue: node.number ?? node.min ?? 0)
    }

    var body: some View {
        let minValue = node.min ?? 0
        let maxValue = node.max ?? 100
        let step = node.step ?? 1

        return VStack(alignment: .leading, spacing: 6) {
            if let label = node.text, !label.isEmpty {
                Text(label)
                    .font(.system(size: 12))
                    .foregroundStyle(.secondary)
            }
            Slider(value: $currentValue, in: minValue...maxValue, step: step)
            Text(String(format: "%.2f", currentValue))
                .font(.system(size: 12))
                .foregroundStyle(.secondary)
        }
        .onChange(of: currentValue) { value in
            onAction(node.action, String(format: "%.4f", value), EventPayload(number: value))
        }
    }
}

struct DatePickerNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    @State private var selectedDate: Date

    init(node: ComponentNode, onAction: @escaping (String?, String?, EventPayload?) -> Void) {
        self.node = node
        self.onAction = onAction
        _selectedDate = State(initialValue: Self.parseDate(node.dateValue))
    }

    var body: some View {
        DatePicker(node.text ?? "Date", selection: $selectedDate, displayedComponents: [.date])
            .datePickerStyle(.compact)
            .onChange(of: selectedDate) { value in
                let formatted = Self.formatDate(value)
                onAction(node.action, formatted, EventPayload(string: formatted))
            }
    }

    private static func parseDate(_ rawValue: String?) -> Date {
        guard let rawValue, !rawValue.isEmpty else {
            return Date()
        }
        let formatter = DateFormatter()
        formatter.calendar = Calendar(identifier: .gregorian)
        formatter.dateFormat = "yyyy-MM-dd"
        return formatter.date(from: rawValue) ?? Date()
    }

    private static func formatDate(_ value: Date) -> String {
        let formatter = DateFormatter()
        formatter.calendar = Calendar(identifier: .gregorian)
        formatter.dateFormat = "yyyy-MM-dd"
        return formatter.string(from: value)
    }
}

struct AsyncStateNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            switch (node.state ?? "idle").lowercased() {
            case "loading":
                ProgressView(node.text ?? "処理中")
            case "success":
                Label(node.text ?? "完了しました", systemImage: "checkmark.circle.fill")
                    .foregroundStyle(.green)
            case "error":
                Label(node.text ?? "エラーが発生しました", systemImage: "xmark.octagon.fill")
                    .foregroundStyle(.red)
                if let action = node.action, !action.isEmpty {
                    Button("再試行") {
                        onAction(action, nil, nil)
                    }
                    .buttonStyle(.bordered)
                }
            default:
                Label(node.text ?? "待機中", systemImage: "pause.circle")
                    .foregroundStyle(.secondary)
            }
        }
    }
}

struct ValidationNodeView: View {
    let node: ComponentNode

    var body: some View {
        let state = (node.state ?? "idle").trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        return HStack(spacing: 6) {
            switch state {
            case "success":
                Image(systemName: "checkmark.circle.fill")
                    .foregroundStyle(.green)
            case "warning":
                Image(systemName: "exclamationmark.triangle.fill")
                    .foregroundStyle(.orange)
            case "error":
                Image(systemName: "xmark.octagon.fill")
                    .foregroundStyle(.red)
            default:
                Image(systemName: "info.circle")
                    .foregroundStyle(.secondary)
            }
            Text(node.text ?? "")
                .font(.system(size: 12))
                .foregroundStyle(colour(for: state))
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    private func colour(for state: String) -> Color {
        switch state {
        case "success":
            return .green
        case "warning":
            return .orange
        case "error":
            return .red
        default:
            return .secondary
        }
    }
}

struct DynamicNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void
#if os(iOS)
    @Environment(\.horizontalSizeClass) private var horizontalSizeClass
#endif
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        renderNode(node)
    }

    private func renderNode(_ node: ComponentNode) -> AnyView {
        let baseView: AnyView
        switch node.kind {
        case .vstack:
            baseView = AnyView(
                VStack(alignment: .leading, spacing: node.spacing ?? 8) {
                    renderChildren(node.children ?? [])
                }
            )
        case .hstack:
            let children = node.children ?? []
            if shouldUseVerticalFallback(for: children) {
                baseView = AnyView(
                    VStack(alignment: .leading, spacing: node.spacing ?? 8) {
                        renderChildren(children)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                )
                break
            }
            baseView = AnyView(
                HStack(alignment: .center, spacing: node.spacing ?? 8) {
                    renderChildren(children)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            )
        case .list:
            let children = node.children ?? []
            let heights = listHeights
            baseView = AnyView(
                List {
                    renderChildren(children)
                }
                .listStyle(.plain)
                .frame(minHeight: heights.min, maxHeight: heights.max)
            )
        case .scrollview:
            let children = node.children ?? []
            let heights = scrollViewHeights
            baseView = AnyView(
                ScrollView {
                    VStack(alignment: .leading, spacing: node.spacing ?? 8) {
                        renderChildren(children)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                .frame(minHeight: heights.min, maxHeight: heights.max)
            )
        case .linechart:
            baseView = AnyView(
                LineChartNodeView(node: node)
            )
        case .text:
            baseView = AnyView(
                Text(node.text ?? "")
                    .font(.system(size: 16, weight: .regular))
                    .fixedSize(horizontal: false, vertical: true)
            )
        case .textfield:
            baseView = AnyView(
                TextFieldNodeView(node: node, onAction: onAction)
            )
        case .button:
            if isCompactLayout {
                baseView = AnyView(
                    Button(node.text ?? "Button") {
                        onAction(node.action, nil, nil)
                    }
                    .buttonStyle(.bordered)
                )
                break
            }
            baseView = AnyView(
                Button(node.text ?? "Button") {
                    onAction(node.action, nil, nil)
                }
                .buttonStyle(.borderedProminent)
            )
        case .navigationstack:
            baseView = AnyView(
                NavigationStackNodeView(node: node, onAction: onAction)
            )
        case .screen:
            baseView = AnyView(
                VStack(alignment: .leading, spacing: node.spacing ?? 8) {
                    renderChildren(node.children ?? [])
                }
            )
        case .toggle:
            baseView = AnyView(
                ToggleNodeView(node: node, onAction: onAction)
            )
        case .picker:
            baseView = AnyView(
                PickerNodeView(node: node, onAction: onAction)
            )
        case .slider:
            baseView = AnyView(
                SliderNodeView(node: node, onAction: onAction)
            )
        case .datepicker:
            baseView = AnyView(
                DatePickerNodeView(node: node, onAction: onAction)
            )
        case .asyncstate:
            baseView = AnyView(
                AsyncStateNodeView(node: node, onAction: onAction)
            )
        case .validation:
            baseView = AnyView(
                ValidationNodeView(node: node)
            )
        }

        return applyNodeStyle(baseView, node: node)
    }

    private func applyNodeStyle(_ view: AnyView, node: ComponentNode) -> AnyView {
        var styledView = view

        if let size = node.size, size > 0 {
            styledView = AnyView(
                styledView.font(.system(size: size, weight: resolvedFontWeight(node.font)))
            )
        } else if let font = node.font, !font.isEmpty {
            styledView = AnyView(
                styledView.font(.system(size: 16, weight: resolvedFontWeight(font)))
            )
        }

        if let colour = resolveThemeTokenColour(node.colourToken, colourScheme: colorScheme) ?? resolveNamedOrHexColour(node.colour) {
            styledView = AnyView(styledView.foregroundStyle(colour))
        }

        if let padding = node.padding, padding > 0 {
            styledView = AnyView(styledView.padding(padding))
        }

        if let alignment = resolvedAlignment(node.alignment) {
            styledView = AnyView(styledView.frame(maxWidth: .infinity, alignment: alignment))
        }

        if let accessibilityLabel = node.accessibilityLabel, !accessibilityLabel.isEmpty {
            styledView = AnyView(styledView.accessibilityLabel(Text(accessibilityLabel)))
        }
        if let accessibilityHint = node.accessibilityHint, !accessibilityHint.isEmpty {
            styledView = AnyView(styledView.accessibilityHint(Text(accessibilityHint)))
        }
        if let accessibilityValue = node.accessibilityValue, !accessibilityValue.isEmpty {
            styledView = AnyView(styledView.accessibilityValue(Text(accessibilityValue)))
        }

        return styledView
    }

    private func resolvedFontWeight(_ rawValue: String?) -> Font.Weight {
        let normalised = rawValue?
            .trimmingCharacters(in: .whitespacesAndNewlines)
            .lowercased() ?? ""

        switch normalised {
        case "ultralight":
            return .ultraLight
        case "thin":
            return .thin
        case "light":
            return .light
        case "medium":
            return .medium
        case "semibold":
            return .semibold
        case "bold":
            return .bold
        case "heavy":
            return .heavy
        case "black":
            return .black
        default:
            return .regular
        }
    }

    private func resolvedAlignment(_ rawValue: String?) -> Alignment? {
        let normalised = rawValue?
            .trimmingCharacters(in: .whitespacesAndNewlines)
            .replacingOccurrences(of: "-", with: "")
            .replacingOccurrences(of: "_", with: "")
            .lowercased() ?? ""

        switch normalised {
        case "":
            return nil
        case "leading", "left", "start":
            return .leading
        case "centre", "center", "middle":
            return .center
        case "trailing", "right", "end":
            return .trailing
        case "topleading":
            return .topLeading
        case "toptrailing":
            return .topTrailing
        case "bottomleading":
            return .bottomLeading
        case "bottomtrailing":
            return .bottomTrailing
        case "top":
            return .top
        case "bottom":
            return .bottom
        default:
            return nil
        }
    }

    @ViewBuilder
    private func renderChildren(_ children: [ComponentNode]) -> some View {
        ForEach(Array(children.enumerated()), id: \.offset) { _, child in
            DynamicNodeView(node: child, onAction: onAction)
        }
    }

    private var isCompactLayout: Bool {
#if os(iOS)
        horizontalSizeClass == .compact
#else
        false
#endif
    }

    private var listHeights: (min: CGFloat, max: CGFloat) {
        if isCompactLayout {
            return (112, 180)
        }
        return (140, 220)
    }

    private var scrollViewHeights: (min: CGFloat, max: CGFloat) {
        if isCompactLayout {
            return (100, 160)
        }
        return (120, 200)
    }

    private func shouldUseVerticalFallback(for children: [ComponentNode]) -> Bool {
        guard isCompactLayout else {
            return false
        }

        let buttonCount = children.filter { $0.kind == .button }.count
        return children.count >= 3 || buttonCount >= 2
    }
}

private func resolveNamedOrHexColour(_ rawValue: String?) -> Color? {
    let normalised = rawValue?
        .trimmingCharacters(in: .whitespacesAndNewlines)
        .lowercased() ?? ""

    switch normalised {
    case "":
        return nil
    case "red":
        return .red
    case "orange":
        return .orange
    case "yellow":
        return .yellow
    case "green":
        return .green
    case "mint":
        return .mint
    case "teal":
        return .teal
    case "cyan":
        return .cyan
    case "blue":
        return .blue
    case "indigo":
        return .indigo
    case "pink":
        return .pink
    case "brown":
        return .brown
    case "gray", "grey":
        return .gray
    case "secondary":
        return .secondary
    case "primary":
        return .primary
    default:
        return parseHexColourValue(normalised)
    }
}

private func resolveThemeTokenColour(_ rawValue: String?, colourScheme: ColorScheme) -> Color? {
    let normalised = rawValue?
        .trimmingCharacters(in: .whitespacesAndNewlines)
        .lowercased() ?? ""
    if normalised.isEmpty {
        return nil
    }

    switch normalised {
    case "text.primary":
        return colourScheme == .dark ? Color(white: 0.95) : Color(white: 0.12)
    case "text.secondary":
        return colourScheme == .dark ? Color(white: 0.74) : Color(white: 0.38)
    case "status.success":
        return Color(red: 0.11, green: 0.62, blue: 0.31)
    case "status.warning":
        return Color(red: 0.82, green: 0.52, blue: 0.12)
    case "status.error":
        return Color(red: 0.78, green: 0.23, blue: 0.20)
    case "accent":
        return Color(red: 0.09, green: 0.40, blue: 0.80)
    default:
        return nil
    }
}

private func parseHexColourValue(_ rawValue: String) -> Color? {
    guard !rawValue.isEmpty else {
        return nil
    }

    var hex = rawValue
    if hex.hasPrefix("#") {
        hex.removeFirst()
    }

    guard hex.count == 6 || hex.count == 8,
          let packed = UInt64(hex, radix: 16) else {
        return nil
    }

    let red: UInt64
    let green: UInt64
    let blue: UInt64
    let alpha: UInt64

    if hex.count == 8 {
        alpha = (packed >> 24) & 0xFF
        red = (packed >> 16) & 0xFF
        green = (packed >> 8) & 0xFF
        blue = packed & 0xFF
    } else {
        alpha = 0xFF
        red = (packed >> 16) & 0xFF
        green = (packed >> 8) & 0xFF
        blue = packed & 0xFF
    }

    return Color(
        .sRGB,
        red: Double(red) / 255,
        green: Double(green) / 255,
        blue: Double(blue) / 255,
        opacity: Double(alpha) / 255
    )
}

struct LineChartNodeView: View {
    private struct ResolvedSeries: Identifiable {
        let id: Int
        let name: String
        let values: [Double]
        let colour: Color
    }

    private struct ResolvedThreshold: Identifiable {
        let id: Int
        let value: Double
        let label: String
        let colour: Color
    }

    private enum ChartXAxisMode: String {
        case stretch
        case fixed
    }

    let node: ComponentNode
#if os(iOS)
    @Environment(\.horizontalSizeClass) private var horizontalSizeClass
#endif

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            GeometryReader { proxy in
                ZStack {
                    RoundedRectangle(cornerRadius: 10)
                        .fill(Color.secondary.opacity(0.08))

                    gridPath(in: proxy.size)
                        .stroke(Color.secondary.opacity(0.2), lineWidth: 1)

                    ForEach(thresholds) { threshold in
                        thresholdPath(for: threshold.value, in: proxy.size)
                            .stroke(
                                threshold.colour.opacity(0.55),
                                style: StrokeStyle(lineWidth: 1, dash: [4, 4])
                            )
                    }

                    if series.isEmpty {
                        Text("データ待機中")
                            .font(.system(size: 12, weight: .regular))
                            .foregroundStyle(.secondary)
                    } else {
                        ForEach(series) { item in
                            if item.values.count > 1 {
                                linePath(values: item.values, in: proxy.size)
                                    .stroke(
                                        item.colour,
                                        style: StrokeStyle(
                                            lineWidth: 2.0,
                                            lineCap: .round,
                                            lineJoin: .round
                                        )
                                    )
                            } else if let onlyValue = item.values.first {
                                Circle()
                                    .fill(item.colour)
                                    .frame(width: 8, height: 8)
                                    .position(point(at: 0, value: onlyValue, count: 1, in: proxy.size))
                            }

                            if let lastValue = item.values.last {
                                Circle()
                                    .fill(item.colour)
                                    .frame(width: 6, height: 6)
                                    .position(
                                        point(
                                            at: max(item.values.count - 1, 0),
                                            value: lastValue,
                                            count: item.values.count,
                                            in: proxy.size
                                        )
                                    )
                            }
                        }
                    }
                }
            }
            .frame(height: chartHeight)

            HStack {
                Text(formattedValue(range.min))
                Spacer()
                Text(latestSummary)
                Spacer()
                Text(formattedValue(range.max))
            }
            .font(.system(size: 11, weight: .regular))
            .foregroundStyle(.secondary)

            if !thresholds.isEmpty {
                HStack(spacing: 8) {
                    ForEach(thresholds) { threshold in
                        Text("▲\(threshold.label): \(formattedValue(threshold.value))")
                            .font(.system(size: 11, weight: .regular))
                            .foregroundStyle(threshold.colour)
                    }
                }
            }
        }
    }

    private var series: [ResolvedSeries] {
        if let configuredSeries = node.series, !configuredSeries.isEmpty {
            return configuredSeries.enumerated().compactMap { index, item in
                guard !item.values.isEmpty else {
                    return nil
                }
                let name = (item.name?.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty == false)
                    ? item.name!
                    : "Series \(index + 1)"
                return ResolvedSeries(
                    id: index,
                    name: name,
                    values: item.values,
                    colour: resolvedColour(item.colour, fallbackIndex: index)
                )
            }
        }

        if let values = node.values, !values.isEmpty {
            return [
                ResolvedSeries(
                    id: 0,
                    name: "Value",
                    values: values,
                    colour: resolvedColour(nil, fallbackIndex: 0)
                ),
            ]
        }
        return []
    }

    private var thresholds: [ResolvedThreshold] {
        guard let configuredThresholds = node.thresholds else {
            return []
        }

        return configuredThresholds.enumerated().map { index, item in
            let label = item.label?.trimmingCharacters(in: .whitespacesAndNewlines)
            return ResolvedThreshold(
                id: index,
                value: item.value,
                label: (label?.isEmpty == false) ? label! : "Threshold \(index + 1)",
                colour: resolvedColour(item.colour, fallbackIndex: index + 4)
            )
        }
    }

    private var range: (min: Double, max: Double) {
        let min = node.min ?? 0
        let max = node.max ?? 100
        if max > min {
            return (min, max)
        }
        return (0, 100)
    }

    private var latestSummary: String {
        let parts = series.compactMap { item -> String? in
            guard let latest = item.values.last else {
                return nil
            }
            return "\(item.name) \(formattedValue(latest))"
        }

        if parts.isEmpty {
            return "--"
        }

        return parts.joined(separator: " / ")
    }

    private var chartHeight: CGFloat {
        isCompactLayout ? 150 : 220
    }

    private var xAxisMode: ChartXAxisMode {
        let rawValue = node.chartXAxisMode?
            .trimmingCharacters(in: .whitespacesAndNewlines)
            .lowercased() ?? ""
        return ChartXAxisMode(rawValue: rawValue) ?? .stretch
    }

    private var xAxisWindow: Int {
        let configured = node.chartXAxisWindow ?? 0
        if configured > 1 {
            return configured
        }
        let fallback = series.map { $0.values.count }.max() ?? 0
        return max(fallback, 2)
    }

    private var isCompactLayout: Bool {
#if os(iOS)
        horizontalSizeClass == .compact
#else
        false
#endif
    }

    private func point(at index: Int, value: Double, count: Int, in size: CGSize) -> CGPoint {
        let safeWidth = max(size.width, 1)
        let safeHeight = max(size.height, 1)
        let clampedValue = min(max(value, range.min), range.max)
        let denominatorValue = max(range.max - range.min, 0.0001)
        let normalisedValue = (clampedValue - range.min) / denominatorValue
        let x = xPosition(for: index, count: count, width: safeWidth)
        let y = (1 - CGFloat(normalisedValue)) * safeHeight
        return CGPoint(x: x, y: y)
    }

    private func xPosition(for index: Int, count: Int, width: CGFloat) -> CGFloat {
        let safeIndex = max(index, 0)
        let denominator: Int
        switch xAxisMode {
        case .stretch:
            denominator = max(count - 1, 1)
        case .fixed:
            denominator = max(xAxisWindow - 1, 1)
        }

        let clampedIndex = min(safeIndex, denominator)
        return CGFloat(clampedIndex) / CGFloat(denominator) * width
    }

    private func linePath(values: [Double], in size: CGSize) -> Path {
        var path = Path()
        guard values.count > 1 else {
            return path
        }

        for (index, value) in values.enumerated() {
            let point = point(at: index, value: value, count: values.count, in: size)
            if index == 0 {
                path.move(to: point)
            } else {
                path.addLine(to: point)
            }
        }
        return path
    }

    private func thresholdPath(for value: Double, in size: CGSize) -> Path {
        var path = Path()
        let y = point(at: 0, value: value, count: 1, in: size).y
        path.move(to: CGPoint(x: 0, y: y))
        path.addLine(to: CGPoint(x: size.width, y: y))
        return path
    }

    private func gridPath(in size: CGSize) -> Path {
        var path = Path()
        let horizontalLines = 4
        let verticalLines = 5

        for step in 0...horizontalLines {
            let y = size.height * CGFloat(step) / CGFloat(horizontalLines)
            path.move(to: CGPoint(x: 0, y: y))
            path.addLine(to: CGPoint(x: size.width, y: y))
        }

        for step in 0...verticalLines {
            let x = size.width * CGFloat(step) / CGFloat(verticalLines)
            path.move(to: CGPoint(x: x, y: 0))
            path.addLine(to: CGPoint(x: x, y: size.height))
        }

        return path
    }

    private func formattedValue(_ value: Double) -> String {
        let suffix = node.unit ?? ""
        let rounded = value.rounded()
        if abs(rounded - value) < 0.05 {
            return "\(Int(rounded))\(suffix)"
        }
        return String(format: "%.1f%@", value, suffix)
    }

    private func resolvedColour(_ rawValue: String?, fallbackIndex: Int) -> Color {
        let palette: [Color] = [.green, .blue, .orange, .pink, .cyan, .teal, .indigo, .red, .mint]
        if let resolved = resolveNamedOrHexColour(rawValue) {
            return resolved
        }
        return palette[fallbackIndex % palette.count]
    }
}

struct TextFieldNodeView: View {
    let node: ComponentNode
    let onAction: (String?, String?, EventPayload?) -> Void

    @State private var text: String

    init(node: ComponentNode, onAction: @escaping (String?, String?, EventPayload?) -> Void) {
        self.node = node
        self.onAction = onAction
        _text = State(initialValue: node.value ?? "")
    }

    var body: some View {
        TextField(node.placeholder ?? "", text: $text)
            .textFieldStyle(.roundedBorder)
#if os(iOS)
            .submitLabel(.done)
#endif
            .onSubmit {
                onAction(node.action, text, EventPayload(string: text))
                text = ""
            }
    }
}

#if os(macOS)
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
#endif

@main
struct StargraceRendererApp: App {
#if os(macOS)
    @NSApplicationDelegateAdaptor(AppLifecycleDelegate.self) private var appDelegate
#endif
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
#if os(macOS)
        _ = NSApplication.shared.setActivationPolicy(.regular)
#endif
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
#if os(macOS)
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
#endif
    }
}

#if os(macOS)
final class ControllerBootstrapper {
    private var process: Process?

    func launchIfConfigured(socketPath: String, eventSocketPath: String, transport: String = "unix", port: Int = 19800) {
        let env = ProcessInfo.processInfo.environment
        guard let executablePath = resolveControllerPath(environment: env) else {
            NSLog("Controller を検出できなかったため起動を省略します")
            return
        }

        let launchMessage = env["STARGRACE_BOOTSTRAP_MESSAGE"] ?? "Stargrace Counter"
        let launchMode = env["STARGRACE_BOOTSTRAP_MODE"] ?? "counter"

        var arguments = [
            "--socket", socketPath,
            "--event-socket", eventSocketPath,
            "--message", launchMessage,
            "--mode", launchMode,
            "--transport", transport,
        ]
        if transport == "tcp" {
            arguments += ["--port", String(port)]
        }

        let process = Process()
        process.executableURL = URL(fileURLWithPath: executablePath)
        process.arguments = arguments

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
#endif

private let socketFrameHeaderSize = 4
private let socketMaxFramePayloadSize = 16 * 1024 * 1024

enum EventForwarderError: LocalizedError {
    case socketCreationFailed(code: Int32)
    case pathTooLong
    case connectFailed(code: Int32)
    case invalidPayloadSize(size: Int)
    case writeFailed(code: Int32)

    var errorDescription: String? {
        switch self {
        case let .socketCreationFailed(code):
            return "event socket 作成に失敗しました (errno=\(code))"
        case .pathTooLong:
            return "event socket パスが長すぎます"
        case let .connectFailed(code):
            return "event socket 接続に失敗しました (errno=\(code))"
        case let .invalidPayloadSize(size):
            return "event payload サイズが不正です (size=\(size))"
        case let .writeFailed(code):
            return "event 送信に失敗しました (errno=\(code))"
        }
    }
}

final class EventForwarder {
    private let socketPath: String
    private let encoder = JSONEncoder()
    private let queue = DispatchQueue(label: "stargrace.renderer.event")
    private var socketFD: Int32 = -1

    init(socketPath: String) {
        self.socketPath = socketPath
    }

    func sendAction(_ action: String, value: String? = nil, payload: EventPayload? = nil) throws {
        let event = EventMessage(action: action, value: value, payload: payload)
        let payload = try encoder.encode(event)
        try queue.sync {
            try sendLocked(payload)
        }
    }

    private func sendLocked(_ payload: Data) throws {
        guard !payload.isEmpty, payload.count <= socketMaxFramePayloadSize else {
            throw EventForwarderError.invalidPayloadSize(size: payload.count)
        }

        try ensureConnectionLocked()
        if try writeFrameLocked(payload) {
            return
        }

        closeConnectionLocked()
        try ensureConnectionLocked()
        _ = try writeFrameLocked(payload)
    }

    private func ensureConnectionLocked() throws {
        guard socketFD < 0 else {
            return
        }

        let fd = socket(AF_UNIX, SOCK_STREAM, 0)
        guard fd >= 0 else {
            throw EventForwarderError.socketCreationFailed(code: errno)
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
            close(fd)
            throw EventForwarderError.connectFailed(code: errno)
        }

        socketFD = fd
    }

    @discardableResult
    private func writeFrameLocked(_ payload: Data) throws -> Bool {
        var frameSize = UInt32(payload.count).bigEndian
        let header = withUnsafeBytes(of: &frameSize) { Data($0) }
        try writeAllLocked(header)
        try writeAllLocked(payload)
        return true
    }

    private func writeAllLocked(_ payload: Data) throws {
        let didWriteAll = payload.withUnsafeBytes { rawBuffer -> Bool in
            guard let baseAddress = rawBuffer.baseAddress else {
                return false
            }

            var offset = 0
            while offset < payload.count {
                let written = write(socketFD, baseAddress.advanced(by: offset), payload.count - offset)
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

    private func closeConnectionLocked() {
        guard socketFD >= 0 else {
            return
        }

        _ = shutdown(socketFD, SHUT_RDWR)
        close(socketFD)
        socketFD = -1
    }

    deinit {
        queue.sync {
            closeConnectionLocked()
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

    private enum ExactReadResult {
        case bytes([UInt8])
        case eof
        case partial([UInt8])
        case failure(code: Int32)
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

            let result = consumeClientMessages(clientFD, onMessage: onMessage)
            if case let .failure(code) = result, isRunning {
                NSLog("client 読み取り失敗: errno=%d", code)
            }
            close(clientFD)
        }
    }

    private func consumeClientMessages(_ clientFD: Int32, onMessage: @escaping @Sendable (Data) -> Void) -> ExactReadResult {
        var hasProcessedFrame = false

        while true {
            switch readExact(from: clientFD, count: socketFrameHeaderSize) {
            case .eof:
                return .eof
            case let .failure(code):
                return .failure(code: code)
            case let .partial(partialHeader):
                if hasProcessedFrame {
                    return .failure(code: EPROTO)
                }

                var legacyPayload = partialHeader
                legacyPayload.append(contentsOf: readRemaining(from: clientFD))
                if !legacyPayload.isEmpty {
                    onMessage(Data(legacyPayload))
                }
                return .eof
            case let .bytes(header):
                let frameLength = decodeFrameLength(header)
                guard frameLength > 0, frameLength <= socketMaxFramePayloadSize else {
                    if hasProcessedFrame {
                        return .failure(code: EPROTO)
                    }

                    var legacyPayload = header
                    legacyPayload.append(contentsOf: readRemaining(from: clientFD))
                    if !legacyPayload.isEmpty {
                        onMessage(Data(legacyPayload))
                    }
                    return .eof
                }

                switch readExact(from: clientFD, count: frameLength) {
                case let .bytes(payload):
                    hasProcessedFrame = true
                    onMessage(Data(payload))
                case .eof, .partial:
                    return .failure(code: EPROTO)
                case let .failure(code):
                    return .failure(code: code)
                }
            }
        }
    }

    private func readExact(from fd: Int32, count: Int) -> ExactReadResult {
        if count <= 0 {
            return .bytes([])
        }

        var buffer = [UInt8](repeating: 0, count: count)
        var offset = 0

        while offset < count {
            let readCount = buffer.withUnsafeMutableBytes { rawBuffer -> Int in
                guard let baseAddress = rawBuffer.baseAddress else {
                    return -1
                }
                return read(fd, baseAddress.advanced(by: offset), count - offset)
            }

            if readCount > 0 {
                offset += readCount
                continue
            }

            if readCount == 0 {
                if offset == 0 {
                    return .eof
                }
                return .partial(Array(buffer[0..<offset]))
            }

            if errno == EINTR {
                continue
            }
            return .failure(code: errno)
        }

        return .bytes(buffer)
    }

    private func readRemaining(from fd: Int32) -> [UInt8] {
        var buffer = [UInt8](repeating: 0, count: 4096)
        var payload: [UInt8] = []

        while true {
            let readCount = read(fd, &buffer, buffer.count)
            if readCount > 0 {
                payload.append(contentsOf: buffer[0..<readCount])
                continue
            }

            if readCount < 0 && errno == EINTR {
                continue
            }
            break
        }

        return payload
    }

    private func decodeFrameLength(_ header: [UInt8]) -> Int {
        guard header.count == socketFrameHeaderSize else {
            return -1
        }

        let length = UInt32(header[0]) << 24 |
            UInt32(header[1]) << 16 |
            UInt32(header[2]) << 8 |
            UInt32(header[3])
        return Int(length)
    }
}

// MARK: - TCP Transport

enum TCPSocketServerError: LocalizedError {
    case socketCreationFailed(code: Int32)
    case bindFailed(code: Int32)
    case listenFailed(code: Int32)

    var errorDescription: String? {
        switch self {
        case let .socketCreationFailed(code):
            return "TCP socket 作成に失敗しました (errno=\(code))"
        case let .bindFailed(code):
            return "TCP bind に失敗しました (errno=\(code))"
        case let .listenFailed(code):
            return "TCP listen に失敗しました (errno=\(code))"
        }
    }
}

final class TCPSocketServer: @unchecked Sendable {
    let port: Int
    private let queue = DispatchQueue(label: "stargrace.renderer.tcp")
    private var serverFD: Int32 = -1
    private var isRunning = false

    init(port: Int) {
        self.port = port
    }

    func start(onMessage: @escaping @Sendable (Data) -> Void) throws {
        guard !isRunning else {
            return
        }
        isRunning = true

        let fd = socket(AF_INET, SOCK_STREAM, 0)
        guard fd >= 0 else {
            throw TCPSocketServerError.socketCreationFailed(code: errno)
        }

        var reuse: Int32 = 1
        setsockopt(fd, SOL_SOCKET, SO_REUSEADDR, &reuse, socklen_t(MemoryLayout<Int32>.size))

        var address = sockaddr_in()
        address.sin_family = sa_family_t(AF_INET)
        address.sin_port = UInt16(port).bigEndian
        address.sin_addr.s_addr = inet_addr("127.0.0.1")

        let bindResult = withUnsafePointer(to: &address) { pointer in
            pointer.withMemoryRebound(to: sockaddr.self, capacity: 1) { sockaddrPointer in
                bind(fd, sockaddrPointer, socklen_t(MemoryLayout<sockaddr_in>.size))
            }
        }

        guard bindResult == 0 else {
            close(fd)
            throw TCPSocketServerError.bindFailed(code: errno)
        }

        guard listen(fd, SOMAXCONN) == 0 else {
            close(fd)
            throw TCPSocketServerError.listenFailed(code: errno)
        }

        serverFD = fd

        queue.async { [weak self] in
            self?.acceptLoop(onMessage: onMessage)
        }
    }

    private func acceptLoop(onMessage: @escaping @Sendable (Data) -> Void) {
        while isRunning {
            let clientFD = accept(serverFD, nil, nil)
            if clientFD < 0 {
                if isRunning && errno != EINTR {
                    NSLog("TCP accept 失敗: errno=%d", errno)
                }
                continue
            }

            consumeTCPClientMessages(clientFD, onMessage: onMessage)
            close(clientFD)
        }
    }

    private func consumeTCPClientMessages(_ clientFD: Int32, onMessage: @escaping @Sendable (Data) -> Void) {
        var hasProcessedFrame = false

        while true {
            let headerResult = readExactTCP(from: clientFD, count: socketFrameHeaderSize)
            switch headerResult {
            case .eof:
                return
            case .failure:
                return
            case let .partial(partialHeader):
                if !hasProcessedFrame {
                    var legacyPayload = partialHeader
                    legacyPayload.append(contentsOf: readRemainingTCP(from: clientFD))
                    if !legacyPayload.isEmpty {
                        onMessage(Data(legacyPayload))
                    }
                }
                return
            case let .bytes(header):
                let frameLength = decodeTCPFrameLength(header)
                guard frameLength > 0, frameLength <= socketMaxFramePayloadSize else {
                    if !hasProcessedFrame {
                        var legacyPayload = header
                        legacyPayload.append(contentsOf: readRemainingTCP(from: clientFD))
                        if !legacyPayload.isEmpty {
                            onMessage(Data(legacyPayload))
                        }
                    }
                    return
                }

                switch readExactTCP(from: clientFD, count: frameLength) {
                case let .bytes(payload):
                    hasProcessedFrame = true
                    onMessage(Data(payload))
                default:
                    return
                }
            }
        }
    }

    func stop() {
        isRunning = false
        if serverFD >= 0 {
            close(serverFD)
            serverFD = -1
        }
    }

    private enum TCPReadResult {
        case bytes([UInt8])
        case partial([UInt8])
        case eof
        case failure(Int32)
    }

    private func readExactTCP(from fd: Int32, count: Int) -> TCPReadResult {
        if count <= 0 { return .bytes([]) }
        var buffer = [UInt8](repeating: 0, count: count)
        var offset = 0
        while offset < count {
            let readCount = buffer.withUnsafeMutableBytes { rawBuffer -> Int in
                guard let baseAddress = rawBuffer.baseAddress else { return -1 }
                return read(fd, baseAddress.advanced(by: offset), count - offset)
            }
            if readCount > 0 { offset += readCount; continue }
            if readCount == 0 {
                return offset == 0 ? .eof : .partial(Array(buffer[0..<offset]))
            }
            if errno == EINTR { continue }
            return .failure(errno)
        }
        return .bytes(buffer)
    }

    private func readRemainingTCP(from fd: Int32) -> [UInt8] {
        var result: [UInt8] = []
        var chunk = [UInt8](repeating: 0, count: 4096)
        while true {
            let n = chunk.withUnsafeMutableBytes { rawBuffer -> Int in
                guard let base = rawBuffer.baseAddress else { return -1 }
                return read(fd, base, 4096)
            }
            if n <= 0 { break }
            result.append(contentsOf: chunk[0..<n])
        }
        return result
    }

    private func decodeTCPFrameLength(_ header: [UInt8]) -> Int {
        guard header.count == socketFrameHeaderSize else { return -1 }
        let length = UInt32(header[0]) << 24 |
            UInt32(header[1]) << 16 |
            UInt32(header[2]) << 8 |
            UInt32(header[3])
        return Int(length)
    }
}

enum TCPEventForwarderError: LocalizedError {
    case connectionFailed(code: Int32)
    case writeFailed(code: Int32)
    case invalidPayloadSize(size: Int)

    var errorDescription: String? {
        switch self {
        case let .connectionFailed(code):
            return "TCP event 接続に失敗しました (errno=\(code))"
        case let .writeFailed(code):
            return "TCP event 送信に失敗しました (errno=\(code))"
        case let .invalidPayloadSize(size):
            return "不正なペイロードサイズです: \(size)"
        }
    }
}

final class TCPEventForwarder {
    private let host: String
    private let port: Int
    private let encoder = JSONEncoder()
    private let queue = DispatchQueue(label: "stargrace.renderer.tcp.event")
    private var socketFD: Int32 = -1

    init(host: String, port: Int) {
        self.host = host
        self.port = port
    }

    func sendAction(_ action: String, value: String? = nil, payload: EventPayload? = nil) throws {
        let event = EventMessage(action: action, value: value, payload: payload)
        let payload = try encoder.encode(event)
        try queue.sync {
            try sendLocked(payload)
        }
    }

    private func sendLocked(_ payload: Data) throws {
        guard !payload.isEmpty, payload.count <= socketMaxFramePayloadSize else {
            throw TCPEventForwarderError.invalidPayloadSize(size: payload.count)
        }

        try ensureConnectionLocked()
        if (try? writeFrameLocked(payload)) != nil {
            return
        }

        closeConnectionLocked()
        try ensureConnectionLocked()
        _ = try writeFrameLocked(payload)
    }

    private func ensureConnectionLocked() throws {
        guard socketFD < 0 else { return }

        let fd = socket(AF_INET, SOCK_STREAM, 0)
        guard fd >= 0 else {
            throw TCPEventForwarderError.connectionFailed(code: errno)
        }

        var address = sockaddr_in()
        address.sin_family = sa_family_t(AF_INET)
        address.sin_port = UInt16(port).bigEndian
        address.sin_addr.s_addr = inet_addr(host)

        let connectResult = withUnsafePointer(to: &address) { pointer in
            pointer.withMemoryRebound(to: sockaddr.self, capacity: 1) { sockaddrPointer in
                connect(fd, sockaddrPointer, socklen_t(MemoryLayout<sockaddr_in>.size))
            }
        }

        guard connectResult == 0 else {
            close(fd)
            throw TCPEventForwarderError.connectionFailed(code: errno)
        }

        socketFD = fd
    }

    @discardableResult
    private func writeFrameLocked(_ payload: Data) throws -> Bool {
        var frameSize = UInt32(payload.count).bigEndian
        let header = withUnsafeBytes(of: &frameSize) { Data($0) }
        try writeAllLocked(header)
        try writeAllLocked(payload)
        return true
    }

    private func writeAllLocked(_ payload: Data) throws {
        let didWriteAll = payload.withUnsafeBytes { rawBuffer -> Bool in
            guard let baseAddress = rawBuffer.baseAddress else { return false }
            var offset = 0
            while offset < payload.count {
                let written = write(socketFD, baseAddress.advanced(by: offset), payload.count - offset)
                if written <= 0 { return false }
                offset += written
            }
            return true
        }
        guard didWriteAll else {
            throw TCPEventForwarderError.writeFailed(code: errno)
        }
    }

    private func closeConnectionLocked() {
        guard socketFD >= 0 else { return }
        _ = shutdown(socketFD, SHUT_RDWR)
        close(socketFD)
        socketFD = -1
    }

    deinit {
        queue.sync { closeConnectionLocked() }
    }
}
