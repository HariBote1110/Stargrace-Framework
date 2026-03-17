using System.Windows;
using System.Windows.Controls;
using System.Windows.Media;
using StargraceRenderer.Protocol;

namespace StargraceRenderer.Rendering;

/// <summary>
/// ComponentNode ツリーを WPF UIElement ツリーに変換します。
/// Swift 版の DynamicNodeView に相当します。
/// </summary>
public sealed class DynamicNodeRenderer
{
    private readonly Dictionary<string, UIElement> _elementMap = new();
    private Action<string, string?>? _onAction;

    public void SetActionHandler(Action<string, string?> handler)
    {
        _onAction = handler;
    }

    public UIElement Render(ComponentNode node)
    {
        var element = RenderNode(node);
        if (node.Id is not null)
            _elementMap[node.Id] = element;
        return element;
    }

    public void ApplyPatch(PatchDocument patch, Panel container)
    {
        foreach (var update in patch.Updates)
        {
            if (update.Node is null || !_elementMap.ContainsKey(update.Id))
                continue;

            var newElement = RenderNode(update.Node);
            _elementMap[update.Id] = newElement;

            ReplaceInParent(container, update.Id, newElement);
        }
    }

    private static void ReplaceInParent(Panel parent, string id, UIElement newElement)
    {
        for (var i = 0; i < parent.Children.Count; i++)
        {
            if (parent.Children[i] is FrameworkElement fe && fe.Tag is string tag && tag == id)
            {
                parent.Children[i] = newElement;
                return;
            }

            if (parent.Children[i] is Panel childPanel)
                ReplaceInParent(childPanel, id, newElement);
        }
    }

    private UIElement RenderNode(ComponentNode node)
    {
        var element = node.Kind switch
        {
            "vstack" => RenderVStack(node),
            "hstack" => RenderHStack(node),
            "text" => RenderText(node),
            "button" => RenderButton(node),
            "textfield" => RenderTextField(node),
            "toggle" => RenderToggle(node),
            "picker" => RenderPicker(node),
            "slider" => RenderSlider(node),
            "datepicker" => RenderDatePicker(node),
            "list" => RenderList(node),
            "scrollview" => RenderScrollView(node),
            "navigationstack" => RenderNavigationStack(node),
            "screen" => RenderScreen(node),
            "linechart" => RenderLineChart(node),
            "asyncstate" => RenderAsyncState(node),
            "validation" => RenderValidation(node),
            _ => RenderFallback(node),
        };

        if (element is FrameworkElement fe)
        {
            if (node.Id is not null)
            {
                fe.Tag = node.Id;
                _elementMap[node.Id] = fe;
            }

            if (node.Padding is double padding)
                fe.Margin = new Thickness(padding);

            if (node.AccessibilityLabel is not null)
                AutomationProperties.SetName(fe, node.AccessibilityLabel);
            if (node.AccessibilityHint is not null)
                AutomationProperties.SetHelpText(fe, node.AccessibilityHint);
        }

        return element;
    }

    private UIElement RenderVStack(ComponentNode node)
    {
        var panel = new StackPanel { Orientation = Orientation.Vertical };
        ApplyAlignment(panel, node);

        if (node.Children is not null)
        {
            foreach (var child in node.Children)
            {
                var childElement = RenderNode(child);
                if (node.Spacing is double spacing && childElement is FrameworkElement fe)
                    fe.Margin = new Thickness(0, 0, 0, spacing);
                panel.Children.Add(childElement);
            }
        }

        return panel;
    }

    private UIElement RenderHStack(ComponentNode node)
    {
        var panel = new StackPanel { Orientation = Orientation.Horizontal };
        ApplyAlignment(panel, node);

        if (node.Children is not null)
        {
            foreach (var child in node.Children)
            {
                var childElement = RenderNode(child);
                if (node.Spacing is double spacing && childElement is FrameworkElement fe)
                    fe.Margin = new Thickness(0, 0, spacing, 0);
                panel.Children.Add(childElement);
            }
        }

        return panel;
    }

    private UIElement RenderText(ComponentNode node)
    {
        var textBlock = new TextBlock
        {
            Text = node.Text ?? node.Title ?? "",
            TextWrapping = TextWrapping.Wrap,
        };

        ApplyFont(textBlock, node);
        ApplyColour(textBlock, node);

        return textBlock;
    }

    private UIElement RenderButton(ComponentNode node)
    {
        var button = new Button
        {
            Content = node.Title ?? node.Text ?? "Button",
            Padding = new Thickness(12, 6, 12, 6),
            MinWidth = 60,
        };

        var action = node.Action;
        if (action is not null)
        {
            button.Click += (_, _) => _onAction?.Invoke(action, null);
        }

        return button;
    }

    private UIElement RenderTextField(ComponentNode node)
    {
        var textBox = new TextBox
        {
            Text = node.Value ?? "",
            MinWidth = 120,
            Padding = new Thickness(4),
        };

        if (node.Placeholder is not null)
        {
            textBox.Tag = node.Placeholder;
            if (string.IsNullOrEmpty(textBox.Text))
            {
                textBox.Text = node.Placeholder;
                textBox.Foreground = Brushes.Gray;
            }

            textBox.GotFocus += (_, _) =>
            {
                if (textBox.Text == node.Placeholder)
                {
                    textBox.Text = "";
                    textBox.Foreground = Brushes.Black;
                }
            };
            textBox.LostFocus += (_, _) =>
            {
                if (string.IsNullOrEmpty(textBox.Text))
                {
                    textBox.Text = node.Placeholder;
                    textBox.Foreground = Brushes.Gray;
                }
            };
        }

        var action = node.Action;
        if (action is not null)
        {
            textBox.KeyDown += (_, e) =>
            {
                if (e.Key == System.Windows.Input.Key.Enter)
                {
                    var text = textBox.Text;
                    if (text != node.Placeholder)
                        _onAction?.Invoke(action, text);
                    textBox.Text = "";
                }
            };
        }

        return textBox;
    }

    private UIElement RenderToggle(ComponentNode node)
    {
        var toggle = new CheckBox
        {
            Content = node.Title ?? node.Text ?? "",
            IsChecked = node.Bool ?? false,
        };

        var action = node.Action;
        if (action is not null)
        {
            toggle.Checked += (_, _) => _onAction?.Invoke(action, "true");
            toggle.Unchecked += (_, _) => _onAction?.Invoke(action, "false");
        }

        return toggle;
    }

    private UIElement RenderPicker(ComponentNode node)
    {
        var comboBox = new ComboBox { MinWidth = 100 };

        if (node.Options is not null)
        {
            foreach (var option in node.Options)
                comboBox.Items.Add(new ComboBoxItem { Content = option.Label ?? option.Value, Tag = option.Value });

            if (node.Value is not null)
            {
                for (var i = 0; i < node.Options.Count; i++)
                {
                    if (node.Options[i].Value == node.Value)
                    {
                        comboBox.SelectedIndex = i;
                        break;
                    }
                }
            }
        }

        var action = node.Action;
        if (action is not null)
        {
            comboBox.SelectionChanged += (_, _) =>
            {
                if (comboBox.SelectedItem is ComboBoxItem item && item.Tag is string value)
                    _onAction?.Invoke(action, value);
            };
        }

        return comboBox;
    }

    private UIElement RenderSlider(ComponentNode node)
    {
        var panel = new StackPanel { Orientation = Orientation.Vertical };

        if (node.Title is not null)
            panel.Children.Add(new TextBlock { Text = node.Title });

        var slider = new Slider
        {
            Minimum = node.Min ?? 0,
            Maximum = node.Max ?? 100,
            Value = node.Number ?? 50,
            Width = 200,
            TickFrequency = node.Step ?? 1,
            IsSnapToTickEnabled = node.Step is not null,
        };

        var action = node.Action;
        if (action is not null)
        {
            slider.ValueChanged += (_, e) =>
                _onAction?.Invoke(action, e.NewValue.ToString("F2"));
        }

        panel.Children.Add(slider);
        return panel;
    }

    private UIElement RenderDatePicker(ComponentNode node)
    {
        var datePicker = new DatePicker();
        if (node.DateValue is not null && DateTime.TryParse(node.DateValue, out var date))
            datePicker.SelectedDate = date;

        return datePicker;
    }

    private UIElement RenderList(ComponentNode node)
    {
        var scrollViewer = new ScrollViewer
        {
            VerticalScrollBarVisibility = ScrollBarVisibility.Auto,
            MaxHeight = 300,
        };

        var panel = new StackPanel { Orientation = Orientation.Vertical };

        if (node.Children is not null)
        {
            foreach (var child in node.Children)
            {
                var childElement = RenderNode(child);
                if (childElement is FrameworkElement fe)
                    fe.Margin = new Thickness(0, 0, 0, 2);
                panel.Children.Add(childElement);
            }
        }

        scrollViewer.Content = panel;
        return scrollViewer;
    }

    private UIElement RenderScrollView(ComponentNode node)
    {
        var scrollViewer = new ScrollViewer
        {
            VerticalScrollBarVisibility = ScrollBarVisibility.Auto,
            HorizontalScrollBarVisibility = ScrollBarVisibility.Auto,
        };

        if (node.Children is { Count: > 0 })
        {
            var panel = new StackPanel { Orientation = Orientation.Vertical };
            foreach (var child in node.Children)
                panel.Children.Add(RenderNode(child));
            scrollViewer.Content = panel;
        }

        return scrollViewer;
    }

    private UIElement RenderNavigationStack(ComponentNode node)
    {
        var tabControl = new TabControl();

        if (node.Children is not null)
        {
            foreach (var child in node.Children)
            {
                if (child.Kind == "screen")
                {
                    var tabItem = new TabItem
                    {
                        Header = child.Title ?? child.Id ?? "Tab",
                        Content = RenderNode(child),
                    };
                    tabControl.Items.Add(tabItem);
                }
                else
                {
                    tabControl.Items.Add(new TabItem
                    {
                        Header = child.Id ?? "Tab",
                        Content = RenderNode(child),
                    });
                }
            }
        }

        return tabControl;
    }

    private UIElement RenderScreen(ComponentNode node)
    {
        var panel = new StackPanel { Orientation = Orientation.Vertical };

        if (node.Children is not null)
        {
            foreach (var child in node.Children)
            {
                var childElement = RenderNode(child);
                if (node.Spacing is double spacing && childElement is FrameworkElement fe)
                    fe.Margin = new Thickness(0, 0, 0, spacing);
                panel.Children.Add(childElement);
            }
        }

        return panel;
    }

    private UIElement RenderLineChart(ComponentNode node)
    {
        return new LineChartControl(node);
    }

    private UIElement RenderAsyncState(ComponentNode node)
    {
        return node.State switch
        {
            "loading" => new TextBlock { Text = "読み込み中...", Foreground = Brushes.Gray },
            "error" => new TextBlock { Text = node.Text ?? "エラーが発生しました", Foreground = Brushes.Red },
            _ => node.Children is { Count: > 0 }
                ? RenderNode(node.Children[0])
                : new TextBlock { Text = "" },
        };
    }

    private UIElement RenderValidation(ComponentNode node)
    {
        return new TextBlock
        {
            Text = node.Text ?? "",
            Foreground = Brushes.Red,
            FontSize = 12,
        };
    }

    private static UIElement RenderFallback(ComponentNode node)
    {
        return new TextBlock
        {
            Text = $"[未対応: {node.Kind}]",
            Foreground = Brushes.Orange,
        };
    }

    private static void ApplyFont(TextBlock textBlock, ComponentNode node)
    {
        if (node.Font is not null)
        {
            switch (node.Font.ToLowerInvariant())
            {
                case "largetitle":
                    textBlock.FontSize = 28;
                    textBlock.FontWeight = FontWeights.Bold;
                    break;
                case "title":
                    textBlock.FontSize = 22;
                    textBlock.FontWeight = FontWeights.SemiBold;
                    break;
                case "title2":
                    textBlock.FontSize = 18;
                    textBlock.FontWeight = FontWeights.SemiBold;
                    break;
                case "title3":
                    textBlock.FontSize = 16;
                    textBlock.FontWeight = FontWeights.SemiBold;
                    break;
                case "headline":
                    textBlock.FontSize = 14;
                    textBlock.FontWeight = FontWeights.Bold;
                    break;
                case "subheadline":
                    textBlock.FontSize = 12;
                    break;
                case "body":
                    textBlock.FontSize = 14;
                    break;
                case "caption":
                case "caption2":
                    textBlock.FontSize = 11;
                    textBlock.Foreground = Brushes.Gray;
                    break;
                case "footnote":
                    textBlock.FontSize = 11;
                    break;
                case "monospaced":
                    textBlock.FontFamily = new FontFamily("Consolas");
                    break;
            }
        }

        if (node.Size is double size)
            textBlock.FontSize = size;
    }

    private static void ApplyColour(TextBlock textBlock, ComponentNode node)
    {
        var colourName = node.Colour ?? node.ColourToken;
        if (colourName is null)
            return;

        var brush = ColourToBrush(colourName);
        if (brush is not null)
            textBlock.Foreground = brush;
    }

    private static void ApplyAlignment(StackPanel panel, ComponentNode node)
    {
        if (node.Alignment is not null)
        {
            panel.HorizontalAlignment = node.Alignment.ToLowerInvariant() switch
            {
                "leading" => HorizontalAlignment.Left,
                "trailing" => HorizontalAlignment.Right,
                "center" => HorizontalAlignment.Center,
                _ => HorizontalAlignment.Stretch,
            };
        }
    }

    internal static Brush? ColourToBrush(string colour)
    {
        if (colour.StartsWith('#') && colour.Length == 7)
        {
            try
            {
                var r = Convert.ToByte(colour[1..3], 16);
                var g = Convert.ToByte(colour[3..5], 16);
                var b = Convert.ToByte(colour[5..7], 16);
                return new SolidColorBrush(Color.FromRgb(r, g, b));
            }
            catch
            {
                return null;
            }
        }

        return colour.ToLowerInvariant() switch
        {
            "red" => Brushes.Red,
            "orange" => Brushes.Orange,
            "yellow" => Brushes.Gold,
            "green" => Brushes.Green,
            "blue" => Brushes.DodgerBlue,
            "indigo" => Brushes.Indigo,
            "purple" => Brushes.Purple,
            "pink" => Brushes.HotPink,
            "gray" or "grey" => Brushes.Gray,
            "black" => Brushes.Black,
            "white" => Brushes.White,
            "primary" => Brushes.DodgerBlue,
            "secondary" => Brushes.Gray,
            "destructive" => Brushes.Red,
            _ => null,
        };
    }
}
