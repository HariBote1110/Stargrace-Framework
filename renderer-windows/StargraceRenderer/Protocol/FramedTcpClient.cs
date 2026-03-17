using System.Buffers.Binary;
using System.Net.Sockets;
using System.Text.Json;

namespace StargraceRenderer.Protocol;

/// <summary>
/// TCP接続でフレーム化されたJSONメッセージを受信します。
/// フレーミングプロトコル: 4byte big-endian length prefix + JSON payload。
/// </summary>
public sealed class FramedTcpClient : IDisposable
{
    private const int FrameHeaderSize = 4;
    private const int MaxFramePayloadSize = 16 * 1024 * 1024;

    private readonly string _host;
    private readonly int _port;
    private TcpClient? _client;
    private NetworkStream? _stream;
    private CancellationTokenSource? _cts;

    public FramedTcpClient(string host, int port)
    {
        _host = host;
        _port = port;
    }

    public async Task ConnectAsync(CancellationToken cancellationToken = default)
    {
        _client = new TcpClient();
        await _client.ConnectAsync(_host, _port, cancellationToken);
        _stream = _client.GetStream();
    }

    public async Task ListenAsync(Action<byte[]> onMessage, CancellationToken cancellationToken = default)
    {
        _cts = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
        var token = _cts.Token;

        if (_stream is null)
            throw new InvalidOperationException("接続が確立されていません");

        var headerBuffer = new byte[FrameHeaderSize];

        while (!token.IsCancellationRequested)
        {
            int headerRead;
            try
            {
                headerRead = await ReadExactAsync(_stream, headerBuffer, FrameHeaderSize, token);
            }
            catch (OperationCanceledException)
            {
                break;
            }
            catch (IOException)
            {
                break;
            }

            if (headerRead < FrameHeaderSize)
                break;

            var frameSize = (int)BinaryPrimitives.ReadUInt32BigEndian(headerBuffer);
            if (frameSize <= 0 || frameSize > MaxFramePayloadSize)
                break;

            var payload = new byte[frameSize];
            var payloadRead = await ReadExactAsync(_stream, payload, frameSize, token);
            if (payloadRead < frameSize)
                break;

            onMessage(payload);
        }
    }

    private static async Task<int> ReadExactAsync(NetworkStream stream, byte[] buffer, int count, CancellationToken ct)
    {
        var offset = 0;
        while (offset < count)
        {
            var read = await stream.ReadAsync(buffer.AsMemory(offset, count - offset), ct);
            if (read == 0)
                return offset;
            offset += read;
        }
        return offset;
    }

    public void Dispose()
    {
        _cts?.Cancel();
        _stream?.Dispose();
        _client?.Dispose();
    }
}
