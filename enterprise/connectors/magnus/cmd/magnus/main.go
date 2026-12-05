// Command magnus — nGoServer veritabanı proxy konnektörü.
//
// Faz 3 — Artım 1: MySQL için ÇALIŞAN transparent proxy + protokol çerçeveleme
// temeli. İstemci (mysql/DBeaver/SSMS...) Magnus'a bağlanır, Magnus hedefe
// proxy'ler. Sıradaki artım: core'a component register + bağlantı başına
// JumpServer kimlik/hedef çözme + sorgu denetimi (COM_QUERY audit).
package main

import (
	"log"
	"net"

	"github.com/seyfullahbilgic/nGoServer/enterprise/connectors/magnus/internal/config"
	"github.com/seyfullahbilgic/nGoServer/enterprise/connectors/magnus/internal/proxy"
)

var version = "0.1.0-phase3"

func main() {
	log.SetFlags(log.LstdFlags)
	cfg := config.FromEnv()
	log.Printf("nGoServer magnus (DB proxy) %s | CORE_HOST=%s", version, cfg.CoreHost)

	if cfg.UpstreamMySQL == "" {
		log.Fatal("MAGNUS_UPSTREAM_MYSQL boş — MVP transparent proxy için hedef gerekli " +
			"(ör. MAGNUS_UPSTREAM_MYSQL=db.host:3306). Faz 3+: hedef core'dan çözülecek.")
	}

	ln, err := net.Listen("tcp", cfg.ListenMySQL)
	if err != nil {
		log.Fatalf("dinleme hatası %s: %v", cfg.ListenMySQL, err)
	}
	log.Printf("MySQL proxy dinlemede %s -> %s", cfg.ListenMySQL, cfg.UpstreamMySQL)

	for {
		client, err := ln.Accept()
		if err != nil {
			log.Printf("accept hatası: %v", err)
			continue
		}
		go handleMySQL(client, cfg)
	}
}

func handleMySQL(client net.Conn, cfg config.Config) {
	defer client.Close()
	upstream, err := net.Dial("tcp", cfg.UpstreamMySQL)
	if err != nil {
		log.Printf("upstream'e bağlanılamadı %s: %v", cfg.UpstreamMySQL, err)
		return
	}
	log.Printf("oturum: %s <-> %s", client.RemoteAddr(), cfg.UpstreamMySQL)
	proxy.Pipe(client, upstream)
}
