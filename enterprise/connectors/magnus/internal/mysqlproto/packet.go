// Package mysqlproto, MySQL istemci-sunucu tel protokolünün paket çerçevelemesini
// uygular. Bir MySQL paketi = 3 bayt little-endian uzunluk + 1 bayt sıra no +
// payload. Bu temel, ileride handshake'i (kullanıcı adından JumpServer
// varlık/hesap çözme) ve sorgu denetimini (COM_QUERY) ayrıştırmak için kullanılır.
package mysqlproto

import (
	"fmt"
	"io"
)

// MaxPayload, tek bir paketteki maksimum payload (2^24-1). Daha büyük gövdeler
// MySQL'de bölünerek gönderilir.
const MaxPayload = 1<<24 - 1

// Packet, bir MySQL protokol paketi.
type Packet struct {
	Seq     uint8
	Payload []byte
}

// ReadPacket, r'den tek bir MySQL paketi okur.
func ReadPacket(r io.Reader) (*Packet, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}
	length := int(header[0]) | int(header[1])<<8 | int(header[2])<<16
	seq := header[3]
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, err
		}
	}
	return &Packet{Seq: seq, Payload: payload}, nil
}

// WritePacket, p'yi w'ye yazar.
func WritePacket(w io.Writer, p *Packet) error {
	n := len(p.Payload)
	if n > MaxPayload {
		return fmt.Errorf("mysqlproto: payload çok büyük (%d > %d)", n, MaxPayload)
	}
	// Length is bounded above by MaxPayload, but mask each byte explicitly so
	// the little-endian protocol encoding is visibly limited to 0..255.
	header := []byte{byte(n & 0xff), byte((n >> 8) & 0xff), byte(n >> 16), p.Seq}
	if _, err := w.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := w.Write(p.Payload); err != nil {
			return err
		}
	}
	return nil
}

// Command, istemci payload'ının ilk baytıdır (COM_*). COM_QUERY=0x03 (SQL metni),
// COM_QUIT=0x01 vb. Sorgu denetimi için kullanılır.
func (p *Packet) Command() byte {
	if len(p.Payload) == 0 {
		return 0
	}
	return p.Payload[0]
}

const (
	ComQuit  byte = 0x01
	ComQuery byte = 0x03
)
