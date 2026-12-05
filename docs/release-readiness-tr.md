# nGoServer Community — yayın hazırlığı kapısı

Tarih: 2026-12-05  
Durum: **PRIVATE — yayın engelli**  
Çalışma dalı: `release-readiness/final-security-public`

Bu rapor yalnızca `seyfullahbilgic/nGoServer-community` içindir. Özgün private nGoServer, nBase Community ve kişisel web sitesi değiştirilmemiştir. `main` branch değiştirilmemiştir. Önceki oturumda kullanıcı tarafından tamamlandığı bildirilen Compose/Core/login/dashboard/health testleri tekrar edilmemiştir.

## Lisans ve dağıtım

- Repo `LICENSE` metni GPL v3 metnidir; SPDX tanımı `GPL-3.0-only` olarak kullanılmıştır. Önceki `GPL-3.0-or-later` ibaresi lisans metninin vermediği ek bir izin olduğundan kaldırılmıştır.
- JumpServer upstream repository GPL-3.0 olarak tanımlıdır. Resmî FIT2CLOUD Community lisans koşulları, ürün adı, logo ve ilgili görsellerin yazılı izin olmadan kullanımını kısıtlayan hükümler içeriyor. Bu repoda upstream kodu veya logo/görsel yoktur. README ve Compose, çalışma bağımlılığını tanımlamak için JumpServer ürün/imaj adlarını kullanıyor. Bunun yayın bağlamındaki marka kullanımına uygunluğu hukuken netleştirilmedi; kamuya açmadan önce FIT2CLOUD'tan yazılı izin veya nitelikli hukuk değerlendirmesi gerekir.
- İmaj kullanımı, image katmanlarını dağıtmaktan ayrıdır: Compose yayıncı registry'sinden doğrudan pull eder; repo image katmanı, tarball veya binary barındırmaz. Son kullanıcının imajı çekip çalıştırma şartları ayrıca upstream koşullarına tabidir.
- Runtime digest ve bilinen upstream kaynakları `THIRD_PARTY_LICENSES.md` içinde listelenmiştir. İmajların tam lisans envanteri CI SBOM artifact'larının üretilmesi ve incelenmesiyle tamamlanacaktır. Şu an lisans/notice tamlığı doğrulanmış sayılmaz.
- Kaynak ağacında ve yeni repo Git geçmişinde JumpServer vendored kaynak, XPack kodu/artifact'ı veya lisans kilidi aşma mekanizması, JDBC arşivi ve marka görseli bulunmadığı önceki bağımsız kaynak incelemesinde kaydedilmiştir. Bu dalda ayrıca history/path taraması bekliyor.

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
- CI henüz bu commit için çalışmadığından açık/secret/CVE taramalarının sonucu **beklemede**. Bu aşamada tarama sonucu başarılı veya bulgular temiz denemez.
- Gözden geçirilmesi zorunlu yüzeyler: authentication/RBAC, SSH host key validation, session isolation, credential storage, OIDC/MFA, injection/SSRF ve container privileges. Bu repo JumpServer uygulama kodunu içermediğinden bu denetim upstream image için kaynak-kod düzeyinde yapılmış değildir.
- Kullanıcı tarafından sağlanan önceki Compose/Core/login/dashboard/health testleri esas alınmıştır. Bu workflow Compose smoke ile health endpoint, web yanıtı ve web restart doğrular. Gerçek hedefe SSH/RDP, authenticated login, session recording ve audit akışları workflow tarafından test edilmiyor.
- Magnus için test/build ve ayrıca gosec/govulncheck workflow'u bulunur; sonuçlar beklemede. Prototip deneysel, Compose dışında ve auth/audit entegrasyonu yoktur.

## CI ve GitHub ayarları

Workflow'un gerçek job adları: `Experimental Magnus tests`, `Compose smoke test`, `Security scans`, `Dependency Review` (PR), `Image security and SBOM`.

- Önceden `main` üzerinde `Community checks` run `47527752247` ve `47527655380` success durumundaydı. Bunlar yeni security workflow'un kontrolleri değildir.
- Bu dalın kontrol sonuçları PR açılana ve GitHub Actions tamamlanana kadar beklemede.
- Dependabot alerts ve security updates API üzerinden etkinleştirildi. Private repo alerts endpoint'i 204 döndürdü.
- Private repo branch protection ayarı GitHub Free planında API 403 ile reddedildi: Pro'ya yükseltme veya repository'yi public yapma uyarısı. Secret scanning/push protection için mevcut private plan kullanılabilirliği ayrıca doğrulanmalı. Ücretli özellikleri public olmadan etkinleştirilmiş gibi göstermiyoruz.
- Public PR'de Dependency Review workflow'u zorunlu job olarak çalışacak; branch protection ayarları ancak özellik erişimi sağlandığında kurulabilir. Required approval 0 tek geliştirici deadlock'unu önler; required checks isimleri workflow job adları olmalıdır.

## Kapsam

Yayınlanabilir kaynak adayı: GPLv3-orijinal Compose/env template ve deneysel Magnus prototipi. İmajlar upstream registry'den operatör tarafından çekilir; bu proje image dağıtmaz. XPack, vendored upstream, JDBC, logo ve binary yoktur. Magnus üretime hazır kabul edilmez. SSH/RDP erişimi, session recording ve audit test edildi olarak belgelenmez.

## Kesin yayın engelleri ve kapatma ölçütü

1. **Marka koşulu / hukuki belirsizlik:** FIT2CLOUD Community lisansında marka ve ürün adı kullanımına ilişkin kısıt nedeniyle public README/Compose kullanımının koşullara uygunluğu belirlenmedi. Yazılı izin ya da hukuk incelemesi olmadan repository private kalır.
2. **Runtime image lisans envanteri:** SBOM artifact'ları henüz üretilmedi/incelenmedi. Her imajdaki lisans/notice ve upstream kaynak bilgisi doğrulanmalı. Yalnızca SBOM üretimi yeterli değil.
3. **Güvenlik sonuçları:** Yeni CI taramaları mevcut commit için tamamlanmadı. Yüksek/critical gerçek bulgular giderilmeli veya gerekçeli risk kararı alınmalı.
4. **GitHub feature erişimi:** Private repo branch protection plan kısıtı nedeniyle ayarlanamadı; secret scanning ve push protection private erişimi doğrulanmadı. Public PR öncesinde plan/özellik gereksinimi çözümlenmeli.

Bu rapor hukuki uygunluk garantisi vermez. Engeller kapanana kadar repo private tutulmalı; PR merge, public visibility ve release oluşturulmamalıdır.
