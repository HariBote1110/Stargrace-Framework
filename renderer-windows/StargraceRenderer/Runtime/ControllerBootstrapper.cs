using System.Diagnostics;

namespace StargraceRenderer.Runtime;

/// <summary>
/// Go Controller プロセスを起動・管理します。
/// Swift 版の ControllerBootstrapper に相当します。
/// </summary>
public sealed class ControllerBootstrapper : IDisposable
{
    private Process? _process;

    public bool Launch(int renderPort, int eventPort, string mode = "counter", string message = "Stargrace Counter")
    {
        var controllerPath = ResolveControllerPath();
        if (controllerPath is null)
            return false;

        var startInfo = new ProcessStartInfo
        {
            FileName = controllerPath,
            Arguments = $"--transport tcp --port {renderPort} --mode {mode} --message \"{message}\"",
            UseShellExecute = false,
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            CreateNoWindow = true,
        };

        try
        {
            _process = Process.Start(startInfo);
            if (_process is not null)
            {
                _process.OutputDataReceived += (_, e) =>
                {
                    if (e.Data is not null)
                        Debug.WriteLine($"[Controller] {e.Data}");
                };
                _process.ErrorDataReceived += (_, e) =>
                {
                    if (e.Data is not null)
                        Debug.WriteLine($"[Controller:ERR] {e.Data}");
                };
                _process.BeginOutputReadLine();
                _process.BeginErrorReadLine();
            }

            return _process is not null;
        }
        catch (Exception ex)
        {
            Debug.WriteLine($"Controller 起動に失敗: {ex.Message}");
            return false;
        }
    }

    private static string? ResolveControllerPath()
    {
        // 環境変数で明示指定
        var envPath = Environment.GetEnvironmentVariable("STARGRACE_CONTROLLER_PATH");
        if (envPath is not null && File.Exists(envPath))
            return envPath;

        // 実行ファイルと同ディレクトリの stargrace-controller.exe
        var baseDir = AppContext.BaseDirectory;
        var siblingPath = Path.Combine(baseDir, "stargrace-controller.exe");
        if (File.Exists(siblingPath))
            return siblingPath;

        // カレントディレクトリ
        var currentPath = Path.Combine(Directory.GetCurrentDirectory(), "stargrace-controller.exe");
        if (File.Exists(currentPath))
            return currentPath;

        return null;
    }

    public void Dispose()
    {
        if (_process is { HasExited: false })
        {
            try
            {
                _process.Kill(entireProcessTree: true);
                _process.WaitForExit(3000);
            }
            catch
            {
                // ignore
            }
        }
        _process?.Dispose();
    }
}
