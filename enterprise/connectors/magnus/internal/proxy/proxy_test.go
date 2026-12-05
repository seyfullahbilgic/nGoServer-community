package proxy

import (
	"bufio"
	"net"
	"testing"
	"time"
)

// TestPipeEcho: gerçek bir echo sunucusu başlatır, Pipe üzerinden veriyi
// gönderip yankının döndüğünü doğrular (çift yön akış).
func TestPipeEcho(t *testing.T) {
	// upstream echo sunucusu
	up, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer up.Close()
	go func() {
		c, err := up.Accept()
		if err != nil {
			return
		}
		go func() {
			defer c.Close()
			b := make([]byte, 256)
			for {
				n, err := c.Read(b)
				if err != nil {
					return
				}
				_, _ = c.Write(b[:n]) // echo
			}
		}()
	}()

	// Magnus'u temsil eden dinleyici: gelen bağlantıyı upstream'e Pipe'lar
	front, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer front.Close()
	go func() {
		client, err := front.Accept()
		if err != nil {
			return
		}
		upstream, err := net.Dial("tcp", up.Addr().String())
		if err != nil {
			client.Close()
			return
		}
		Pipe(client, upstream)
	}()

	// istemci: front'a bağlan, yaz, yankıyı oku
	conn, err := net.Dial("tcp", front.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	if _, err := conn.Write([]byte("ping magnus\n")); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if line != "ping magnus\n" {
		t.Fatalf("yankı uyuşmadı: %q", line)
	}
}
