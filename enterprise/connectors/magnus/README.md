# magnus — Veritabanı proxy konnektörü (Faz 3 — geliştiriliyor)

**XPack eşdeğeri:** Magnus. Kullanıcının **yerel DB istemcisiyle** (SSMS,
DBeaver, `mysql`, `psql`, `sqlcmd`, `redis-cli`) JumpServer üzerinden veritabanı
varlıklarına bağlanmasını sağlar. (Chen tarayıcıda; Magnus yerel istemci için.)

## Durum — Artım 1 ✅
**Çalışan MySQL transparent proxy + protokol çerçeveleme temeli.**
- `internal/proxy`: çift yönlü TCP taşıma (protokol-bağımsız)
- `internal/mysqlproto`: MySQL paket çerçeveleme (3B uzunluk + 1B seq + payload),
  `COM_QUERY`/`COM_QUIT` tanıma — sorgu denetiminin temeli
- `internal/config`: ortam değişkeni yapılandırması
- `cmd/magnus`: MySQL dinleyici → hedefe proxy
- Go testleri: paket round-trip + proxy echo (`go test ./...` yeşil)

## Yapılandırma (env)
| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `MAGNUS_LISTEN_MYSQL` | `:33061` | MySQL dinleme adresi |
| `MAGNUS_UPSTREAM_MYSQL` | — | **MVP** hedef MySQL `host:port` (zorunlu) |
| `CORE_HOST` | `http://core:8080` | Core (Faz 3+ register) |
| `BOOTSTRAP_TOKEN` | — | Core register (Faz 3+) |

## Yerel test (gerçek MySQL ile)
```bash
# 1) test MySQL
docker run -d --name mysql-test -e MYSQL_ROOT_PASSWORD=pass -p 3306:3306 mysql:8

# 2) magnus (bu dizinden)
docker build -t ngoserver/magnus .
docker run --rm --link mysql-test -e MAGNUS_UPSTREAM_MYSQL=mysql-test:3306 \
  -p 33061:33061 ngoserver/magnus

# 3) istemciyle Magnus üzerinden bağlan
mysql -h 127.0.0.1 -P 33061 -u root -ppass -e "SELECT VERSION();"
```
Sorgu Magnus üzerinden gerçek MySQL'e proxy'lenir.

## Şimdi hazır olan protokol temeli
- `mysqlproto.ParseHandshakeUsername`: istemci handshake yanıtından kullanıcı
  adını (JumpServer connect token'ını taşır) çıkarır — Artım 2 auth'unun temeli.
- `mysqlproto.ReadPacket/WritePacket` + `COM_QUERY/COM_QUIT`: sorgu denetiminin
  temeli.

## Artım 2 blueprint (kesin — koko akışıyla birebir)
JumpServer'ın resmi Go SDK'sı ile (`github.com/jumpserver-dev/sdk-go`, koko'nun
kullandığı; **Go 1.24 gerektirir → o zaman Dockerfile base `golang:1.24`'e
çıkar**):

1. **Register:** `service.RegisterTerminalAccount(coreHost, "magnus", name, BOOTSTRAP_TOKEN)`
   → `AccessKey{ID,Secret}` → dosyaya kaydet → `service.NewAuthJMService(
   JMSCoreHost(coreHost), JMSAccessKey(id, secret))`. Heartbeat goroutine.
   > Not: core'da "magnus" terminal component tipinin kabul edildiği
   > doğrulanmalı; değilse core tarafında tip eklenir.
2. **Bağlantı başına kimlik/hedef:** istemci MySQL handshake'ini oku
   (`ParseHandshakeUsername`) → username = connect token → `jmsService.
   GetConnectTokenInfo(token, true)` → `model.ConnectToken` (User, Value=parola,
   hedef Asset + Account + Protocol). Parolayı doğrula (`token.Value == verilen`).
3. **Gerçek DB'ye auth:** ConnectToken'daki Asset.Address:Port'a bağlan,
   Account'un gerçek kullanıcı/parolasıyla MySQL auth yap (Magnus istemci rolü).
4. **Oturum + audit:** `jmsService.CreateSession(...)` → proxy → her `COM_QUERY`
   için `jmsService.PushSessionCommand(...)` → bitişte `SessionFinished(...)`.
5. **Diğer protokoller:** PostgreSQL (frontend/backend), SQLServer (TDS),
   Redis (RESP), Oracle (TNS) — her biri kendi handshake/komut ayrıştırması.

> Bu adım core ile sıkı entegrasyon + çift-taraflı MySQL auth sonlandırması
> içerir; en iyi **çalışan stack + gerçek MySQL** ile iteratif doğrulanır.
