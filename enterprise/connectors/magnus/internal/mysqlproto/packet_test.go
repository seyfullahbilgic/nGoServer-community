package mysqlproto

import (
	"bytes"
	"testing"
)

func TestPacketRoundTrip(t *testing.T) {
	in := &Packet{Seq: 7, Payload: []byte("hello mysql")}
	var buf bytes.Buffer
	if err := WritePacket(&buf, in); err != nil {
		t.Fatalf("WritePacket: %v", err)
	}
	// header: 3 bayt uzunluk + 1 bayt seq
	if got := buf.Bytes()[0]; got != byte(len(in.Payload)) {
		t.Fatalf("uzunluk baytı = %d, beklenen %d", got, len(in.Payload))
	}
	if buf.Bytes()[3] != 7 {
		t.Fatalf("seq = %d, beklenen 7", buf.Bytes()[3])
	}
	out, err := ReadPacket(&buf)
	if err != nil {
		t.Fatalf("ReadPacket: %v", err)
	}
	if out.Seq != in.Seq || !bytes.Equal(out.Payload, in.Payload) {
		t.Fatalf("round-trip uyuşmadı: %+v != %+v", out, in)
	}
}

func TestPacketLengthEncoding(t *testing.T) {
	payload := bytes.Repeat([]byte{0x5a}, 0x12345)
	var buf bytes.Buffer
	if err := WritePacket(&buf, &Packet{Seq: 9, Payload: payload}); err != nil {
		t.Fatalf("WritePacket: %v", err)
	}
	header := buf.Bytes()[:4]
	if !bytes.Equal(header, []byte{0x45, 0x23, 0x01, 9}) {
		t.Fatalf("header = %v, expected little-endian length and sequence", header)
	}
}

func TestCommandParse(t *testing.T) {
	// COM_QUERY (0x03) + SQL metni
	p := &Packet{Seq: 0, Payload: append([]byte{ComQuery}, []byte("SELECT 1")...)}
	if p.Command() != ComQuery {
		t.Fatalf("Command = %#x, beklenen COM_QUERY", p.Command())
	}
	empty := &Packet{}
	if empty.Command() != 0 {
		t.Fatalf("boş payload Command = %#x, beklenen 0", empty.Command())
	}
}

func TestEmptyPayload(t *testing.T) {
	var buf bytes.Buffer
	if err := WritePacket(&buf, &Packet{Seq: 1}); err != nil {
		t.Fatalf("WritePacket boş: %v", err)
	}
	out, err := ReadPacket(&buf)
	if err != nil {
		t.Fatalf("ReadPacket boş: %v", err)
	}
	if out.Seq != 1 || len(out.Payload) != 0 {
		t.Fatalf("boş paket round-trip hatalı: %+v", out)
	}
}
