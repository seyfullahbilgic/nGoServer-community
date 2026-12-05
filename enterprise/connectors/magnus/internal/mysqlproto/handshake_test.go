package mysqlproto

import "testing"

func buildHandshakeResponse(username string) []byte {
	p := make([]byte, handshakeHeaderLen)
	// header alanları testte önemsiz (sıfır) — sadece uzunluk doğru olsun
	p = append(p, []byte(username)...)
	p = append(p, 0x00)               // username NUL
	p = append(p, 0x14)               // auth response uzunluğu (örnek)
	p = append(p, make([]byte, 20)...) // auth response gövdesi
	return p
}

func TestParseHandshakeUsername(t *testing.T) {
	payload := buildHandshakeResponse("JMS-abc123-token")
	got, err := ParseHandshakeUsername(payload)
	if err != nil {
		t.Fatalf("ParseHandshakeUsername: %v", err)
	}
	if got != "JMS-abc123-token" {
		t.Fatalf("username = %q, beklenen JMS-abc123-token", got)
	}
}

func TestParseHandshakeShort(t *testing.T) {
	if _, err := ParseHandshakeUsername(make([]byte, 10)); err == nil {
		t.Fatal("kısa payload için hata bekleniyordu")
	}
}

func TestParseHandshakeNoNul(t *testing.T) {
	// header + NUL'suz kullanıcı adı (sonlandırıcı yok)
	payload := append(make([]byte, handshakeHeaderLen), []byte("noterminator")...)
	if _, err := ParseHandshakeUsername(payload); err == nil {
		t.Fatal("NUL'suz için hata bekleniyordu")
	}
}
