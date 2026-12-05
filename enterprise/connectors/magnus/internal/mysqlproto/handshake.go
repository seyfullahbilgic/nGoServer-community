package mysqlproto

import (
	"bytes"
	"errors"
)

// İstemci handshake yanıtı (protokol 41) düzeni:
//   4 bayt  capability flags
//   4 bayt  max packet size
//   1 bayt  character set
//   23 bayt reserved (sıfır)
//   NUL-sonlu  username
//   ...       auth response, db, plugin (capability'e göre)
const handshakeHeaderLen = 4 + 4 + 1 + 23

var errShortHandshake = errors.New("mysqlproto: handshake yanıtı çok kısa")

// ParseHandshakeUsername, istemcinin gönderdiği handshake yanıtı payload'ından
// kullanıcı adını çıkarır. JumpServer DB akışında bu kullanıcı adı, connect
// token'ı taşır (Artım 2'de core'a bu token ile sorulacak).
func ParseHandshakeUsername(payload []byte) (string, error) {
	if len(payload) < handshakeHeaderLen+1 {
		return "", errShortHandshake
	}
	rest := payload[handshakeHeaderLen:]
	i := bytes.IndexByte(rest, 0x00)
	if i < 0 {
		return "", errors.New("mysqlproto: kullanıcı adı NUL sonlandırıcısı yok")
	}
	return string(rest[:i]), nil
}
