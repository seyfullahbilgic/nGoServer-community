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
| PostgreSQL: `zlib1g`, `stdlib`, `libsqlite3-0`, `libxml2` | `CVE-2023-45853`, `CVE-2025-68121`, `CVE-2025-7458`, `CVE-2026-6653` | Debian tracker confirms its Bookworm zlib runtime does not build/provide vulnerable contrib/minizip; this is a proven package-scope false positive for PostgreSQL and Redis zlib1g. Go TLS and SQLite code paths were not established. Debian tracks libxml2 CVE-2026-6653 as a minor UAF in Bookworm and PostgreSQL XML-related use was not validated. Remaining package-level matches are unresolved, not cleared. |
| Redis: `zlib1g` | `CVE-2023-45853` | Debian confirms the vulnerable MiniZip code is not built/provided by its Bookworm zlib runtime; false positive for this package. See the evidence and individual rows in the CSV. |

- The latest artifact run `47532340377` contains image secret findings (see “Son artifact düzeltmeleri” below). The source-tree Gitleaks and Trivy secret scan were clean; that result does not clear findings embedded in upstream images.
- Earlier image scan runs identified `slapdtest/certs/server.key`; the exact upstream-fixture hash exception is narrowly scoped to that path and exact hash. It does not exempt any other secret path. The latest run still reports additional paths, so no blanket “image secrets clean” conclusion is valid.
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

## Son artifact düzeltmeleri (run `47532340377`)

Artifact'lar `runtime-image-sboms` ve `trivy-runtime-image-reports` indirildi ve analiz edildi. Run HEAD'i `0d725da658db39e090d8fe8f4567bd670dac9319`; sonuçlar bu immutable image digest'lerine aittir. HIGH/CRITICAL CVE envanterinin tamamı [CSV raporunda](security-findings-47532340377.csv) bulunur. CSV, aynı CVE'nin farklı paket, sürüm, path ve image kayıtlarını ayrı tutar; raw Trivy secret JSON'u içermez.

- Tam **1.268 package/advisory kaydı**: **1.222 HIGH**, **46 CRITICAL**; bunlar **602 farklı CVE ID** eder. CVE ID tekilleştirilerek paket eşleşmeleri kaybedilmemiştir. Image başına sayılar önceki tabloda yer alır. Her kayıt severity, image digest, package, installed/fixed version, path, Trivy başlığı ve advisory URL ile CSV'ye yazılmıştır. 1.268 kaydın çoğu için uygulama çağrı yolu henüz kanıtlanmadı; bunlar otomatik olarak güvenli sayılmadı ve `UNRESOLVED` olarak işaretlendi.
- **Confirmed present / unresolved potential exposure — Chen:** Spring WebMVC `6.2.18` (`CVE-2026-47884`, `CVE-2026-47890`), embedded Tomcat `10.1.55` (`CVE-2026-55276`, `65182`, `65637`, `65905`, `68525`), Netty Handler `4.1.135.Final` (`CVE-2026-75595`) ve OpenJDK `21.0.12.1` için critical eşleşmeler. Bileşenlerin JAR/runtime içinde bulunduğu doğrulandı; exploit ön koşulları ve app-mediated route reachability test edilmedi. Chen Compose'ta host portuna publish edilmiyor, fakat bu ağ izolasyonu tek başına kanıtlanmış güvenlik düzeltmesi değildir. Bunlar çözülmemiş yüksek etkili riskler ve yayın engelidir.
- **Core critical — unresolved:** `PyJWT 2.13.0` (`CVE-2026-102268`, fixed `2.14.0`), Pillow `12.3.0` (5 CVE, fixed `13.0.0`), Certifi `2026.7.22` (`CVE-2026-144304`, fixed `2026.10.18`), OpenSSH client (`CVE-2026-60002`) ve MariaDB client/dev packages (`CVE-2026-44172`, `49261`). Kaynak ağaçtaki doğrudan import aramaları reachability kanıtı değildir; outbound TLS ve dynamic/transitive kullanım ayrıca doğrulanmadı. MariaDB'nin server-specific advisory'si client package'ları için otomatik “not affected” hükmü oluşturmaz; upstream VEX/kanıt beklenir.
- **Kanıtlı kapsam dışı bulgular:** Debian Security Tracker, Bookworm `zlib1g` için zafiyetli `contrib/minizip` kodunun build edilmediğini/sağlanmadığını belirtiyor; PostgreSQL ve Redis `CVE-2023-45853` satırları bu nedenle Debian runtime paketleri için doğrulanmış false positive. NVD, Perl `CVE-2026-8376` için 32-bit Perl koşulu belirtiyor; taranan platform amd64 olduğundan bu tek satır bu platformda etkilenmiyor. Beş `linux-libc-dev` kernel advisory satırı image runtime kernel'inde değil; image içinde etkilenmez, host kernel ayrıca denetlenmelidir. CSV bu satırları tek tek sınıflandırır; genel suppression yoktur.
- **Diğer bulgular unresolved:** Debian, Bookworm SQLite `CVE-2025-7458` bulgusunu minor olarak takip ediyor ve libxml2 `CVE-2026-6653` için Bookworm düzeltmesini ertelemiş. Bunlar not-affected kanıtı değildir. PostgreSQL XML kullanımı, SQLite tüketicileri, Go TLS binary/code path'leri ve diğer paketlerin çağrı yolları doğrulanmadı; upstream VEX veya binary/function reachability kanıtı bekleniyor. Perl'deki diğer critical advisory'ler de unresolved kalıyor.
- **Image secret findings:** Core image'da Ansible `community.aws/.../sts_session_token.py` için bir CRITICAL AWS access-key-ID bulgusu ve `community.digitalocean/.../digital_ocean_certificate.py` için bir HIGH private-key bulgusu var. Bunlar upstream image katmanlarındaki dosya/line kayıtlarıdır; mevcut image dosyasıyla bire bir değer doğrulaması artifact'ların sunduğu redacted code context üzerinden yapılamadı. Trivy JSON Match alanı hassas olabileceği için değer rapora kopyalanmadı. Bunları gerçek credential değil diye onaylayacak kanıt yoktur: **unresolved credential exposure, public release blocker**. Upstream image publisher'dan özel kanalla bulguların fixture olup olmadığı teyit edilmeli ve varsa rotation/removal yapılmalıdır. Core `slapdtest/certs/client.key` ile PostgreSQL `/etc/ssl/private/ssl-cert-snakeoil.key` için HIGH private-key eşleşmesi de var. İkincisi Debian snakeoil varsayılan anahtarıdır; Compose PostgreSQL için özel SSL config/mount sağlamıyor ve varsayılan PostgreSQL TLS kapalıdır. Bu nedenle bu Compose tanımıyla etkisi azaltılmıştır; custom deployment config'leri bu değerlendirme kapsamı dışındadır. Client key python-ldap test paketi altında, fakat exact fixture provenance teyit edilmediğinden unresolved kalır.
- Artifact `Match` alanları credential olabilecek metin taşıyabildiğinden hiçbir raw secret report source tree'ye eklenmedi. CSV yalnızca vulnerability kayıtlarını içerir. CI job'ı Trivy secret scanner exit code'u ile fail durumuna girer; yeni CI'da bu secret JSON raporlarının artifact'a eklenmesinden önce redaction uygulanmalıdır. Önceden yüklenmiş artifact private repository scope'undadır; ancak secret doğrulanırsa publisher'dan rotate/removal talebi gerekir.

### Upstream sürüm değerlendirmesi

JumpServer upstream v4.10.x'i halen LTS ve destekli olarak listeliyor; güvenlik politikası en yeni patch'in kullanılmasını söylüyor. Resmi v4.10.22-lts release notları Nginx ve Java runtime güncellemesini kaydediyor; bu nedenle v4.10.20'den incelemeye değer patch adayıdır. Resmi `ghcr.io/jumpserver/*:v4.10.22-ce` manifest digest'leri: Core `sha256:dc73c08436660a9fef465a1935bc46e6abb51533747e65776bb5750bdf58305b`, KoKo `sha256:014da6b04370057532f95e1253746c3e27180f215a23cc39f91d9d82032f0f37`, Lion `sha256:0a238cce023b0cd91c9666c161dcc76a40d549d740a754eb41a2b20f7c8d5fe1`, Chen `sha256:15e41861cdee070326401f813bde4d59ca8e43d53438cd7eae2c5a4ff40678d2`, Web `sha256:44a2db0e09075db2062ec090a119c2c0e9cab5c43c88f7f38fb94df33701185d`. These were registry manifest references inspected, not scanned candidates. Chen image pull was attempted by digest but did not complete in the available isolated environment; none of the new image set was scanned or put through Compose, so no compatibility/safety conclusion is drawn and Compose remains unchanged.

v4.10.22 upstream source lockfile'da Pillow halen `12.3.0`, PyJWT `2.12.1` olarak görülüyor; source metadata tek başına runtime imaj fixini kanıtlamaz. Upstream security policy'de güncel 4.10 serisi tavsiye edilir ve upstream advisory kayıtları bazı uygulama açıklarının `v4.10.17` ile düzeltildiğini belirtir; mevcut v4.10.20 bu advisory'lerin minimum fix sürümünden ileridedir. Ancak bu, Trivy'nin gösterdiği bundled runtime library CVE'lerinin kapandığını kanıtlamaz. Chen v4.10.22 image pull/scan ve bütün servislerin aynı release tag'ine geçişiyle Compose smoke/behavioral compatibility henüz tamamlanmadı. Dolayısıyla **daha güvenli uygun image mevcut olduğu doğrulanmış değildir**, ama mevcut sürüme göre güvenlik iyileştirmeleri içerdiği resmi release notlarında yer alır. Mevcut Compose digest'leri korunmuştur; aday değişikliği merge için önerilmiyor.

### FIT2CLOUD marka ve lisans notu

5 Aralık 2026 tarihinde resmi [FIT2CLOUD Community License](https://www.fit2cloud.com/legal/licenses.html) tekrar incelendi. Sayfa JumpServer CE'yi GPLv3 kapsamında tanımlıyor ve ek şartlarda ürün adı, marka, logo, ürün grafikleri/tasarımının yazılı yetki olmaksızın; özellikle değiştirilmiş türevleri tanıtmak veya bağlantı/endorsement ima etmek için kullanımını yasaklıyor. Bu repo JumpServer kaynak veya image layer'larını dağıtmıyor; Compose resmi upstream image adlarını kurulum bağımlılığı olarak referanslıyor. Bu iki konu farklıdır: image adını machine-readable pull talimatında kullanmanın kapsamı ve README'de ürün adıyla attribution/marka adı kullanımının sınırı sözleşme tarafından açıkça bu proje senaryosunda yorumlanmıyor. `nGoServer-community` repository/project adı ve README attribution'ı ayrıca tanıtım/marka kullanımı olarak değerlendirilebilir. Yazılı FIT2CLOUD onayı veya uygun hukuk değerlendirmesi olmadan hukuki belirsizlik kapanmış sayılamaz. Eksik izin, kaynak/image-layer redistribution'ı iddiası değildir; repoda upstream kaynak ya da katman bulunmuyor.

## Kesin yayın engelleri ve kapatma ölçütü

1. **Marka koşulu / hukuki belirsizlik:** FIT2CLOUD Community lisansında marka ve ürün adı kullanımına ilişkin kısıt nedeniyle public README/Compose kullanımının koşullara uygunluğu belirlenmedi. Yazılı izin ya da hukuk incelemesi olmadan repository private kalır.
2. **Runtime image lisans envanteri:** Artifact SBOM'ları incelendi; 7 image'daki ~39.272 SBOM component kaydının yalnızca 1.136'sında lisans metadata'sı var (~%2.9). Bu tek başına ihlal kanıtı değildir, ama notices/full package license inventory eşleştirmesi eksik. Upstream image katmanlarını repo dağıtmadığı için üçüncü taraf image redistribution iddiası yok; downstream Compose kullanıcıları upstream pull eder. Public release için inventory'deki boşluklar ve Community terms netleştirilmeli.
3. **Güvenlik sonuçları:** Chen Spring/Tomcat/Netty ve Core TLS/JWT/Pillow/Certifi dahil gerçek paket bulguları mevcut; reachability teyit edilmediği için unresolved ve CI fail. Ek olarak Core image'da iki potential credential bulgusu var, hiçbiri bu artifact ile false-positive diye kanıtlanmadı. Upstream düzeltme/teyit ve yeniden tarama olmadan yayın engelli.
4. **GitHub feature erişimi:** Private repo branch protection, secret scanning, push protection ve Dependency Review plan kısıtları nedeniyle etkin değil. Dependabot alerts/security updates açık; diğer kontroller public repo erişiminde etkinleştirilip doğrulanmalı.

Bu rapor hukuki uygunluk garantisi vermez. Engeller kapanana kadar repo private tutulmalı; PR merge, public visibility ve release oluşturulmamalıdır.
