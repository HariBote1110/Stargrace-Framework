using System.Windows;

namespace StargraceRenderer;

public partial class App : Application
{
    protected override void OnExit(ExitEventArgs e)
    {
        Runtime.RendererRuntime.Instance?.Shutdown();
        base.OnExit(e);
    }
}
