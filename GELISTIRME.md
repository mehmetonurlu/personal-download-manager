# Hızlı İndir — geliştirici rehberi

IDM benzeri, ücretsiz video ve dosya indirme yöneticisi. Windows 10/11 (64-bit).
Arka planda **yt-dlp** (video çözümleme), **aria2** (çok bağlantılı indirme),
**FFmpeg** (birleştirme / MP3) ve **Deno** (YouTube şifre çözme) kullanır.

## Hızlı başlangıç

1. **Go'yu kur:** <https://go.dev/dl/> → Windows için `.msi` (1.23 veya üstü). Kurduktan sonra yeni bir terminal aç.
2. Bu klasörde **`build.bat`**'a çift tıkla.
   - İlk seferde yt-dlp ve aria2 `build-cache\` klasörüne indirilir (internet gerekir).
   - Çıktı: **`dist\HizliIndir-Kurulum.exe`**
3. Geliştirirken programı kurmadan denemek için: terminalde **`build.bat -Run`**
   - Program `dev\` klasörüne konsollu olarak derlenip açılır, hata mesajları terminalde görünür.
   - Kurulu Hızlı İndir açıksa önce saat yanındaki simgeden **Çıkış** yap (aynı anda tek kopya çalışır).
   - FFmpeg/Deno eksikse program açılınca `dev\tools\` içine kendisi indirir.

Başka hiçbir şey kurman gerekmez. Bütün Go bağımlılıkları `third_party\` içinde, internetsiz derlenir.

## Arayüzü tarayıcıda geliştirme (en hızlı yol)

```
go run ./cmd/devserver
```

Sonra tarayıcıda <http://127.0.0.1:41730> adresini aç. `ui\` klasöründeki dosyaları değiştirip
sayfayı yenilemen yeterli, derleme gerekmez. Gerçek indirme yapar (araçları `dev\tools\`'tan alır,
önce bir kez `build.bat -Run` çalıştır). Klasör seçme, dosya açma gibi Windows işleri burada sadece
terminale yazdırılır.

## Klasör yapısı

| Yer | Ne var |
|---|---|
| `ui/` | Programın arayüzü: `index.html`, `app.css` (renkler, tema), `app.js` (bütün ekranlar) |
| `extension/` | Tarayıcı eklentisi (Chrome/Edge/Brave/Opera/Vivaldi, Manifest V3) |
| `internal/core/` | İndirme motoru — Windows'tan bağımsız, test edilebilir |
| `internal/win/` | Windows'a özel işler: tepsi simgesi, klasör seçici, kayıt defteri, kısayollar, tarayıcı bulma |
| `cmd/app/` | Program (`HizliIndir.exe`): pencere + motor + tepsi |
| `cmd/setup/` | Kurulum sihirbazı (`setup.html` arayüzü, `main.go` kurulum adımları) |
| `cmd/devserver/` | Arayüzü penceresiz, tarayıcıda çalıştırma |
| `cmd/mkres/` | exe'ye simge, sürüm bilgisi ve manifest gömer |
| `cmd/mkpayload/` | Kurulumun içine giren zip'i hazırlar |
| `assets/` | Logo (`logo.svg`) ve simge (`app.ico`) |
| `third_party/` | Bağımlılıklar (bazıları küçük değişikliklerle, aşağıya bak) |

### internal/core içinde

- `types.go` — sürüm numarası (`AppVersion`), ayarlar, indirme kaydı alanları, port (41730)
- `scheduler.go` — zamanlayıcı (saat aralığı, günler) ve "Bitince" (uyku / kapat, 60 sn geri sayım)
- `theme.go` — renk paletleri (`Palettes`); arayüz ve eklenti renklerini buradan alır
- `links.go` — panoya kopyalanan bağlantının indirilebilir olup olmadığı (`LooksDownloadable`)
- `torrent.go` — torrentlerin programa bağlandığı yer: magnet / .torrent çözümleme, indirme işi,
  "Sadece izle" (geçici klasör: `%LOCALAPPDATA%\HizliIndir\izle`), dosya silme
- `server_media.go` — oynatıcının arka ucu: `/api/stream` (Range destekli akış), `/api/probe`
  (ffprobe ile video bilgisi, nasıl oynatılacağına karar), `/api/play` (FFmpeg ile anlık çeviri:
  `remux` = sadece kap/ses değişir, `transcode` = H.264'e çevrilir, NVIDIA varsa `h264_nvenc`),
  `/api/subs` (.srt → WebVTT; Windows-1254 Türkçe altyazılar UTF-8'e çevrilir)

### Torrent motoru (`internal/torrent/`)

Kendi yazdığımız, **sadece indiren** küçük bir BitTorrent istemcisi; dışarıdan kütüphane yok.
Kimseye tek bayt yüklemez: eşlerin istekleri yok sayılır, kimseye "unchoke" gönderilmez,
dinlenen port yoktur, tracker'a `uploaded=0` bildirilir.

- `bencode.go` — bencode okuma/yazma
- `metainfo.go` — .torrent ve magnet okuma; dosya yolları güvenli hale getirilir (`..`, `CON` gibi
  adlar engellenir, torrent indirme klasörünün dışına yazamaz)
- `tracker.go` — HTTP ve UDP tracker'lar · `dht.go` — salt okunur DHT (eş arama)
- `peer.go` — eş protokolü, magnet için bilgi alma (BEP 9), eş değişimi (PEX)
- `torrent.go` — parça seçimi (izlerken: oynatılan yerden itibaren sırayla; değilse en nadir parça
  önce), SHA-1 doğrulama, diske yazma, kaldığı yerden devam (`*.state` dosyaları), `Reader`
  (oynatıcı için bekleyerek okuyan `io.ReadSeeker`)
- `testseed.go` — testler için sahte seed (programa dahil edilmez); `go test ./internal/torrent/`
- `manager.go` — kuyruk, başlat/duraklat/sil, kaydetme (`%LOCALAPPDATA%\HizliIndir\downloads.json`)
- `runner.go` — yt-dlp / aria2 komut satırı ve çıktılarından ilerleme okuma
- `analyze.go` — bağlantı çözümleme (kaliteler, boyut tahmini, dosya bağlantıları)
- `components.go` — yt-dlp/aria2/FFmpeg/Deno indirme ve güncelleme
- `server.go` — arayüzün ve eklentinin konuştuğu yerel HTTP API (`/api/...`)
- `runner_test.go`, `manager_test.go` — testler: `go test ./internal/core/`
  (`manager_test.go` sahte bir yt-dlp betiğiyle uçtan uca dener; Windows dışında çalışır)

## Nasıl çalışıyor?

```
Tarayıcı eklentisi ──POST /api/ext/add──┐
                                         ▼
 WebView2 penceresi (ui/) ◄──SSE──  yerel sunucu 127.0.0.1:41730  ──► Manager ──► yt-dlp.exe / aria2c.exe
```

- Arayüz, Windows'un yerleşik **WebView2**'si içinde açılan bir web sayfası; motorla `fetch` ve
  `/api/events` (canlı olaylar) üzerinden konuşur.
- **Güvenlik:** sunucu yalnızca `127.0.0.1`'i dinler. Bir şeyi değiştiren her uç (`/api/quit`,
  `/api/add`…) sadece JSON'lu **POST** kabul eder; GET ile yalnızca okuma uçları (`readOnly` listesi)
  açıktır, böylece bir web sitesi `<img src=…/api/quit>` gibi hilelerle programa dokunamaz.
  Komut gönderebilenler: programın kendi sayfası (aynı kaynak) ve **anahtarı** bilenler. Anahtar
  kurulumda `%LOCALAPPDATA%\HizliIndir\ext-key` dosyasına bir kez üretilir, eklentiye
  `browser.json` içinde verilir ve her istekte `X-HZ-Key` başlığıyla gönderilir. Başka eklentiler
  ve siteler bu anahtarı bilmez. Anahtarsız (eski) eklenti gelirse program "eklentiyi yenile" uyarısı gösterir.
- Program kapalıyken eklenti `hizliindir://add?url=...` bağlantısıyla programı başlatır
  (kurulum bu protokolü kaydeder).
- **Tarayıcı indirmelerini yakalama** (`extension/background.js` → `onDeterminingFilename` / `takeOver`):
  tarayıcı bir dosyanın adını ve yerini belirlerken (kaydetme penceresini göstermeden önce) eklenti
  programa `/api/ext/download/check` ile "alır mısın?" diye sorar. Hayır derse (ya da program kapalıysa)
  tarayıcı hiçbir şey olmamış gibi devam eder. Evet derse tarayıcıdaki indirme iptal edilir, kaydetme
  penceresi hiç açılmaz ve program onay penceresini gösterir (`/api/ext/download` → `external` olayı).
  Duraklatma yoktur, hiçbir dosya iki kez inmez.
- **Parçalı indirme anahtarı:** her indirmenin kendi ayarı (`Download.Single`). YouTube'da varsayılan
  kapalı, diğerlerinde Tercihler → Hız'daki ayara göre açık (`SegmentedDefault`).
- Aynı bağlantı bitmemiş haliyle listedeyse tekrar eklenmez (videoda aynı tür ve kalite için).
- YouTube tek bağlantıyla iner (çoklu bağlantıyı yavaşlatıyor); diğer siteler ve dosyalar
  ayarlardaki bağlantı sayısıyla aria2 üzerinden iner. aria2 başarısız olursa otomatik olarak normal
  indiriciyle tekrar dener.

- **Beyaz pencere koruması** (`cmd/app/main.go`): pencere tepsiye gizlenince WebView2'nin çizimi
  durdurulur (`SetVisible(false)`), açılınca yeniden başlatılır. WebView2'nin bir süreci çökerse
  (`ProcessFailedHandler`) sayfa yeniden yüklenir, tarayıcı süreci tamamen giderse program kendini
  `--relaunch` ile yeniden başlatır. Ayrıca pencere her açıldığında arayüzün bağlandığı kontrol edilir
  (`checkAlive`): bağlanmazsa önce sayfa yenilenir, olmazsa program yeniden başlar.
- **Zamanlayıcı:** "Zamanlayıcıya bırak" denen indirmeler (`Download.Scheduled`) yalnızca seçilen
  saatlerde iner; saat dolunca duraklayıp sonraki aralıkta devam eder. Zamanlayıcı kapatılırsa hemen iner.
- **Bitince:** alt çubuktaki düğme. Hepsi bitince 60 saniyelik, iptal edilebilir bir geri sayım çıkar.
  Bilerek kaydedilmez: program yeniden açılınca "hiçbir şey"e döner.
- **Pano:** kopyalanan bağlantı bilinen bir video sitesinin video sayfasıysa ya da bir dosyaya
  gidiyorsa köşede "İndireyim mi?" bildirimi çıkar (`internal/win/power.go` → `WatchClipboard`).

## Sürüm notları

### 1.0.8
- **Çerezler kaybolmuyor:** 24 saatten eski çerez dosyaları artık yalnızca listede hiçbir indirme onları
  kullanmıyorsa siliniyor (`cleanStaleCookies`). Önceden duraklatılıp günler sonra devam ettirilen, giriş isteyen
  bir indirme 403 hatası verebiliyordu.
- **Kayıt dosyaları güvende:** `Save` artık tek seferde bir kez çalışıyor (`saveMu`); periyodik kayıt ile kapanış /
  "Bitince kapat" kaydı aynı `.tmp` dosyasına birlikte yazamıyor, eski liste yenisinin üstüne yazılamıyor. Dosya
  diske `Sync` edilip öyle yerine konuyor; yazılamazsa bir sonraki turda tekrar deneniyor. Okunamayan
  `downloads.json` / `settings.json` silinmeden önce `*.bozuk-<tarih>.bak` olarak yanına kopyalanıyor.
- **Aynı bağlantı iki kez girmiyor:** `Add` kopya kontrolünü ekleme ile aynı kilit içinde bir kez daha yapıyor.
- **Güvenlik:** `hizliindir://` bağlantıları (her web sayfası açabilir) "Hızlı ekle" açık olsa bile her zaman
  "Yeni indirme" penceresini açıyor; anahtarlı kendi eklentimizden gelenler eskisi gibi hemen ekleniyor.
  `/api/stream`, `/api/play`, `/api/subs` cevaplarına `X-Content-Type-Options: nosniff` ve
  `Content-Security-Policy: sandbox` eklendi: indirilmiş bir `.html`/`.svg` programın adresinde sayfa gibi çalışamaz.
- Kurulumdaki `installing` bayrağı `atomic.Bool` oldu. Testler: `internal/core/fixes108_test.go`.

### 1.0.7
- **Eklenti otomatik kuruluyor:** Tercihler → Tarayıcı eklentileri → **Eklentiyi kur** artık tarayıcının eklentiler
  sayfasını yeni pencerede açıp **Geliştirici modu**nu açıyor, **Paketlenmemiş öğe yükle**'ye basıyor ve eklenti
  klasörünü kendisi seçiyor (`internal/win/extauto.ps1`, Windows UI Automation; ekranda görünerek olur). Tarayıcılar
  paketlenmemiş eklentinin arka planda sessizce kurulmasına artık izin vermiyor (Chrome 137 `--load-extension`'ı
  kaldırdı), kalan tek otomatik yol bu. Olmazsa (farklı dil, farklı sayfa düzeni) eski 4 adımlık rehber "neden olmadı"
  açıklamasıyla çıkar, "Tekrar dene" de var. İlerleme `extInstall` olaylarıyla gelir.
- Düzeltme: **aynı adlı ikinci video** (aynı başlıklı başka video ya da aynı videonun başka kalitesi) hiç inmeden
  "Tamamlandı" görünüyordu. Artık "Video (1).mp4" gibi kendi dosyasına iner (`freeMediaName`).
- Düzeltme: **Bitince → Kapat/Uyku** geri sayımı yeni bir indirme başlayınca (ya da oynatıcı açılınca) duruyor ve o da
  bitince yeniden başlıyor; 60 saniye dolunca her şeyin bittiği bir kez daha kontrol ediliyor. Son indirme hatayla
  biterse de geri sayım başlıyor (önceden bilgisayar açık kalıyordu).
- Düzeltme: **yt-dlp güncellemesi** artık çalışan indirmelerin bitmesini beklemiyor ve kuyruğu kilitlemiyor: çalışanlar
  eski kopyayla devam eder, yeni indirmeler yalnızca dosyalar değiştirilirken (bir an) bekler. Bileşenler indirme
  sürerken de güncellenebiliyor.
- Düzeltme: bir torrente **Oynat** denince "izleme sırası" kalıcı oluyordu (kuyruğu ve genel hız sınırını sonsuza dek
  atlıyordu). Artık oynatıcı kapanınca normale döner; duraklatılmışken oynatılan torrent yeniden duraklar.
  "Sadece izle" dosyaları, harici oynatıcı (VLC…) hâlâ okurken silinmiyor.
- Düzeltme: bağlantı çözümlemesi iptal edilince ya da zaman aşımına uğrayınca yt-dlp'nin alt süreci de duruyor.
- Düzeltme: zamanlayıcı, pencere açıkken kapatılınca zamanlanmış indirmeleri durdurup yeniden başlatıyordu.
- Torrent: magnet bilgisi alınırken reddeden eşe anında tekrar sorulmuyor (sonsuz döngü), "have all" iki kez sayılmıyor,
  silinen/temizlenen torrentlerin `.torrent` ve `.state` dosyaları kalmıyor.
- NVIDIA kontrolü FFmpeg sonradan kurulursa da yapılıyor. Kalite değeri sunucuda doğrulanıyor.
- Eklenti: Alt+D ve magnet tıklaması yalnızca gerçek klavye/fare olaylarında çalışıyor (`isTrusted`).
- Derleme: `build-cache` içindeki yt-dlp 3 günden eskiyse yeniden indiriliyor.

### 1.0.6
- **İndirme başına hız sınırı:** sağ tık → **Hız sınırı** (genel ayar, sınırsız, 256 KB/s – 10 MB/s ya da
  özel). `Download.LimitKB`: 0 = genel ayar, -1 = sınırsız. Torrentlerde anında değişir (istek
  kovası, `internal/torrent/extras.go`); yt-dlp/aria2 kısa bir yeniden başlatmayla kaldığı yerden devam
  eder ve kuyruktaki yerini kaybetmez. Genel sınır değişince ona uyan indirmeler de hemen güncellenir.
  İzlenen torrentler (`Stream`) genel sınırdan etkilenmez.
- **Torrent hız sınırı:** genel hız sınırı artık torrentlerde de geçerli (önceden yalnızca yt-dlp/aria2).
- **İzleyici ekle:** torrentlere sağ tık → **İzleyici ekle…**. Adres listesi ya da izleyicili bir magnet
  yapıştırılabilir; "Bilinen genel izleyicileri ekle" tek tıkla 8 açık izleyici ekler. Eklenenler
  torrentle birlikte saklanır (yeniden başlatınca da kullanılır), çalışan indirme hemen sormaya başlar.
  Pencerede her izleyicinin durumu (kaç adres verdi / cevap vermedi) görünür.
- **İstatistikler:** biten indirmelerde indirme süresi, ortalama ve en yüksek hız, birleştirme süresi,
  kaç kez ara verildiği ve toplam geçen süre. Duraklatmalar indirme süresine sayılmaz, torrentlerde
  diskte zaten olan parçalar ortalamayı şişirmez. Listede ortalama hız "Hız" sütununda, süre alt satırda;
  bitiş bildirimi de süreyi ve ortalamayı yazar.

### 1.0.5
- **Torrent:** magnet bağlantıları, .torrent bağlantıları ve bilgisayardaki .torrent dosyaları
  (seç, sürükle-bırak ya da Explorer'da çift tıkla). Dosya seçerek indirme. Hiç paylaşmaz.
- **İzle:** torrentte video varsa "Sadece izle", "İzle ve indir", "Sadece indir". İzlerken
  parçalar oynatılan yerden itibaren gelir; ileri sarınca oranın parçaları öne alınır.
- **Oynatıcı:** programın içinde; MKV, AC-3/DTS ses, HEVC gibi formatlar FFmpeg ile anında
  çevrilir. Ses dili ve altyazı seçimi, tam ekran, klavye (Boşluk, ←/→ 5 sn, Shift+←/→ 30 sn,
  ↑/↓ ses, F, M). "Harici oynatıcı" ile VLC/PotPlayer/MPC'de açılır. Tamamlanan videolar da
  ayrıntı panelindeki **Oynat** ile izlenebilir.
- Eklenti magnet tıklamalarını ve .torrent indirmelerini programa yollar (Tercihler > Genel >
  "Magnet ve .torrent dosyalarını Hızlı İndir açsın").
- İzlenen bir video açıkken "Bitince" geri sayımı başlamaz.

### 1.0.4
- Düzeltme: tepsiden açınca bazen beyaz kalan pencere (yukarıdaki "Beyaz pencere koruması").
- Güvenlik: durum değiştiren uçlar yalnızca POST; eklenti anahtarı; yabancı eklentiler komut gönderemez.
- Eklenti: indirme düğmesi yazısız, sadece ikon; videonun üst ortasında; sürüklenebilir ve yeri site
  bazında hatırlanır (popup'tan "Düğme konumunu sıfırla"); fare videonun üstündeyken **Alt+D**;
  renkleri programın temasından gelir. Eklenti sürümü artık her zaman programla aynı.
- Yeni: Görünüm sekmesi (8 hazır palet + kendi rengin, Koyu/Açık), Zamanlayıcı, Bitince (uyku/kapat),
  panodan bağlantı yakalama, altyazı indirme (Türkçe/İngilizce; dil listesi Genel'den değişir),
  Hakkında'da yapımcı bilgisi.
- yt-dlp güncellenirken yeni indirme başlamaz, güncelleme bitince kuyruk devam eder.
- Arayüz ayar kaydederken programın kendi tuttuğu bilgileri artık sıfırlamıyor.
- Hız: liste artık her güncellemede baştan çizilmiyor, sadece değişen satırlar yenileniyor
  (400 indirmelik listede güncelleme başına ~89 ms → ~1,6 ms). Ayrıntı panelindeki küçük resim
  her ilerlemede yeniden yüklenmiyor. İlerleme satırı başına regex derlemesi kaldırıldı;
  `downloads.json` yalnızca önemli değişikliklerde hemen, ilerleme için 10 sn'de bir yazılıyor,
  tamamlananların günlükleri saklanmıyor.
- Dosya adları: Windows'un yasak adları (CON, NUL, COM1…) düzeltiliyor, uzun adlarda uzantı korunuyor.
- yt-dlp'den gelen altyazı hatasında (YouTube sık sık 429 veriyor) video altyazısız yeniden deneniyor.

## Sık yapılacak değişiklikler

- **Yeni sürüm çıkarmak:** `internal/core/types.go` içinde `AppVersion`'ı artır, `build.bat`.
  Eklentinin `manifest.json` sürümü kurulumda otomatik olarak aynı yapılır. Kurulum, eski sürümün üstüne
  "Güncelle" olarak kurar; ayarlar ve liste korunur.
- **Renk / tema:** `ui/app.css` en üstteki `:root` (koyu) ve `html.light` (açık) değişkenleri
  varsayılan (Okyanus) görünümdür. Yeni palet eklemek için `internal/core/theme.go` → `Palettes`
  listesine bir satır ekle; arayüz ve eklenti otomatik alır.
- **Yeni ayar eklemek:** `types.go` → `Settings` struct'ına alan + `DefaultSettings`; `ui/app.js` →
  `openPrefs` içinde ilgili sekmeye `opt(...)` satırı. `sw('alanAdi')` anahtar ekler, otomatik kaydedilir.
- **yt-dlp seçeneklerini değiştirmek:** `runner.go` → `ytdlpArgs`. (Örn. altyazı: `--write-subs`.)
- **Yeni tarayıcı eklemek:** `internal/win/browsers.go` → `browserDefs` listesi; renk/harf için
  `ui/app.js` → `BROWSER_STYLE`.
- **Eklentinin otomatik kurulumu:** `internal/win/extauto.ps1` (tarayıcıda hangi düğmelere basılacağı; yeni bir
  tarayıcı dili ya da sayfa düzeni için ad kalıpları `FindLoad` / `FindDev` içinde).
- **Eklentideki düğme:** `extension/content.js` (stil, boyut, varsayılan konum: `spot()`). Değiştirdikten sonra
  tarayıcının eklentiler sayfasında Hızlı İndir'in **yenile** (↻) simgesine bas.

## third_party içindeki değişiklikler

- `go-webview2/webview.go`: pencere kapanırken tepsiye küçültmek için `CloseHandler`, gizli
  başlatma için `WindowOptions.Hidden`, `ExtraWndProc` kancası; durum çubuğu ve yakınlaştırma kapalı.
- `rsrc/rsrc/rsrc.go`: sürüm bilgisini (`ExtraResources`) exe'ye gömebilmek için küçük ek.
- `sys/`: golang.org/x/sys'in yalnızca kullanılan Windows paketleri.

## Notlar

- exe'ler imzasız olduğu için Windows SmartScreen ilk açılışta uyarır ("Ek bilgi → Yine de çalıştır").
- Linux/macOS'ta derlemek için `./build.sh` (aynı çıktıyı üretir).
- DRM korumalı platformlar (Netflix, Disney+, Prime…) desteklenmez.
