package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Languages outside the web interface: notifications, the tray menu, message boxes and the
// installer. English is the source; the English text itself is the key. The interface has its
// own list (ui/).

// SystemLang returns the language of the computer: "tr" or "en". The Windows programs set it to
// the display language of Windows.
var SystemLang = func() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.ToLower(os.Getenv(k)); v != "" {
			if strings.HasPrefix(v, "tr") {
				return "tr"
			}
			return "en"
		}
	}
	return "en"
}

// Lang is the language to use with these settings: "tr" or "en".
func Lang(s Settings) string {
	switch s.Language {
	case "tr", "en":
		return s.Language
	}
	return SystemLang()
}

// SavedLang is the language of the settings saved in dataDir, for programs that run without a
// Manager (the installer, the uninstaller).
func SavedLang(dataDir string) string {
	var s Settings
	if b, err := os.ReadFile(filepath.Join(dataDir, "settings.json")); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return Lang(s)
}

// Tr translates an English text. With args the text is a fmt format. A text without a
// translation stays English.
func Tr(lang, en string, args ...any) string {
	if lang == "tr" {
		if t, ok := trTexts[en]; ok {
			en = t
		}
	}
	if len(args) == 0 {
		return en
	}
	return fmt.Sprintf(en, args...)
}

var trTexts = map[string]string{
	// tray
	"Open PDM":                    "PDM'yi aç",
	"New download…":               "Yeni indirme…",
	"Pause all":                   "Tümünü duraklat",
	"Resume all":                  "Tümüne devam et",
	"Check for updates":           "Güncellemeleri denetle",
	"Exit":                        "Çıkış",
	"under 1 s":                   "1 sn'den az",
	"%d s":                        "%d sn",
	"%d min":                      "%d dk",
	"%d min %d s":                 "%d dk %d sn",
	"%d h %d min":                 "%d sa %d dk",
	"avg %s":                      "ort. %s",
	"PDM — %d downloading · %s/s": "PDM — %d indirme sürüyor · %s/sn",

	// notifications
	"Download complete":  "İndirme tamamlandı",
	"Download started":   "İndirme başladı",
	"Download failed":    "İndirme başarısız oldu",
	"Downloads finished": "İndirmeler bitti",
	"The computer will go to sleep in 60 seconds. Open the app to cancel.": "Bilgisayar 60 saniye içinde uyku moduna geçecek. İptal etmek için uygulamayı açın.",
	"The computer will shut down in 60 seconds. Open the app to cancel.":   "Bilgisayar 60 saniye içinde kapanacak. İptal etmek için uygulamayı açın.",
	"PDM %s is ready":                          "PDM %s hazır",
	"PDM %s is available":                      "PDM %s yayınlandı",
	"Open PDM and click “Restart and update”.": "PDM'yi açıp “Yeniden başlat ve güncelle” düğmesine tıklayın.",
	"Open PDM and click “Restart and update”. Your downloads continue after the update.": "PDM'yi açıp “Yeniden başlat ve güncelle” düğmesine tıklayın. İndirmeleriniz güncellemeden sonra devam eder.",
	"It is being downloaded in the background. You will be told when it is ready.":       "Arka planda indiriliyor. Hazır olduğunda size haber verilecek.",
	"Open PDM → Preferences → About to see it.":                                          "Görmek için PDM → Tercihler → Hakkında bölümünü açın.",
	"Could not check for updates":                                                        "Güncellemeler denetlenemedi",
	"PDM is up to date":                                                                  "PDM güncel",
	"You have the latest version (%s).":                                                  "En son sürümü kullanıyorsunuz (%s).",
	"Download this link?":                                                                "Bu bağlantı indirilsin mi?",
	"%s\nClick this notification to download it.":                                        "%s\nİndirmek için bu bildirime tıklayın.",
	"PDM is running in the background":                                                   "PDM arka planda çalışıyor",
	"Your downloads continue. Click the icon next to the clock to open it.":              "İndirmeleriniz devam ediyor. Açmak için saatin yanındaki simgeye tıklayın.",
	"yt-dlp updated: %s":                                                                 "yt-dlp güncellendi: %s",

	// message boxes and folder pickers
	"Select the download folder":    "İndirme klasörünü seçin",
	"Select folder":                 "Klasör seç",
	"could not get the folder path": "klasörün yolu alınamadı",
	"The app could not start: no local port could be opened.\n\n%s":                                                    "Uygulama başlatılamadı: yerel bağlantı noktası açılamadı.\n\n%s",
	"The interface could not be opened. Microsoft Edge WebView2 may be missing or damaged.\n\nOpen the download page?": "Arayüz açılamadı. Microsoft Edge WebView2 eksik veya bozuk olabilir.\n\nİndirme sayfası açılsın mı?",
	"Uninstall PDM": "PDM'yi kaldır",
	"Remove Personal Download Manager from this computer?\n\nYour downloaded files are not deleted.":                                           "Personal Download Manager bu bilgisayardan kaldırılsın mı?\n\nİndirdiğiniz dosyalar silinmez.",
	"Personal Download Manager has been removed.\n\nYou can also remove the browser extension from your browser's extensions page.":            "Personal Download Manager kaldırıldı.\n\nTarayıcı eklentisini de tarayıcınızın eklentiler sayfasından kaldırabilirsiniz.",
	"This copy of PDM was not installed with PDM Setup (a development build?), so it cannot update itself. Run the new PDM-Setup.exe instead.": "Bu PDM kopyası PDM Kurulumu ile kurulmamış (geliştirme sürümü olabilir), bu yüzden kendini güncelleyemez. Bunun yerine yeni PDM-Setup.exe dosyasını çalıştırın.",
	"the installer could not be started: %v": "kurulum programı başlatılamadı: %v",
	"No VLC, PotPlayer or MPC was found on this computer. You can install VLC (free, plays everything) from videolan.org.": "Bu bilgisayarda VLC, PotPlayer veya MPC bulunamadı. VLC'yi (ücretsizdir, her şeyi oynatır) videolan.org adresinden kurabilirsiniz.",

	// installing the browser extension
	"Opening %s…":                               "%s açılıyor…",
	"Waiting for the extensions page…":          "Eklentiler sayfası bekleniyor…",
	"Turning on Developer mode…":                "Geliştirici modu açılıyor…",
	"Loading the unpacked extension…":           "Paketlenmemiş eklenti yükleniyor…",
	"Selecting the extension folder…":           "Eklenti klasörü seçiliyor…",
	"%s was not found":                          "%s bulunamadı",
	"%s could not be opened: %s":                "%s açılamadı: %s",
	"This browser is not supported":             "Bu tarayıcı desteklenmiyor",
	"The browser window did not open":           "Tarayıcı penceresi açılmadı",
	"The browser window was closed":             "Tarayıcı penceresi kapatıldı",
	"The browser extensions page was not found": "Tarayıcının eklentiler sayfası bulunamadı",
	"The Load unpacked button was not found":    "“Paketlenmemiş öğe yükle” düğmesi bulunamadı",
	"Developer mode could not be switched on":   "Geliştirici modu açılamadı",
	"Developer mode cannot be switched on: it is locked by your organization or by parental controls": "Geliştirici modu açılamıyor: kuruluşunuz veya ebeveyn denetimleri tarafından kilitlenmiş",
	"The folder picker did not open":                                                    "Klasör seçme penceresi açılmadı",
	"The folder picker did not close":                                                   "Klasör seçme penceresi kapanmadı",
	"The folder box was not found":                                                      "Klasör kutusu bulunamadı",
	"Could not type the folder":                                                         "Klasör yazılamadı",
	"timed out":                                                                         "zaman aşımına uğradı",
	"PowerShell could not be started: %s":                                               "PowerShell başlatılamadı: %s",
	"the automation did not work: %s":                                                   "otomatik kurulum çalışmadı: %s",
	"the automation stopped halfway":                                                    "otomatik kurulum yarıda kaldı",
	"the extension files are not ready":                                                 "eklenti dosyaları hazır değil",
	"the extension cannot be installed automatically in this browser":                   "eklenti bu tarayıcıya otomatik olarak kurulamaz",
	"The mouse button was released too early. Hold it down while you drag.":             "Fare düğmesi çok erken bırakıldı. Sürüklerken düğmeyi basılı tutun.",
	"The folder could not be dragged; please try again.":                                "Klasör sürüklenemedi; lütfen yeniden deneyin.",
	"The extension is installed from Mozilla's add-on site once it is published there.": "Eklenti, Mozilla'nın eklenti sitesinde yayınlandığında oradan kurulacak.",
	"The extension is installed from Mozilla's add-on site.":                            "Eklenti, Mozilla'nın eklenti sitesinden kurulur.",

	// setup
	"PDM Setup":    "PDM Kurulumu",
	"Updating PDM": "PDM güncelleniyor",
	"Setup needs Microsoft Edge WebView2 (built into Windows 11 and usually installed on Windows 10).\n\nOpen its download page? Run this setup again after installing it.": "Kurulum için Microsoft Edge WebView2 gerekiyor (Windows 11'de yerleşiktir, Windows 10'da da genellikle kuruludur).\n\nİndirme sayfası açılsın mı? WebView2'yi kurduktan sonra bu kurulumu yeniden çalıştırın.",
	"The setup window could not be opened (WebView2 error).":    "Kurulum penceresi açılamadı (WebView2 hatası).",
	"Setup is still running. Close it anyway?":                  "Kurulum hâlâ sürüyor. Yine de kapatılsın mı?",
	"Select the install folder":                                 "Kurulum klasörünü seçin",
	"Preparing…":                                                "Hazırlanıyor…",
	"Closing the running app":                                   "Çalışan uygulama kapatılıyor",
	"Waiting for PDM to close…":                                 "PDM'nin kapanması bekleniyor…",
	"App closed":                                                "Uygulama kapatıldı",
	"Copying files":                                             "Dosyalar kopyalanıyor",
	"could not create the folder: %v":                           "klasör oluşturulamadı: %v",
	"could not write %s: %v":                                    "%s yazılamadı: %v",
	"Copying: %s":                                               "Kopyalanıyor: %s",
	"Files copied":                                              "Dosyalar kopyalandı",
	"Creating shortcuts and registry entries":                   "Kısayollar ve kayıt defteri girdileri oluşturuluyor",
	"Creating shortcuts…":                                       "Kısayollar oluşturuluyor…",
	"Download videos and files fast":                            "Videoları ve dosyaları hızla indirin",
	"Shortcuts and registry entries ready":                      "Kısayollar ve kayıt defteri girdileri hazır",
	"%s downloading":                                            "%s indiriliyor",
	"%s could not be downloaded (the app will try again later)": "%s indirilemedi (uygulama daha sonra yeniden dener)",
	"Some components could not be downloaded. PDM will try again automatically.": "Bazı bileşenler indirilemedi. PDM otomatik olarak yeniden dener.",
	"Downloading…": "İndiriliyor…",
	"Installing…":  "Kuruluyor…",
	"Torrent file": "Torrent dosyası",
	"%s installed": "%s kuruldu",
	"Done":         "Bitti",
}
