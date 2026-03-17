using System.Buffers.Binary;
using System.Net.Sockets;
using System.Text;
using System.Text.Json;

namespace StargraceRenderer.Protocol;

/// <summary>
/// イベントをフレーム化してTCPで送信します。
/// </summary>
public sealed class EventSender : IDisposable
{
    private const int MaxFramePayloadSize = 16 * 1024 * 1024;

    private readonly string _host;
    private readonly int _port;
    private readonly object _lock = new();
    private TcpClient? _client;
    private NetworkStream? _stream;

    public EventSender(string host, int port)
    {
        _host = host;
        _port = port;
    }

    public void SendAction(string action, string? value = null)
    {
        var message = new EventMessage
        {
            Type = "event",
            Action = action,
            Value = value,
            Payload = value is not null ? new EventPayload { String = value } : null
        };

        var json = JsonSerializer.SerializeToUtf8Bytes(message);
        SendFramed(json);
    }

    private void SendFramed(byte[] payload)
    {
        if (payload.Length == 0 || payload.Length > MaxFramePayloadSize)
            throw new ArgumentException($"不正なペイロードサイズ: {payload.Length}");

        lock (_lock)
        {
            try
            {
                EnsureConnected();
                WriteFrame(payload);
            }
            catch
            {
                CloseConnection();
                EnsureConnected();
                WriteFrame(payload);
            }
        }
    }

    private void EnsureConnected()
    {
        if (_client?.Connected == true && _stream is not null)
            return;

        CloseConnection();
        _client = new TcpClient();
        _client.Connect(_host, _port);
        _stream = _client.GetStream();
    }

    private void WriteFrame(byte[] payload)
    {
        if (_stream is null)
            throw new InvalidOperationException("接続が確立されていません");

        var header = new byte[4];
        BinaryPrimitives.WriteUInt32BigEndian(header, (uint)payload.Length);
        _stream.Write(header);
        _stream.Write(payload);
        _stream.Flush();
    }

    private void CloseConnection()
    {
        _stream?.Dispose();
        _stream = null;
        _client?.Dispose();
        _client = null;
    }

    public void Dispose()
    {
        lock (_lock)
        {
            CloseConnection();
        }
    }
}
