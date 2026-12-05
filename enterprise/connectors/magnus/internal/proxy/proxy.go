// Package proxy, iki bağlantı arasında çift yönlü bayt akışı taşır (TCP
// seviyesinde protokol-bağımsız). MySQL/PostgreSQL vb. üstüne bu taşıyıcı
// oturur; protokol-farkındalığı (kimlik/audit) ayrı katmanda eklenir.
package proxy

import (
	"io"
	"net"
)

// Pipe, a <-> b arasında iki yönde kopyalar; bir yön kapanınca her ikisini de
// kapatıp diğer yönün de bitmesini bekler.
func Pipe(a, b net.Conn) {
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(a, b); done <- struct{}{} }()
	go func() { _, _ = io.Copy(b, a); done <- struct{}{} }()
	<-done
	_ = a.Close()
	_ = b.Close()
	<-done
}
