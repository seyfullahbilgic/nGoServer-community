# nGoServer Community — yayın hazırlığı kapısı

Tarih: 2026-12-05  
Durum: **PRIVATE — yayın engelli**  
Çalışma dalı: `release-readiness/final-security-public`

Bu rapor yalnızca `seyfullahbilgic/nGoServer-community` içindir. Özgün private nGoServer, nBase Community ve kişisel web sitesi değiştirilmemiştir. `main` branch değiştirilmemiştir. Önceki oturumda kullanıcı tarafından tamamlandığı bildirilen Compose/Core/login/dashboard/health testleri tekrar edilmemiştir.

## Lisans ve dağıtım

- Repo `LICENSE` metni GPL v3 metnidir; SPDX tanımı `GPL-3.0-only` olarak kullanılmıştır. Önceki `GPL-3.0-or-later` ibaresi lisans metninin vermediği ek bir izin olduğundan kaldırılmıştır.
- JumpServer upstream repository GPL-3.0 olarak tanımlıdır. Resmî FIT2CLOUD Community lisans koşulları, ürün adı, logo ve ilgili görsellerin yazılı izin olmadan kullanımını kısıtlayan hükümler içeriyor. Bu repoda upstream kodu veya logo/görsel yoktur. README ve Compose, çalışma bağımlılığını tanımlamak için JumpServer ürün/imaj adlarını kullanıyor. Bunun yayın bağlamındaki marka kullanımına uygunluğu hukuken netleştirilmedi; kamuya açmadan önce FIT2CLOUD'tan yazılı izin veya nitelikli hukuk değerlendirmesi gerekir.
- İmaj kullanımı, image katmanlarını dağıtmaktan ayrıdır: Compose yayıncı registry'sinden doğrudan pull eder; repo image katmanı, tarball veya binary barındırmaz. Son kullanıcının imajı çekip çalıştırma şartları ayrıca upstream koşullarına tabidir.
- Runtime digest ve bilinen upstream kaynakları `THIRD_PARTY_LICENSES.md` içinde listelenmiştir. Yerel Syft 1.57.2 CycloneDX çıktıları yedi image için üretildi; yaklaşık 39.272 bileşen kaydı içinde 1.136 kayıtta lisans metadata'sı vardı. Bu araç metadata kapsamı yaklaşık %2.9; eksik kayıtlar lisanssızlık anlamına gelmez. CI SBOM artifact'ları üretildi; bileşen/notice incelemesi yapılmadığından lisans envanteri tamamlanmış sayılmaz.
- Bu repo Git geçmişi ve release branch path listesi denetlendi: JumpServer vendored source, XPack kodu/artifact'ı veya lisans kilidi aşma mekanizması, JDBC arşivi, marka görseli, image tarball'ı ya da binary path'i yok. Gitleaks tüm Git commit geçmişini de taradı ve bulgu vermedi. Bu, özgün private repo'nun geçmişi için bir temizlik/uygunluk iddiası değildir.

## Sabitlenmiş runtime imajları

`deploy/docker-compose.yml` içindeki mevcut sürümler korunmuş, Docker registry OCI index SHA256 digest'i ile sabitlenmiştir:

- `jumpserver/core:v4.10.20-ce` — `sha256:15d84c08d088a54a2b8a1442f317ae66dd5b68a1183e4cd077e3d6819d1c64d7` (core ve celery)
- `jumpserver/koko:v4.10.20-ce` — `sha256:d73c38774599dee3e0ace1d0195263c5ea8f73d9e44864d647f7f632d6d5f5f7`
- `jumpserver/lion:v4.10.20-ce` — `sha256:dd52f7951219cf49ce2471937c190325a75fa446d973c710b078ce14982fd0f9`
- `jumpserver/chen:v4.10.20-ce` — `sha256:2478e64d1633a02d46cede3804cd28a13bb7aebec7db74b56722b2c8f313f540`
- `jumpserver/web:v4.10.20-ce` — `sha256:661fd307cca43b9ec2751049593d49de888f70e93e4c7d4d129644f7f36d55f0`
- `postgres:16-bookworm` — `sha256:cd0e9518bda5f2ea667ff84d22795d089720c883f288e215d97ce57437e8ef37`
- `redis:7-bookworm` — `sha256:6b645a37f49b0546582468706b32e71a8b7fbb5ba4583d0f9e27a8004716b738`

Tag'ler açıklayıcı referans olarak durur; pull çözümlemesi digest'e bağlıdır. Bunlar 2026-12-05 tarihinde alınmış multi-platform index digest'leridir. Platform manifest digest'i registry ve runner mimarisine göre seçilir.

## Güvenlik

- Bu dalda CI ile çalışacak denetimler: Gitleaks tüm Git geçmişi ve working tree; Gosec ve Govulncheck Magnus; Trivy source dependency/secret/config; Trivy her immutable runtime image; CycloneDX SBOM.
- Syft 1.57.2 CycloneDX çıktıları yedi image için yerelde ve GitHub CI artifact'larında üretildi. Yerel 39.272 bileşen kaydının 1.136'sında lisans metadata'sı vardı (yaklaşık %2.9). Eksik lisans metadata'sı lisanssızlık anlamına gelmez, ancak notices/SBOM inventory review tamamlanmadı.
- Trivy 0.68.2, CI image taramasında aşağıdaki yüksek/critical paket bulgularını raporladı. Bu sayılar paket-advisory eşleşmesidir; aynı CVE bir image'da birden çok pakete yansıyabilir. Tam kayıtlar CI artifact `trivy-runtime-image-reports` içinde (run `47530346975`).

| Runtime image | HIGH eşleşme | CRITICAL eşleşme | Unique HIGH/CRITICAL CVE |
| --- | ---: | ---: | ---: |
| JumpServer Core | 651 | 26 | 467 |
| KoKo | 179 | 0 | 73 |
| Lion | 108 | 4 | 67 |
| Chen | 81 | 11 | 52 |
| Web | 58 | 0 | 16 |
| PostgreSQL | 123 | 4 | 64 |
| Redis | 22 | 1 | 10 |

Bu tarama PR image-security job'ını bilerek **başarısız** kıldı; bulgular silinmedi veya genel suppression ile gizlenmedi. Kritik bulguların reachability triage özeti:

| Image / affected package path | CVE (Trivy Critical) | Severity and reachability / exposure classification |
| --- | --- | --- |
| Core: `opt/jumpserver/.venv/lib/python3.14/site-packages/pillow-12.3.0.dist-info/METADATA` | `CVE-2026-112393`, `112398`, `112403`, `112900`, `96639` | Critical heap corruption / image decode / Ghostscript argument issues. Checked upstream CE source at v4.10.20 for direct `PIL` imports and did not find any; transitive/dynamic call path was not disproved. Remote exploitability is unverified; treat as potential risk until upstream proves unused or supplies fixed image. |
| Core: `.../pyjwt-2.13.0.dist-info/METADATA` | `CVE-2026-102268` | Critical JWT signature verification issue. PyJWT appears through `adal`/MSAL dependency metadata; no direct PyJWT/ADAL imports or decode call were found in checked v4.10.20 source. The advisory requires a particular mixed-algorithm/public-key flow. Likely unreachable in inspected CE source, but image call graph was not fully proven. |
| Core: `linux-libc-dev` | `CVE-2026-139281`, `143060`, `143150`, `99083`, `99362` | Critical kernel firewall/ksmbd/NFS/TCP findings attached to a kernel headers package. Containers use the host kernel; the image does not supply the running kernel. Classified as image-package false positives for exploitability; host kernel requires separate assessment. |
| Core: `libmariadb*` and `mariadb-common` | `CVE-2026-44172`, `49261` | Critical SQL escaping / MariaDB server callback advisories. The image includes client/development packages; one issue is server-specific and neither advisory's affected function was shown reachable in this application. Keep as unresolved until upstream confirms package/function reachability. |
| Core: `openssh-client` | `CVE-2026-60002` | Critical OpenSSH client use-after-free during host-key re-exchange. Relevant only if the image invokes this client against an untrusted SSH peer. The documented Compose SSH gateway is KoKo, not this package; no proof of Core invocation was obtained. Potentially unreachable, not cleared. |
| Core: `certifi` | `CVE-2026-144304` | Critical CA distrust advisory. TLS consumers may be affected if they accept a chain rooted in the affected CA. Core uses outbound identity/provider connections; impact is not excluded, so treat as unresolved. |
| Chen: `opt/chen/chen.jar/BOOT-INF/lib/spring-webmvc-6.2.18.jar` | `CVE-2026-47884`, `47890` | Critical Spring MVC XSLT RCE / SSE stream advisory. Component is present in Chen's embedded server; Chen is reachable on the Compose network but has no host-published port. Exact route reachability is unreviewed. Potential internal/app-mediated exposure; blocker. |
| Chen: `opt/chen/chen.jar/BOOT-INF/lib/tomcat-embed-core-10.1.55.jar` | `CVE-2026-55276`, `65182`, `65637`, `65905`, `68525` | Critical Tomcat logging/security-constraint/SNI/DIGEST/FORM findings. Embedded server is internal-only in this Compose file, but app-mediated/internal exposure and route configuration have not been validated. Treat as unresolved; blocker. |
| Chen: `opt/chen/chen.jar/BOOT-INF/lib/netty-handler-4.1.135.Final.jar` | `CVE-2026-75595` | Critical SNI routing bypass. Embedded service has no host port, but internal/app-mediated reachability remains unverified; blocker. |
| Chen: `openjdk-21-jre-headless` | `CVE-2026-114820`, `114938`, `91403` | Critical JRE trust-store and AVX-512 memory-corruption advisories. Chen uses Java; the relevant input and host CPU preconditions were not tested. Trust-store issue can affect outbound TLS; unresolved. |
| Lion: `libbrotli1`, `perl-base` | `CVE-2026-111497`, `13221`, `42496`, `8376` | Critical Brotli write and Perl parser/archive findings. `8376` specifies 32-bit builds and does not match this amd64 deployment; the remaining libraries' runtime call paths were not proven. Lion has no host-published port. Potentially unreachable package-level matches, still pending upstream triage. |
| PostgreSQL: `zlib1g`, `stdlib`, `libsqlite3-0`, `libxml2` | `CVE-2023-45853`, `CVE-2025-68121`, `CVE-2025-7458`, `CVE-2026-6653` | Critical scanner matches include archive/Go TLS/SQLite/Windows libxml2 paths; those components are not known to serve a corresponding function in PostgreSQL. Exact Go binary and dependency call path were not established. Package-level matches, not verified exploits; retain pending upstream/package-level VEX review. |
| Redis: `zlib1g` | `CVE-2023-45853` | Same archive-library package-level match as PostgreSQL. Redis runtime path not established; pending package-level VEX review. |

- Trivy secret results for the seven images had no findings after the hash-verified python-ldap test-fixture path exception described below. The exception is applied per image only when the exact file hash matches; other files and images remain scanned. The source-tree Gitleaks and Trivy secret scan were clean.
- Trivy secret scan Core içindeki `/opt/jumpserver/.venv/lib/python3.14/site-packages/slapdtest/certs/server.key` dosyasını HIGH olarak buldu. SHA256 değeri `df296a558cfefdb4adb21c17484fdf5353902dbbf5daf661ab6a93479e9a4141`; upstream `python-ldap` 3.4.5 kaynak kodundaki test fixture ile birebir eşleşiyor. Upstream fixture README'si dosyanın test slapd server private key'i olduğunu belirtiyor. Bu kullanıcı credential'ı değil ve uygulamanın startup yapılandırmasında kullanılmıyor; ancak imajdan silinemediği için harici kullanım riski var. CI, bu dosya yolu image'da varsa ancak hash'i fixture hash'i ile eşleştiğinde yalnızca o image'ın secret scan'inden çıkarıyor. Farklı içerik aynı path'te olursa normal biçimde taranıyor. Sınıflandırma: bilinen test fixture false positive'i ve sınırlandırılmış upstream kalıntı riski.
- Magnus Gosec `G115` iki bulgu verdi: `enterprise/connectors/magnus/internal/mysqlproto/packet.go:45` içindeki 3 bayt little-endian wire format dönüşümleri. Payload önceden `MaxPayload` ile `2^24-1` değerinde sınırlandığı için dönüşümler taşmıyor; kodu alt 8 bitleri açıkça maskelenecek şekilde değiştirdim ve 0x12345 sınır örneği testi ekledim. Bu bulgular ilk CI sürümünde gerçek integer overflow değil, sınırlamayı statik analiz aracının çıkaramamasıydı; düzeltme sonrası Gosec sonucu bekleniyor.
- Gözden geçirilmesi zorunlu yüzeyler: authentication/RBAC, SSH host key validation, session isolation, credential storage, OIDC/MFA, injection/SSRF ve container privileges. Bu repo JumpServer uygulama kodunu içermediğinden bu denetim upstream image için kaynak-kod düzeyinde yapılmış değildir.
- Kullanıcı tarafından sağlanan önceki Compose/Core/login/dashboard/health testleri esas alınmıştır. Bu workflow Compose smoke ile health endpoint, web yanıtı ve web restart doğrular. Gerçek hedefe SSH/RDP, authenticated login, session recording ve audit akışları workflow tarafından test edilmiyor.
- Magnus için test/build ve ayrıca gosec/govulncheck workflow'u bulunur; sonuçlar beklemede. Prototip deneysel, Compose dışında ve auth/audit entegrasyonu yoktur.

## CI ve GitHub ayarları

Workflow'un gerçek job adları: `Experimental Magnus tests`, `Compose smoke test`, `Security scans`, `Dependency Review` (PR), `Image security and SBOM`.

- Önceden `main` üzerindeki `Community checks` run'ları `47527752247` ve `47527655380` başarılıydı.
- PR run `47530346975` (6a523cb): Magnus tests/build **pass**, Compose smoke **pass**, Security scans **pass**, Dependency Review **skipped** (private plan), Image security and SBOM **fail** (HIGH/CRITICAL bulgular nedeniyle); SBOM ve scan raporu artifact'ları üretildi.
- PR run `47530529853` (c8a4a8a): Magnus tests/build **pass**, Compose smoke **pass**, Security scans **pass**, Dependency Review **skipped**, Image security and SBOM **fail** (HIGH/CRITICAL); SBOM ve scan raporu artifact'ları üretildi.
- En son tamamlanan run `47531234319` (a399654): Magnus tests/build **pass**, Compose smoke **pass**, Security scans **pass**, Dependency Review **skipped**, Image security and SBOM **fail** (1,222 HIGH / 46 CRITICAL). CycloneDX SBOM ve Trivy JSON raporları upload edildi; bu run, rapor metnini düzelten doc-only commit'ten hemen önce tamamlandı.
- Dependabot alerts ve security updates API üzerinden etkinleştirildi. Private repo alerts endpoint'i 204 döndürdü.
- Private repo branch protection ayarı GitHub Free planında API 403 ile reddedildi: Pro'ya yükseltme veya repository'yi public yapma uyarısı. Secret scanning/push protection etkinleştirme API'si HTTP 422 `Secret scanning is not available for this repository` yanıtı verdi. Ücretli özellikleri public olmadan etkinleştirilmiş gibi göstermiyoruz.
- GitHub `Dependency Review` action bu private repo'da çalıştırılınca `Dependency review is not supported on this repository` hatası verdi; mevcut plan Advanced Security/dependency graph erişimi sağlamıyor. Workflow job'ı private görünürlükte skip edilecek, public PR'de etkin olacak. Private PR'deki Go vuln scan ve Trivy vuln scan ayrı kontrollerdir; bu, GitHub Dependency Review'in yerine geçtiği anlamına gelmez.
- Branch protection ayarları ancak public plan/özellik erişimi sağlandığında kurulabilir. Required approval 0 tek geliştirici deadlock'unu önler; required checks isimleri workflow job adları olmalıdır.

## Kapsam

Yayınlanabilir kaynak adayı: GPL-3.0-only Compose/env template ve deneysel Magnus prototipi. İmajlar upstream registry'den operatör tarafından çekilir; bu proje image dağıtmaz. XPack, vendored upstream, JDBC, logo ve binary yoktur. Magnus üretime hazır kabul edilmez. SSH/RDP erişimi, session recording ve audit test edildi olarak belgelenmez.

## Kesin yayın engelleri ve kapatma ölçütü

1. **Marka koşulu / hukuki belirsizlik:** FIT2CLOUD Community lisansında marka ve ürün adı kullanımına ilişkin kısıt nedeniyle public README/Compose kullanımının koşullara uygunluğu belirlenmedi. Yazılı izin ya da hukuk incelemesi olmadan repository private kalır.
2. **Runtime image lisans envanteri:** Yerelde CycloneDX SBOM üretildi, ancak metadata lisans kapsamı yaklaşık %2.9 ve image notice'larıyla eşleştirme yapılmadı. CI artifact'ları henüz incelenmedi. Her imajdaki lisans/notice ve upstream kaynak bilgisi doğrulanmalı. Yalnızca SBOM üretimi yeterli değil.
3. **Güvenlik sonuçları:** Yedi image'da toplam 1.222 HIGH ve 46 CRITICAL package-advisory eşleşmesi var. Özellikle Chen Spring/Tomcat/Netty ve Core TLS/trust/image-codec bileşenlerinin reachable akışları upstream ile doğrulanmalı, gerekli upstream image düzeltmesi uygulanıp tekrar taranmalı. CI bu yüzden fail olur. Bu triage ve düzeltme tamamlanana kadar yayın engelli kalır. CI image secret scan'in tek istisnası yalnızca hash'i doğrulanmış python-ldap test key dosyasıdır.
4. **GitHub feature erişimi:** Private repo branch protection, secret scanning, push protection ve Dependency Review plan kısıtları nedeniyle etkin değil. Dependabot alerts/security updates açık; diğer kontroller public repo erişiminde etkinleştirilip doğrulanmalı.

Bu rapor hukuki uygunluk garantisi vermez. Engeller kapanana kadar repo private tutulmalı; PR merge, public visibility ve release oluşturulmamalıdır.
