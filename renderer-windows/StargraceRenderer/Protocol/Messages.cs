using System.Text.Json.Serialization;

namespace StargraceRenderer.Protocol;

public class RenderDocument
{
    [JsonPropertyName("type")]
    public string Type { get; set; } = "";

    [JsonPropertyName("root")]
    public ComponentNode? Root { get; set; }
}

public class PatchDocument
{
    [JsonPropertyName("type")]
    public string Type { get; set; } = "";

    [JsonPropertyName("updates")]
    public List<NodePatch> Updates { get; set; } = [];
}

public class NodePatch
{
    [JsonPropertyName("id")]
    public string Id { get; set; } = "";

    [JsonPropertyName("node")]
    public ComponentNode? Node { get; set; }
}

public class ComponentNode
{
    [JsonPropertyName("kind")]
    public string Kind { get; set; } = "";

    [JsonPropertyName("id")]
    public string? Id { get; set; }

    [JsonPropertyName("title")]
    public string? Title { get; set; }

    [JsonPropertyName("text")]
    public string? Text { get; set; }

    [JsonPropertyName("placeholder")]
    public string? Placeholder { get; set; }

    [JsonPropertyName("value")]
    public string? Value { get; set; }

    [JsonPropertyName("bool")]
    public bool? Bool { get; set; }

    [JsonPropertyName("number")]
    public double? Number { get; set; }

    [JsonPropertyName("step")]
    public double? Step { get; set; }

    [JsonPropertyName("date_value")]
    public string? DateValue { get; set; }

    [JsonPropertyName("state")]
    public string? State { get; set; }

    [JsonPropertyName("options")]
    public List<SelectOption>? Options { get; set; }

    [JsonPropertyName("values")]
    public List<double>? Values { get; set; }

    [JsonPropertyName("min")]
    public double? Min { get; set; }

    [JsonPropertyName("max")]
    public double? Max { get; set; }

    [JsonPropertyName("unit")]
    public string? Unit { get; set; }

    [JsonPropertyName("series")]
    public List<LineChartSeries>? Series { get; set; }

    [JsonPropertyName("thresholds")]
    public List<LineChartThreshold>? Thresholds { get; set; }

    [JsonPropertyName("chart_x_axis_mode")]
    public string? ChartXAxisMode { get; set; }

    [JsonPropertyName("chart_x_axis_window")]
    public int? ChartXAxisWindow { get; set; }

    [JsonPropertyName("action")]
    public string? Action { get; set; }

    [JsonPropertyName("spacing")]
    public double? Spacing { get; set; }

    [JsonPropertyName("padding")]
    public double? Padding { get; set; }

    [JsonPropertyName("alignment")]
    public string? Alignment { get; set; }

    [JsonPropertyName("font")]
    public string? Font { get; set; }

    [JsonPropertyName("colour")]
    public string? Colour { get; set; }

    [JsonPropertyName("colour_token")]
    public string? ColourToken { get; set; }

    [JsonPropertyName("size")]
    public double? Size { get; set; }

    [JsonPropertyName("accessibility_label")]
    public string? AccessibilityLabel { get; set; }

    [JsonPropertyName("accessibility_hint")]
    public string? AccessibilityHint { get; set; }

    [JsonPropertyName("accessibility_value")]
    public string? AccessibilityValue { get; set; }

    [JsonPropertyName("children")]
    public List<ComponentNode>? Children { get; set; }
}

public class SelectOption
{
    [JsonPropertyName("value")]
    public string Value { get; set; } = "";

    [JsonPropertyName("label")]
    public string? Label { get; set; }
}

public class LineChartSeries
{
    [JsonPropertyName("name")]
    public string? Name { get; set; }

    [JsonPropertyName("values")]
    public List<double>? Values { get; set; }

    [JsonPropertyName("colour")]
    public string? Colour { get; set; }
}

public class LineChartThreshold
{
    [JsonPropertyName("value")]
    public double Value { get; set; }

    [JsonPropertyName("label")]
    public string? Label { get; set; }

    [JsonPropertyName("colour")]
    public string? Colour { get; set; }
}

public class EventMessage
{
    [JsonPropertyName("type")]
    public string Type { get; set; } = "event";

    [JsonPropertyName("action")]
    public string Action { get; set; } = "";

    [JsonPropertyName("value")]
    public string? Value { get; set; }

    [JsonPropertyName("payload")]
    public EventPayload? Payload { get; set; }
}

public class EventPayload
{
    [JsonPropertyName("string")]
    public string? String { get; set; }

    [JsonPropertyName("number")]
    public double? Number { get; set; }

    [JsonPropertyName("bool")]
    public bool? Bool { get; set; }
}
