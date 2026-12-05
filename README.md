<p align="center">
  <img src="docs/img/logo-128.png" width="96" alt="Hızlı İndir logosu">
</p>

<h1 align="center">Hızlı İndir</h1>

<p align="center">
  <b>Windows için ücretsiz, açık kaynak video ve dosya indirme yöneticisi.</b><br>
  Tarayıcıdaki videoyu tek tıkla indir, büyük dosyaları çok bağlantıyla hızlandır, torrentleri paylaşmadan indir.
</p>

<p align="center">
  <a href="https://github.com/mehmetonurlu/hizli-indir/releases/latest/download/HizliIndir-Kurulum.exe"><b>⬇ Hızlı İndir'i indir (Windows 10/11, 64-bit)</b></a>
  &nbsp;·&nbsp;
  <a href="https://mehmetonurlu.github.io/hizli-indir/">Web sitesi</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/mehmetonurlu/hizli-indir/releases">Tüm sürümler</a>
</p>

<p align="center">
  <img src="docs/img/main.png" alt="Hızlı İndir ana ekranı: indirme listesi, hız grafiği ve ayrıntı paneli">
</p>

## Neler yapar?

- **Videoların üstünde İndir düğmesi.** Tarayıcı eklentisi (Chrome, Edge, Brave, Opera, Vivaldi) videoların üstüne küçük bir düğme koyar; tıkla, kaliteyi seç, iner. Fare videonun üstündeyken **Alt+D** de olur.
- **1000'den fazla site.** YouTube, Instagram, X, SoundCloud ve daha fazlası ([yt-dlp](https://github.com/yt-dlp/yt-dlp) sayesinde). 4K'ya kadar video, MP3 olarak ses, Türkçe/İngilizce altyazı.
- **Çok bağlantılı hızlandırma.** Büyük dosyalar parçalara bölünüp aynı anda iner ([aria2](https://github.com/aria2/aria2)). Duraklat, kaldığı yerden devam et.
- **Tarayıcı indirmelerini yakalar.** Tarayıcıda bir dosya inmeye başlayınca Hızlı İndir devralır, kaydetme penceresi hiç açılmaz.
- **Torrent, ama sadece indirir.** Magnet ve .torrent desteği. Hiç kimseye tek bayt yüklemez (seed etmez).
- **İndirmeden izle.** Torrentte video varsa "Sadece izle", "İzle ve indir" ya da "Sadece indir". Dahili oynatıcı MKV, HEVC, AC-3/DTS gibi formatları anında çevirir; ses dili ve altyazı seçilebilir.
- **Zamanlayıcı ve "Bitince".** İndirmeleri belli saatlere bırak; hepsi bitince bilgisayarı uyut ya da kapat.
- **Panodan yakalama.** Bir video ya da dosya bağlantısı kopyaladığında "İndireyim mi?" diye sorar.
- **Renk paletleri.** 8 hazır palet, kendi rengin, koyu ve açık tema. Eklentideki düğme de aynı rengi alır.

<p align="center">
  <img src="docs/img/gorunum.png" width="720" alt="Tercihler penceresinde Görünüm sekmesi: renk paletleri ve tema seçimi">
</p>

## Kurulum

1. [**HizliIndir-Kurulum.exe**](https://github.com/mehmetonurlu/hizli-indir/releases/latest/download/HizliIndir-Kurulum.exe) dosyasını indir ve çalıştır.
2. Program imzasız olduğu için Windows SmartScreen uyarı verebilir: **Ek bilgi → Yine de çalıştır**.
3. Program açılınca **Tercihler → Tarayıcı eklentileri → Eklentiyi kur** ile tarayıcı eklentisini kur.

Eski bir sürüm kuruluysa kurulum onu **güncelle** olarak yeniler; ayarların ve indirme listen korunur.

> **Not:** DRM korumalı platformlar (Netflix, Disney+, Prime Video…) desteklenmez. Yalnızca indirme hakkın olan içerikleri indir.

## Kaynaktan derleme

Gereken tek şey [Go](https://go.dev/dl/) 1.23 veya üstü. Bütün Go bağımlılıkları `third_party/` klasöründe, internetsiz derlenir.

```bat
git clone https://github.com/mehmetonurlu/hizli-indir.git
cd hizli-indir
build.bat
```

Çıktı: `dist\HizliIndir-Kurulum.exe`. Klasör yapısı, mimari, arayüzü tarayıcıda geliştirme ve sürüm notları için **[GELISTIRME.md](GELISTIRME.md)**'ye bak.

## Sorun bildirme

Bir hata bulduysan ya da önerin varsa [Issues](https://github.com/mehmetonurlu/hizli-indir/issues) sekmesinden yaz. Hangi sürümü kullandığını (Tercihler → Hakkında) ve indirmeye çalıştığın bağlantının türünü yazarsan daha hızlı çözülür.

## Lisans

Hızlı İndir [MIT lisansı](LICENSE) ile dağıtılır. Kullandığı açık kaynak bileşenler ve lisansları [THIRD_PARTY.md](THIRD_PARTY.md) dosyasında.

---

## English

**Hızlı İndir** ("Fast Download") is a free, open-source download manager for Windows 10/11 (64-bit), similar to IDM. A browser extension adds a download button on top of videos; the app downloads from 1000+ sites via yt-dlp, accelerates large files with multi-connection aria2 downloads, takes over browser downloads, and supports magnet/.torrent links in download-only mode (it never uploads to peers). It has a built-in player that can stream torrent videos while they download, a scheduler, clipboard link detection and colour themes. The interface is in Turkish.

[Download the installer](https://github.com/mehmetonurlu/hizli-indir/releases/latest/download/HizliIndir-Kurulum.exe) · Build from source with Go 1.23+ by running `build.bat` · MIT licensed.

<p align="center"><sub>Mehmet Onurlu tarafından Claude ile yapıldı.</sub></p>
