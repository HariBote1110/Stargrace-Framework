using System.Windows;
using StargraceRenderer.Runtime;

namespace StargraceRenderer;

public partial class MainWindow : Window
{
    private readonly RendererRuntime _runtime;

    public MainWindow()
    {
        InitializeComponent();
        _runtime = new RendererRuntime(this);
        Loaded += OnLoaded;
    }

    private async void OnLoaded(object sender, RoutedEventArgs e)
    {
        await _runtime.StartAsync();
    }

    public void SetContent(UIElement element)
    {
        RootContainer.Children.Clear();
        RootContainer.Children.Add(element);
    }

    public void SetStatus(string message)
    {
        StatusText.Text = message;
    }
}
