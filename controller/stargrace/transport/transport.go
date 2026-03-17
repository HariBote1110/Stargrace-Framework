package transport

import (
	"fmt"
	"net"
	"os"
)

// Listener はプラットフォーム非依存のリスナーインターフェースです。
type Listener interface {
	Accept() (net.Conn, error)
	Close() error
	Addr() string
}

type unixListener struct {
	listener net.Listener
	path     string
}

func NewUnixListener(path string) (Listener, error) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("既存ソケット削除に失敗: %w", err)
	}

	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("unix ソケット待受に失敗: %w", err)
	}

	return &unixListener{listener: listener, path: path}, nil
}

func (l *unixListener) Accept() (net.Conn, error) {
	return l.listener.Accept()
}

func (l *unixListener) Close() error {
	err := l.listener.Close()
	_ = os.Remove(l.path)
	return err
}

func (l *unixListener) Addr() string {
	return l.path
}

type tcpListener struct {
	listener net.Listener
}

func NewTCPListener(port int) (Listener, error) {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("TCP 待受に失敗 (%s): %w", addr, err)
	}

	return &tcpListener{listener: listener}, nil
}

func (l *tcpListener) Accept() (net.Conn, error) {
	return l.listener.Accept()
}

func (l *tcpListener) Close() error {
	return l.listener.Close()
}

func (l *tcpListener) Addr() string {
	return l.listener.(*net.TCPListener).Addr().String()
}

// Dial はトランスポート種別に応じた接続を確立します。
func DialUnix(path string) (net.Conn, error) {
	return net.Dial("unix", path)
}

func DialTCP(port int) (net.Conn, error) {
	return net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
}
