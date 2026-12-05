# nGoServer yayın hazırlığı

## Karar

Public yayın **engelli**. FIT2CLOUD Community marka koşulları yazılı izin gerektiriyor. Chen’deki altı kalan JDBC JAR’ın tüm dağıtım şartları doğrulanmadı. Vendored kaynaklar için her bileşene kesin upstream commit eşlemesi tamamlanmadı. Tarihsel XPack lisans bayrağı değişikliği public release kapsamı açısından değerlendirilmedi. Secret geçmiş taraması eşleşmeleri içeriyor. Security CI başarısız. Tarayıcı/Dashboard workflow başarısız. Depo private kalacak. Main değiştirilmeyecek ve draft PR birleştirilmeyecek.

## Depo, kaynak kökeni ve lisanslar

- main dalı bd2822a7ef04204ce548a45e3e545b6fd2daa15a ve yalnızca README ile Apache-2.0 LICENSE içeriyor. İnceleme dalı upstream geliştirme dalının 3118e2f196d2a7d512b4261cbf2c78e943090541 commit'inden türetiliyor.
- components/core, lina, luna, koko, lion ve chen GPLv3 LICENSE metinleri içeriyor. Her bileşenin copyright ve lisans bildirimleri korunuyor. Tüm kaynak ağaçlarının tek bir tag veya commit ile aynı olduğu doğrulanmadı. Lina, Lion ve Chen için önceki dosya envanteri karşılaştırması belirli commit hash’leri buldu. Core, Luna ve KoKo için kesin tree eşleşmesi yok. Bileşenlerin sürüm/commit kaynağıyla ilgili belirsizlik yayın engeli.
- GPLv3 kapsamındaki birleşik eserin dağıtımı GPLv3 koşullarına tabidir. Kök Apache-2.0 metni geçmiş main içeriğidir ve vendored GPL kodu yeniden lisanslamaz. Bu, hukuki uygunluk görüşü değildir.
- FIT2CLOUD Community koşullarının II. bölümü JumpServer/FIT2CLOUD isim, logo ve diğer marka öğeleri için açık yazılı izin istiyor. Depoda components/core/apps/static/img/JumpServer_white_logo.svg, logo.png, logo_text.png, logo_white.png, logo_text_white.svg ve Lina logo_text_green.png dahil upstream markalı görsel varlıklar bulunuyor. Yazılı izin olmadığı için dağıtılamaz oldukları varsayılıp yayın kapsamından çıkarılmalı. Tüm kullanımlar henüz değiştirilmedi. JumpServer adı upstream kaynak atfını tanımlamak için metinde geçiyor. Bu metin kullanımının uygunluğu da onaylanmadı.
- Ticari XPack içeriğinin absence kanıtı tüm Git geçmişi, release arşivleri, alt modüller ve imaj referansları boyunca tamamlanmadı. components/core/Dockerfile-ee ticari registry.fit2cloud.com/jumpserver/xpack imajından dosya kopyalıyor. enterprise/xpack altında lisans bayrağını True yapan modül var. Bunlar Community release adayına dahil edilmemeli. Özgünlük veya clean-room köken iddiası bağımsız olarak ispatlanmış değil.
- enterprise/xpack, enterprise/connectors, enterprise/requirements-dev.txt ve enterprise/xpack_tests özgün deneysel/planlanan kod olarak izole edilmesi gereken alanlar. Bunların telif kökeni ve dağıtım şartları tamamıyla doğrulanmadığı için public Community kapsamına alınmaları önerilmez. Dosyalar bu private dalda duruyor. Nihai yayın ağacı ve kullanıcı lisans onayı bekleniyor.

### JDBC envanteri

Aşağıdaki üç arşiv doğrulanabilir dağıtım izni bulunmadığı için çalışma ağacından kaldırıldı. Bunların Chen image build context’inde bulunmadığı artık doğrulanabilir.

| Yol | Karar |
| --- | --- |
| components/chen/drivers/clickhouse/clickhouse-jdbc-0.4.6.jar | Çıkarıldı, dağıtım hakkı doğrulanmadı |
| components/chen/drivers/dameng/DmJdbcDriver18-8.1.3.140.jar | Çıkarıldı, dağıtım hakkı doğrulanmadı |
| components/chen/drivers/db2/jcc-11.5.8.0.jar | Çıkarıldı, dağıtım hakkı doğrulanmadı |
| components/chen/drivers/mariadb/mariadb-java-client-3.1.4.jar | Kaynakta tutuluyor, LGPL-2.1 bildirimi ve paketleme uyumu doğrulanmalı |
| components/chen/drivers/mysql/mysql-connector-j-8.4.0.jar | Kaynakta tutuluyor, arşivdeki lisans koşulları ve yeniden dağıtım hakkı incelenmeli |
| components/chen/drivers/oracle/ojdbc8-21.9.0.0.jar | Kaynakta tutuluyor, Oracle Free Distribution terms incelenmeli |
| components/chen/drivers/postgresql/postgresql-42.7.11.jar | Kaynakta tutuluyor, PostgreSQL lisans bildirimi eklenmeli |
| components/chen/drivers/sqlserver/mssql-jdbc-12.10.2.jre11.jar | Kaynakta tutuluyor, MIT bildirimi ve dependency notices eklenmeli |
| components/chen/drivers/sqlserver/mssql-jdbc-6.4.0.jre9.jar | Kaynakta tutuluyor, MIT bildirimi ve dependency notices eklenmeli |

Kaynak deposundaki components/chen/drivers silme işlemi build kaynak ağacını etkiler. Community Compose indirilmiş upstream image’ları çalıştırır ve bu JAR’ları kaynak deposundan üretmez. Release arşivindeki GPL corresponding source ve üçüncü taraf dependency notices için ayrı SBOM incelemesi tamamlanmadı.

## Özgün geliştirmeler ve yayın kapsamı

Community adayında Core, Lina, Luna, KoKo, Lion ve Chen bulunuyor. Compose, upstream Community imajları ile yerel bir değerlendirme ortamı kuruyor. Vendored kodu kullanarak imaj üretme süreci ayrıca doğrulanmalı.

Branding ve envanter senkronizasyonu yerel geliştirmelerdir. XPack uyumluluk modülü ve lisans bayrağı değişikliği Community Compose'a yüklenmiyor ve public dağıtımı onaylanmadı. Magnus MySQL proxy deneysel. Razor RDP ve Panda RemoteApp connector'ları iskelet. Bu üç connector Community Compose kapsamı dışında. Kaynakları private çalışma dalında korunuyor.

## Güvenlik bulguları

| Bulgu | Sınıflandırma ve işlem |
| --- | --- |
| Core API filtreleme ve serializer seçimi | Doğrulanmış açık. Upstream düzeltmesi vendored Core'a uygulandı. Compose artık `v4.10.20-ce` kullanıyor. [GHSA-6rp5-ff2m-qfrm](https://github.com/jumpserver/jumpserver/security/advisories/GHSA-6rp5-ff2m-qfrm) |
| VMware TLS sertifika doğrulaması | Doğrulanmış açık. Deneysel sağlayıcı artık sistem güven zincirini ve host adını doğruluyor. Canlı vCenter akışı test edilmedi. |
| OIDC TLS, imza doğrulaması ve debug logları | Doğrulanmış kod bulguları. Varsayılan TLS doğrulaması açıldı ve işlem genelindeki Requests değişikliği kaldırıldı. İmza doğrulaması yapılandırılmış algoritmayı kullanıyor. HMAC modu istemci sırrını kullanıyor. Ham token ve kullanıcı bilgisi hata kayıtlarından çıkarıldı. Gerçek bir kimlik sağlayıcısıyla uçtan uca test açık. |
| İlk yönetici parolası | Mevcut kontrollerle azaltılmış risk. Web ve SSH loopback'e bağlı, kurulum dört ayrı ortam sırrı gerektiriyor ve ilk oturumda parola değiştirme adımı belgeleniyor. |
| Gitleaks geçmişi ve çalışma ağacı | Başlangıçta her birinde 77 eşleşme. Demo anahtarları çıkarıldıktan sonra çalışma ağacında 73 eşleşme kaldı. Bunların 70'i vendored xterm terminal dizisi, ikisi JSEncrypt PEM biçimlendirme metni ve biri KoKo AES test anahtarı. KoKo AES test dosyası, Core Go demosu ve `components/core/utils/example_api.py` ilk vendor commit'inde upstream etiketiyle byte düzeyinde aynı. Core Python ve Java demoları upstream `a46e0a8b` commit'indeki dosyalarla aynı. Geçmişteki değerlerin gerçek sistemlerde kullanılmış olma ihtimali incelemeye açık. |
| TruffleHog | Geçmişte 9 doğrulanmamış eşleşme. Ağ üzerinden credential doğrulaması yapılmadı. JDBC testi, JDBC JAR, MongoDB örneği, KoKo testi ve Yarn lock dosyaları etkilenen konumlar. |
| Core Python bağımlılıkları | Başlangıç taramasında 28 pakette 212 uyarı kaydı, aynı paket ve uyarı kimliğine göre 168 benzersiz eşleşme. Django 5.2.20, Requests 2.33.0 ve urllib3 2.8.0 güncellemelerinden sonra 25 pakette 198 uyarı kaldı. Beş paket taranamadı. Bunlar vendored Core lock dosyasına ait. Uygulamadan erişilebilirlik ve upstream Compose imajlarındaki karşılığı ayrıca doğrulanmalı. |
| Chen npm bağımlılıkları | npm lock dosyasında 155 etkilenen paket raporlandı. 15 kritik, 54 yüksek, 75 orta, 11 düşük. Paket düzeyindeki bulgular açık. Chen imajının kullandığı Yarn ağacına veya üretim bundle'ına doğrudan genellenemez. |
| Trivy | İlk CI çalıştırmasında hedefler toplamında 251 yüksek ve 13 kritik bağımlılık eşleşmesi ile 12 yüksek yapılandırma bulgusu. Bu toplam farklı lock dosyalarında tekrarlanan eşleşmeleri içerir. Paket erişilebilirliği ve Dockerfile'ların gerçek dağıtımda kullanımı ayrı ayrı incelenmeli. |
| Gosec Magnus G115 | Yanlış pozitif. MySQL başlık uzunluğu 24 bit sınırıyla kontrol ediliyor ve uzunluğun baytları kasıtlı olarak ayrı yazılıyor. |
| Gosec Panda ve Razor G706 | Ortam değişkeni içeriği loga ham yazılıyordu. Connector iskeletlerinde kullanılmayan log satırları kaldırıldı. Her iki modülün sonraki Gosec taraması geçti. |
| Bandit | İlk taramada 17 yüksek, 45 orta, 274 düşük önem dereceli eşleşme. Hepsi açık olarak kabul edilmedi. SSH host-key doğrulaması, eski protokoller ve kriptografi bulguları yayın öncesi ayrıştırılmalı. |

SSH host-key doğrulamasının devre dışı olduğu vendored Ansible ve SFTP yolları var. Bu yollar için anahtar güven zinciri ve eski hedeflerle uyumluluk testleri açık. MFA, LDAP, credential storage, RBAC rol geçişleri, SSRF, komut enjeksiyonu ve ayrıcalık yükseltme için kapsamlı negatif test matrisi tamamlanmadı. Yayın için risk kabulü verilmedi.

Taramalar ve manuel inceleme gerçek credential veya müşteri verisi bulunmadığına dair garanti vermiyor. Çıktılar çalışma ortamında tutuluyor. Geçmişteki olası fixture ve ortam tanımlayıcıları için geçmiş yeniden yazılmadı.

`f3d8307` vendor alımındaki `components/core/apps/authentication/tests/access_key.py` dosyası sabit UUID biçimli bir API anahtar kimliği ve sır çifti içeriyor. Örnek localhost işaret ediyor ve upstream `v4.10.18` ile aynı dosya. Bu çiftin kendi ortamınızda kullanılıp kullanılmadığı doğrulanamadı. Çalışma ağacı artık örnek anahtarları ortam değişkenlerinden alıyor. Aynı commit'te asset ağacı, kuruluş testi ve Chrome applet örneği UUID'leri de upstream ile eşleşiyor. Bu değerler geçmişte duruyor ve rapora ham olarak alınmadı.

## Test ve CI

- Yerel özgün Python testleri 18/18 geçti. Magnus Go testleri geçti. Panda ve Razor derlendi ve test dosyası içermiyor.
- Sentetik OIDC kontrolünde doğru HS256 imzası kabul edildi, yapılandırılan algoritmayla uyuşmayan token reddedildi ve JWKS çağrısında TLS doğrulamasının etkin olduğu görüldü.
- Govulncheck üç özgün Go modülünde güvenlik açığı bildirmedi. İlk yerel KoKo denemesi eksik `ui/dist` ile durdu. CI gömülü frontend'leri ürettikten sonra Go build ve test adımını geçti. Aynı işte Go güvenlik tarama adımı başarısız oldu.
- Compose yapılandırması doğrulandı. İlk yerel çalışma yeniden başlatma sırasında kesildi, tekrar denemesi imaj indirme aşamasında durdu. İlk CI denemesinde PostgreSQL, Redis ve Core sağlıklı duruma geldi. Lion sağlıklı duruma gelmediği için bekleme zaman aşımına uğradı. Lion'a upstream sağlık kontrolü ve Core hazır olma bağımlılığı eklendi. CI ilk çalıştırmanın container ve volume'larını temizledi.
- GitHub Actions ilk güvenlik işi Gitleaks geçmiş eşleşmeleri, Python ve npm bulguları ve Trivy yüksek/kritik eşiği nedeniyle başarısız. Build, unit test ve Compose smoke kontrolleri aynı iş akışından izleniyor.
- Dependabot alerts ve security updates etkin. Private depo için GitHub branch protection API'si HTTP 403, secret scanning ve push protection API'si HTTP 422 döndürdü. Bu kontroller altyapı engeli olarak açık.

## Bağlantılar

- [Private repository](https://github.com/seyfullahbilgic/nGoServer)
- [Geliştirme commit'i](https://github.com/seyfullahbilgic/nGoServer/commit/3118e2f196d2a7d512b4261cbf2c78e943090541)
- [Private release-readiness dalı](https://github.com/seyfullahbilgic/nGoServer/tree/release-readiness)
- [İlk GitHub Actions çalıştırması](https://github.com/seyfullahbilgic/nGoServer/actions/runs/47507264394)
- [Lion ve OIDC düzeltmeleri sonrası CI](https://github.com/seyfullahbilgic/nGoServer/actions/runs/47508022173)
- [Tarayıcı testi ve dashboard çıktısı](https://github.com/seyfullahbilgic/nGoServer/actions/runs/47508482426)
- `v0.1.0-alpha.1` henüz yayımlanmadı.
