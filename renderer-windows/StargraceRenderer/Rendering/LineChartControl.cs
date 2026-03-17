using System.Globalization;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Media;
using StargraceRenderer.Protocol;

namespace StargraceRenderer.Rendering;

/// <summary>
/// ComponentNode (linechart) を DrawingVisual ベースで描画する WPF コントロール。
/// Swift 版の LineChartNodeView に相当します。
/// </summary>
public sealed class LineChartControl : FrameworkElement
{
    private static readonly Brush[] SeriesColours =
    [
        Brushes.DodgerBlue,
        Brushes.OrangeRed,
        Brushes.MediumSeaGreen,
        Brushes.MediumPurple,
        Brushes.Goldenrod,
    ];

    private readonly ComponentNode _node;
    private readonly List<Visual> _visuals = [];

    public LineChartControl(ComponentNode node)
    {
        _node = node;
        Height = 220;
        MinWidth = 200;
        Loaded += (_, _) => Redraw();
        SizeChanged += (_, _) => Redraw();
    }

    public void Update(ComponentNode node)
    {
        Redraw();
    }

    private void Redraw()
    {
        foreach (var v in _visuals)
            RemoveVisualChild(v);
        _visuals.Clear();

        var visual = new DrawingVisual();
        using (var dc = visual.RenderOpen())
        {
            Draw(dc);
        }
        _visuals.Add(visual);
        AddVisualChild(visual);
    }

    private void Draw(DrawingContext dc)
    {
        var width = ActualWidth;
        var height = ActualHeight;
        if (width <= 0 || height <= 0)
            return;

        // 背景
        dc.DrawRectangle(new SolidColorBrush(Color.FromRgb(245, 245, 245)), null, new Rect(0, 0, width, height));

        var chartMargin = new Thickness(40, 10, 10, 25);
        var chartWidth = width - chartMargin.Left - chartMargin.Right;
        var chartHeight = height - chartMargin.Top - chartMargin.Bottom;
        if (chartWidth <= 0 || chartHeight <= 0)
            return;

        var minValue = _node.Min ?? 0;
        var maxValue = _node.Max ?? 100;
        var range = maxValue - minValue;
        if (range <= 0)
            range = 1;

        // グリッド線
        var gridPen = new Pen(Brushes.LightGray, 0.5);
        for (var i = 0; i <= 4; i++)
        {
            var y = chartMargin.Top + chartHeight * i / 4.0;
            dc.DrawLine(gridPen, new Point(chartMargin.Left, y), new Point(chartMargin.Left + chartWidth, y));

            var labelValue = maxValue - range * i / 4.0;
            var label = new FormattedText(
                labelValue.ToString("F0"),
                CultureInfo.InvariantCulture,
                FlowDirection.LeftToRight,
                new Typeface("Segoe UI"),
                10,
                Brushes.Gray,
                VisualTreeHelper.GetDpi(this).PixelsPerDip);
            dc.DrawText(label, new Point(chartMargin.Left - label.Width - 4, y - label.Height / 2));
        }

        // 閾値線
        if (_node.Thresholds is not null)
        {
            foreach (var threshold in _node.Thresholds)
            {
                var y = chartMargin.Top + chartHeight * (1 - (threshold.Value - minValue) / range);
                var brush = threshold.Colour is not null
                    ? DynamicNodeRenderer.ColourToBrush(threshold.Colour) ?? Brushes.Red
                    : Brushes.Red;
                var dashPen = new Pen(brush, 1) { DashStyle = DashStyles.Dash };
                dc.DrawLine(dashPen, new Point(chartMargin.Left, y), new Point(chartMargin.Left + chartWidth, y));

                if (threshold.Label is not null)
                {
                    var thresholdLabel = new FormattedText(
                        threshold.Label,
                        CultureInfo.InvariantCulture,
                        FlowDirection.LeftToRight,
                        new Typeface("Segoe UI"),
                        9,
                        brush,
                        VisualTreeHelper.GetDpi(this).PixelsPerDip);
                    dc.DrawText(thresholdLabel, new Point(chartMargin.Left + 4, y - thresholdLabel.Height - 2));
                }
            }
        }

        // シリーズ描画
        if (_node.Series is not null)
        {
            for (var si = 0; si < _node.Series.Count; si++)
            {
                var series = _node.Series[si];
                if (series.Values is null || series.Values.Count < 2)
                    continue;

                var brush = series.Colour is not null
                    ? DynamicNodeRenderer.ColourToBrush(series.Colour) ?? SeriesColours[si % SeriesColours.Length]
                    : SeriesColours[si % SeriesColours.Length];

                var pen = new Pen(brush, 2);
                var geometry = new StreamGeometry();

                using (var ctx = geometry.Open())
                {
                    var pointCount = series.Values.Count;
                    for (var i = 0; i < pointCount; i++)
                    {
                        var x = chartMargin.Left + chartWidth * i / (pointCount - 1.0);
                        var normalized = (series.Values[i] - minValue) / range;
                        var y = chartMargin.Top + chartHeight * (1 - normalized);

                        if (i == 0)
                            ctx.BeginFigure(new Point(x, y), false, false);
                        else
                            ctx.LineTo(new Point(x, y), true, true);
                    }
                }

                geometry.Freeze();
                dc.DrawGeometry(null, pen, geometry);
            }
        }

        // 軸枠
        var axisPen = new Pen(Brushes.DarkGray, 1);
        dc.DrawLine(axisPen, new Point(chartMargin.Left, chartMargin.Top),
            new Point(chartMargin.Left, chartMargin.Top + chartHeight));
        dc.DrawLine(axisPen, new Point(chartMargin.Left, chartMargin.Top + chartHeight),
            new Point(chartMargin.Left + chartWidth, chartMargin.Top + chartHeight));

        // 単位ラベル
        if (_node.Unit is not null)
        {
            var unitLabel = new FormattedText(
                _node.Unit,
                CultureInfo.InvariantCulture,
                FlowDirection.LeftToRight,
                new Typeface("Segoe UI"),
                10,
                Brushes.Gray,
                VisualTreeHelper.GetDpi(this).PixelsPerDip);
            dc.DrawText(unitLabel, new Point(chartMargin.Left, chartMargin.Top - unitLabel.Height - 2));
        }
    }

    protected override int VisualChildrenCount => _visuals.Count;
    protected override Visual GetVisualChild(int index) => _visuals[index];
}
