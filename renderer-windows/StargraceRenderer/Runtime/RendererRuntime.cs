using System.Text.Json;
using System.Windows;
using System.Windows.Controls;
using StargraceRenderer.Protocol;
using StargraceRenderer.Rendering;

namespace StargraceRenderer.Runtime;

/// <summary>
/// WPF レンダラーのメインランタイム。
/// Go Controller との TCP 通信を管理し、受信した ComponentNode を WPF UI に変換します。
/// Swift 版の RendererRuntime に相当します。
/// </summary>
public sealed class RendererRuntime : IDisposable
{
    public static RendererRuntime? Instance { get; private set; }

    private const int DefaultRenderPort = 19800;
    private const int DefaultEventPort = 19801;

    private readonly MainWindow _window;
    private readonly DynamicNodeRenderer _renderer = new();
    private readonly ControllerBootstrapper _bootstrapper = new();
    private FramedTcpClient? _renderClient;
    private EventSender? _eventSender;
    private int _renderPort;
    private int _eventPort;

    public RendererRuntime(MainWindow window)
    {
        _window = window;
        Instance = this;

        _renderer.SetActionHandler((action, value) =>
        {
            try
            {
                _eventSender?.SendAction(action, value);
            }
            catch (Exception ex)
            {
                _window.Dispatcher.Invoke(() => _window.SetStatus($"イベント送信失敗: {ex.Message}"));
            }
        });
    }

    public async Task StartAsync()
    {
        var portStr = Environment.GetEnvironmentVariable("STARGRACE_TCP_PORT");
        _renderPort = int.TryParse(portStr, out var p) ? p : DefaultRenderPort;
        _eventPort = _renderPort + 1;

        _window.SetStatus($"Controller を起動中 (port {_renderPort})...");

        var mode = Environment.GetEnvironmentVariable("STARGRACE_BOOTSTRAP_MODE") ?? "counter";
        var message = Environment.GetEnvironmentVariable("STARGRACE_BOOTSTRAP_MESSAGE") ?? "Stargrace Counter";
        _bootstrapper.Launch(_renderPort, _eventPort, mode, message);

        _eventSender = new EventSender("127.0.0.1", _eventPort);

        // Controller の起動を待機
        await Task.Delay(500);

        _renderClient = new FramedTcpClient("127.0.0.1", _renderPort);

        var retries = 40;
        for (var i = 0; i < retries; i++)
        {
            try
            {
                await _renderClient.ConnectAsync();
                break;
            }
            catch
            {
                if (i == retries - 1)
                {
                    _window.SetStatus("Controller への接続に失敗しました");
                    return;
                }
                await Task.Delay(250);
            }
        }

        _window.SetStatus($"接続完了 (TCP port {_renderPort})");

        _ = _renderClient.ListenAsync(OnPayloadReceived);
    }

    private void OnPayloadReceived(byte[] payload)
    {
        try
        {
            // RenderDocument を試行
            var doc = JsonSerializer.Deserialize<RenderDocument>(payload);
            if (doc?.Type == "render" && doc.Root is not null)
            {
                _window.Dispatcher.Invoke(() => ApplyRenderDocument(doc));
                return;
            }

            // PatchDocument を試行
            var patch = JsonSerializer.Deserialize<PatchDocument>(payload);
            if (patch?.Type == "patch" && patch.Updates.Count > 0)
            {
                _window.Dispatcher.Invoke(() => ApplyPatch(patch));
                return;
            }
        }
        catch (Exception ex)
        {
            _window.Dispatcher.Invoke(() => _window.SetStatus($"デコード失敗: {ex.Message}"));
        }
    }

    private void ApplyRenderDocument(RenderDocument doc)
    {
        if (doc.Root is null)
            return;

        var element = _renderer.Render(doc.Root);
        var scrollViewer = new ScrollViewer
        {
            Content = element,
            VerticalScrollBarVisibility = ScrollBarVisibility.Auto,
            Padding = new Thickness(16),
        };
        _window.SetContent(scrollViewer);
        _window.SetStatus("レンダリング完了");
    }

    private void ApplyPatch(PatchDocument patch)
    {
        if (_window.FindName("RootContainer") is Panel panel)
            _renderer.ApplyPatch(patch, panel);
    }

    public void Shutdown()
    {
        _renderClient?.Dispose();
        _eventSender?.Dispose();
        _bootstrapper.Dispose();
    }

    public void Dispose()
    {
        Shutdown();
    }
}
