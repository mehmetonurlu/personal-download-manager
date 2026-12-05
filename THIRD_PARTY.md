# Üçüncü taraf bileşenler / Third-party components

Hızlı İndir'in kendi kodu [MIT](LICENSE) lisanslıdır. Aşağıdaki bileşenler kendi lisanslarıyla gelir.

## Kaynak koduyla birlikte gelen Go kütüphaneleri (`third_party/`)

| Bileşen | Lisans | Kaynak | Not |
|---|---|---|---|
| go-webview2 | MIT | <https://github.com/jchv/go-webview2> | Küçük değişikliklerle (bkz. GELISTIRME.md) |
| go-winloader | ISC | <https://github.com/jchv/go-winloader> | |
| rsrc | MIT | <https://github.com/akavel/rsrc> | Sürüm bilgisi gömmek için küçük ek |
| golang.org/x/sys | BSD-3-Clause | <https://go.googlesource.com/sys> | Yalnızca kullanılan Windows paketleri |

Her birinin tam lisans metni kendi klasöründe (`LICENSE`, `LICENSE.md`, `LICENSE.txt`).

## Programın kullandığı harici araçlar

Bu araçlar ayrı programlar olarak çalıştırılır; Hızlı İndir'in koduna karışmaz. Kurulum dosyası yt-dlp ve aria2'yi içinde taşır, FFmpeg ve Deno ilk açılışta resmi adreslerinden indirilir.

| Araç | Lisans | Kaynak kodu |
|---|---|---|
| yt-dlp | Unlicense | <https://github.com/yt-dlp/yt-dlp> |
| aria2 1.37.0 | GPL-2.0-or-later | <https://github.com/aria2/aria2/releases/tag/release-1.37.0> |
| FFmpeg (yt-dlp/FFmpeg-Builds, GPL derlemesi) | GPL-3.0 | <https://github.com/yt-dlp/FFmpeg-Builds> · <https://ffmpeg.org/download.html> |
| Deno | MIT | <https://github.com/denoland/deno> |
| Microsoft Edge WebView2 Runtime | Microsoft yazılım lisansı | Windows 10/11 ile birlikte gelir |

aria2 ve FFmpeg GPL lisanslıdır: kurulumdaki/indirilen ikili dosyaların kaynak kodu yukarıdaki adreslerden alınabilir.
