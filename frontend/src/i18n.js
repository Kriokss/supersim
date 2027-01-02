// All UI text. Keys used by the Go side (steps, errors) live here too.
export const dict = {
  en: {
    navHome: 'Home', navHotspot: 'Hotspot', navLogs: 'Logs',
    navSettings: 'Settings', navAbout: 'About',

    themeLight: 'Switch to light theme', themeDark: 'Switch to dark theme',
    sideClose: 'Close sidebar', sideOpen: 'Open sidebar',
    statusLabel: 'Status',
    stIdle: 'Not connected', stConnecting: 'Connecting…', stConnected: 'Connected',
    stDisconnecting: 'Disconnecting…',
    heroWait: 'No phone found',
    subIdle: 'Plug in your phone with USB and press Connect.',
    subReady: 'Phone is ready. Press Connect.',
    subConnected: 'USB tunnel is open.',
    subConnectedWifi: 'Wi-Fi tunnel is open.',
    subReadyWifi: 'Press Connect. SuperSIM joins the phone\'s Wi-Fi by itself.',
    subNeedCode: 'Press Share in SuperSIM on the phone and type the 8-digit code here.',
    wifiNone: 'On the phone open SuperSIM, press Share, and connect this PC to the phone\'s Wi-Fi.',
    noPhonesWifi: 'No phone sharing on this Wi-Fi',
    stWifi: 'on Wi-Fi',
    wifiCode: 'Code on the phone',
    stepFind: 'Looking for the phone on Wi-Fi',
    stepJoin: 'Joining the phone\'s Wi-Fi',
    heroWifi: 'Connect over Wi-Fi',
    stepLinkWifi: 'Opening the Wi-Fi link',
    errNoCode: 'Enter the code shown in SuperSIM on the phone.',
    errNoPhoneWifi: 'The phone was not found. Check that Share is on in SuperSIM on the phone and the code is right.',
    errWrongCode: 'Wrong code. Check the code in SuperSIM on the phone.',
    errWifiLink: 'Could not open the Wi-Fi link to the phone.',

    btnConnect: 'Connect', btnDisconnect: 'Disconnect', btnWait: 'Please wait', btnCancel: 'Cancel',

    stepPrepare: 'Preparing tools', stepDevice: 'Looking for the phone', stepPush: 'Sending helper to the phone',
    stepPhone: 'Starting helper on the phone', stepLink: 'Opening the USB link', stepTest: 'Testing the internet',
    stepTun: 'Creating the virtual network card',

    errNoDevice: 'No phone found. Plug it in and turn on USB debugging.',
    errUnauthorized: 'The phone is asking for permission. Unlock it and tap "Allow USB debugging".',
    errNoPermission: 'Linux cannot open the phone over USB. Install the Android udev rules (Ubuntu/Debian: sudo apt install android-sdk-platform-tools-common, Arch: android-udev), then unplug the cable and plug it in again.',
    errNoPkexec: 'pkexec was not found. Install polkit so SuperSIM can create the virtual network card.',
    errAuth: 'The admin password was not entered. SuperSIM needs it to create the virtual network card.',
    errOffline: 'The phone is offline. Unplug it and plug it in again.',
    errAdb: 'adb could not start.', errPrepare: 'Could not unpack the tools.',
    errPush: 'Could not send the helper to the phone.', errPhone: 'The helper did not start on the phone.',
    errForward: 'Could not open the USB port forward.', errLink: 'Could not open the USB link.',
    errTest: 'The phone has no internet. Check mobile data.', errTun: 'Could not create the virtual network card.',
    errUnknown: 'Something went wrong.', lost: 'The link was lost. Your normal internet is back.',

    download: 'Download', upload: 'Upload', device: 'Phone', publicIp: 'Public IP', uptime: 'Uptime',
    totalData: 'Data used', connections: 'Connections', none: '—', anyPhone: 'Any phone',
    phonesFound: 'Phones', noPhones: 'No phone connected',
    stUnauthorized: 'waiting for permission', stOffline: 'offline', stDevice: 'ready', stNoPermission: 'no USB permission',
    hsUnsupported: 'This system cannot turn on a hotspot from SuperSIM.',

    hsTitle: 'Mobile hotspot', hsDesc: 'Share the tunnel with other devices over Wi-Fi, using Windows Mobile hotspot.',
    hsOn: 'Hotspot is on', hsOff: 'Hotspot is off', hsBusy: 'Working…',
    hsStart: 'Turn on', hsStop: 'Turn off', hsName: 'Network name', hsPass: 'Password',
    hsClients: 'Devices joined', hsCustom: 'Custom name and password', hsCustomDesc: 'Leave empty to keep the Windows settings.',
    hsWithTun: 'Turn on with the tunnel', hsWithTunDesc: 'Start the hotspot each time the tunnel connects.',
    hsTip: 'Connect the tunnel first. The hotspot then shares the phone\'s internet.',
    copy: 'Copy', copied: 'Copied', show: 'Show', hide: 'Hide', save: 'Save', saved: 'Saved',

    logsTitle: 'Logs', logsOpen: 'Open folder', logsCopy: 'Copy all', logsEmpty: 'Nothing yet.',

    setTitle: 'Settings', setLang: 'Language', setLangDesc: 'Interface language.',
    setAutostart: 'Start with Windows', setAutostartDesc: 'Open in the tray when you sign in.',
    setAutoConnect: 'Connect when SuperSIM opens', setAutoConnectDesc: 'Connect as soon as a phone is found.',
    setAutoReconnect: 'Reconnect after a drop', setAutoReconnectDesc: 'If the cable comes loose, connect again when the phone is back.',
    setTray: 'Close to tray', setTrayDesc: 'The X button hides the window. Quit from the tray menu.',
    setQuic: 'Block QUIC (UDP 443)', setQuicDesc: 'Faster for most sites. Browsers switch to normal HTTPS.',
    setDevice: 'Phone to use', setDeviceDesc: 'Pick one if you plug in more than one phone.',
    setApplyNext: 'Takes effect on the next connect.',

    abTitle: 'About', abDesc: 'Share your phone\'s mobile data with your Windows PC over USB or Wi-Fi.',
    upCheck: 'Check for updates', upChecking: 'Checking…', upNow: 'Update now', upOpen: 'Open download page',
    upLatest: 'You have the newest version.',
    upFound: 'SuperSIM {v} is available.', upFoundOn: 'SuperSIM {v} is available. The tunnel drops for a moment, then connects again by itself.',
    upLoading: 'Downloading… {p}%', upRestart: 'Restarting SuperSIM…',
    upErrOffline: 'GitHub could not be reached. Check your internet and try again.',
    upErrDamaged: 'The download was damaged, so it was not installed. Try again.',
    upErrWrite: 'The SuperSIM file could not be replaced. Move it to another folder and try again.',
    upErrStart: 'The new version did not start, so this one was kept.',
    upErrFile: 'This update has to be downloaded by hand.',
    abVersion: 'Version', abLicense: 'License', abSource: 'Source code',
    abCredits: 'Built with',

  },
  tr: {
    navHome: 'Ana sayfa', navHotspot: 'Etkin nokta', navLogs: 'Kayıtlar',
    navSettings: 'Ayarlar', navAbout: 'Hakkında',

    themeLight: 'Açık temaya geç', themeDark: 'Koyu temaya geç',
    sideClose: 'Kenar çubuğunu kapat', sideOpen: 'Kenar çubuğunu aç',
    statusLabel: 'Durum',
    stIdle: 'Bağlı değil', stConnecting: 'Bağlanıyor…', stConnected: 'Bağlı',
    stDisconnecting: 'Kesiliyor…',
    heroWait: 'Telefon bulunamadı',
    subIdle: 'Telefonu USB ile tak ve Bağlan\'a bas.',
    subReady: 'Telefon hazır. Bağlan\'a bas.',
    subConnected: 'USB tüneli açık.',
    subConnectedWifi: 'Wi-Fi tüneli açık.',
    subReadyWifi: 'Bağlan\'a bas. SuperSIM telefonun Wi-Fi\'ına kendisi bağlanır.',
    subNeedCode: 'Telefonda SuperSIM\'de Paylaş\'a bas, 8 haneli kodu buraya yaz.',
    wifiNone: 'Telefonda SuperSIM\'i aç, Paylaş\'a bas ve bu bilgisayarı telefonun Wi-Fi\'ına bağla.',
    noPhonesWifi: 'Bu Wi-Fi\'da paylaşan telefon yok',
    stWifi: 'Wi-Fi\'da',
    wifiCode: 'Telefondaki kod',
    stepFind: 'Telefon Wi-Fi\'da aranıyor',
    stepJoin: 'Telefonun Wi-Fi\'ına bağlanılıyor',
    heroWifi: 'Wi-Fi ile bağlan',
    stepLinkWifi: 'Wi-Fi hattı açılıyor',
    errNoCode: 'Telefondaki SuperSIM\'de görünen kodu gir.',
    errNoPhoneWifi: 'Telefon bulunamadı. Telefonda SuperSIM\'de Paylaş açık mı ve kod doğru mu, kontrol et.',
    errWrongCode: 'Kod yanlış. Telefondaki SuperSIM\'de görünen kodu kontrol et.',
    errWifiLink: 'Telefonla Wi-Fi hattı açılamadı.',

    btnConnect: 'Bağlan', btnDisconnect: 'Kes', btnWait: 'Bekle', btnCancel: 'İptal',

    stepPrepare: 'Araçlar hazırlanıyor', stepDevice: 'Telefon aranıyor', stepPush: 'Yardımcı telefona gönderiliyor',
    stepPhone: 'Telefonda yardımcı başlıyor', stepLink: 'USB hattı açılıyor', stepTest: 'İnternet deneniyor',
    stepTun: 'Sanal ağ kartı kuruluyor',

    errNoDevice: 'Telefon bulunamadı. Tak ve USB hata ayıklamayı aç.',
    errUnauthorized: 'Telefon izin istiyor. Kilidi aç ve "USB hata ayıklamaya izin ver"e dokun.',
    errNoPermission: 'Linux telefona USB üzerinden erişemiyor. Android udev kurallarını kur (Ubuntu/Debian: sudo apt install android-sdk-platform-tools-common, Arch: android-udev), sonra kabloyu çıkarıp yeniden tak.',
    errNoPkexec: 'pkexec bulunamadı. SuperSIM\'in sanal ağ kartını kurabilmesi için polkit paketini kur.',
    errAuth: 'Yönetici şifresi girilmedi. SuperSIM sanal ağ kartını kurmak için bu şifreye ihtiyaç duyar.',
    errOffline: 'Telefon çevrim dışı. Çıkarıp yeniden tak.',
    errAdb: 'adb başlatılamadı.', errPrepare: 'Araçlar açılamadı.',
    errPush: 'Yardımcı telefona gönderilemedi.', errPhone: 'Yardımcı telefonda başlamadı.',
    errForward: 'USB port yönlendirme açılamadı.', errLink: 'USB hattı açılamadı.',
    errTest: 'Telefonda internet yok. Mobil veriyi kontrol et.', errTun: 'Sanal ağ kartı kurulamadı.',
    errUnknown: 'Bir şeyler ters gitti.', lost: 'Bağlantı koptu. Normal internet geri geldi.',

    download: 'İndirme', upload: 'Yükleme', device: 'Telefon', publicIp: 'Genel IP', uptime: 'Süre',
    totalData: 'Kullanılan veri', connections: 'Bağlantılar', none: '—', anyPhone: 'Herhangi bir telefon',
    phonesFound: 'Telefonlar', noPhones: 'Bağlı telefon yok',
    stUnauthorized: 'izin bekliyor', stOffline: 'çevrim dışı', stDevice: 'hazır', stNoPermission: 'USB izni yok',
    hsUnsupported: 'Bu sistemde etkin nokta SuperSIM\'den açılamıyor.',

    hsTitle: 'Mobil etkin nokta', hsDesc: 'Tüneli Wi-Fi ile başka cihazlarla paylaş. Windows Mobil etkin nokta kullanılır.',
    hsOn: 'Etkin nokta açık', hsOff: 'Etkin nokta kapalı', hsBusy: 'Çalışıyor…',
    hsStart: 'Aç', hsStop: 'Kapat', hsName: 'Ağ adı', hsPass: 'Şifre',
    hsClients: 'Bağlı cihaz', hsCustom: 'Özel ad ve şifre', hsCustomDesc: 'Boş bırakırsan Windows ayarı kalır.',
    hsWithTun: 'Tünelle birlikte aç', hsWithTunDesc: 'Tünel her bağlandığında etkin noktayı aç.',
    hsTip: 'Önce tüneli bağla. Sonra etkin nokta telefonun internetini paylaşır.',
    copy: 'Kopyala', copied: 'Kopyalandı', show: 'Göster', hide: 'Gizle', save: 'Kaydet', saved: 'Kaydedildi',

    logsTitle: 'Kayıtlar', logsOpen: 'Klasörü aç', logsCopy: 'Hepsini kopyala', logsEmpty: 'Henüz bir şey yok.',

    setTitle: 'Ayarlar', setLang: 'Dil', setLangDesc: 'Arayüz dili.',
    setAutostart: 'Windows ile başlat', setAutostartDesc: 'Oturum açınca tepside açılır.',
    setAutoConnect: 'SuperSIM açılınca bağlan', setAutoConnectDesc: 'Telefon bulunur bulunmaz bağlan.',
    setAutoReconnect: 'Kopunca yeniden bağlan', setAutoReconnectDesc: 'Kablo gevşerse telefon geri gelince yeniden bağlan.',
    setTray: 'Tepsiye küçült', setTrayDesc: 'X düğmesi pencereyi gizler. Çıkış tepsi menüsünden.',
    setQuic: 'QUIC engelle (UDP 443)', setQuicDesc: 'Çoğu sitede daha hızlı. Tarayıcı normal HTTPS\'e geçer.',
    setDevice: 'Kullanılacak telefon', setDeviceDesc: 'Birden çok telefon takarsan birini seç.',
    setApplyNext: 'Sonraki bağlantıda geçerli olur.',

    abTitle: 'Hakkında', abDesc: 'Telefonun mobil verisini USB veya Wi-Fi ile Windows bilgisayarla paylaş.',
    upCheck: 'Güncellemeleri denetle', upChecking: 'Denetleniyor…', upNow: 'Şimdi güncelle', upOpen: 'İndirme sayfasını aç',
    upLatest: 'En yeni sürümü kullanıyorsun.',
    upFound: 'SuperSIM {v} çıktı.', upFoundOn: 'SuperSIM {v} çıktı. Tünel kısa süre kesilir, sonra kendiliğinden yeniden bağlanır.',
    upLoading: 'İndiriliyor… %{p}', upRestart: 'SuperSIM yeniden başlatılıyor…',
    upErrOffline: 'GitHub\'a ulaşılamadı. İnternetini kontrol edip tekrar dene.',
    upErrDamaged: 'İndirilen dosya bozuktu, bu yüzden kurulmadı. Tekrar dene.',
    upErrWrite: 'SuperSIM dosyası değiştirilemedi. Başka bir klasöre taşıyıp tekrar dene.',
    upErrStart: 'Yeni sürüm açılmadı, bu yüzden bu sürüm korundu.',
    upErrFile: 'Bu güncelleme elle indirilmeli.',
    abVersion: 'Sürüm', abLicense: 'Lisans', abSource: 'Kaynak kod',
    abCredits: 'Kullanılanlar',

  },
};

// What reads differently on Linux.
const linux = {
  en: {
    hsDesc: 'Share the tunnel with other devices over Wi-Fi, using NetworkManager.',
    hsCustomDesc: 'Leave empty to keep the last ones.',
    hsUfw: 'The ufw firewall is on. If devices cannot join, see "Hotspot and ufw" in the README.',
    hsWifiMode: 'This Wi-Fi card cannot run a hotspot while it is joined to the phone. Use USB mode.',
    hsWifiWait: 'The hotspot can be on once the phone is connected.',
    hsChannel: 'No hotspot is allowed on the Wi-Fi channel the phone uses now. Stop and start Share on the phone, or use USB mode.',
    hsUnsupported: 'The hotspot needs NetworkManager and dnsmasq. Install both, then open this page again.',
    setAutostart: 'Start at sign-in',
    abDesc: 'Share your phone\'s mobile data with your Linux PC over USB or Wi-Fi.',
    upErrWrite: 'The update was not installed. Logs shows the reason.',
  },
  tr: {
    hsDesc: 'Tüneli Wi-Fi ile başka cihazlarla paylaş. NetworkManager kullanılır.',
    hsCustomDesc: 'Boş bırakırsan son ayar kalır.',
    hsUfw: 'ufw güvenlik duvarı açık. Cihazlar bağlanamazsa README\'deki "Hotspot and ufw" bölümüne bak.',
    hsWifiMode: 'Bu Wi-Fi kartı telefona bağlıyken etkin nokta açamaz. USB modunu kullan.',
    hsWifiWait: 'Telefon bağlanınca etkin nokta açılabilir.',
    hsChannel: 'Telefonun şu an kullandığı Wi-Fi kanalında etkin noktaya izin yok. Telefonda Paylaş\'ı kapatıp aç veya USB modunu kullan.',
    hsUnsupported: 'Etkin nokta için NetworkManager ve dnsmasq gerekir. İkisini de kur, sonra bu sayfayı yeniden aç.',
    setAutostart: 'Oturum açınca başlat',
    abDesc: 'Telefonun mobil verisini USB veya Wi-Fi ile Linux bilgisayarla paylaş.',
    upErrWrite: 'Güncelleme kurulmadı. Nedeni Kayıtlar sayfasında yazar.',
  },
};
export function setOS(os) { if (os === 'linux') for (const l in linux) Object.assign(dict[l], linux[l]); }

let lang = 'en';
export function setLang(l) { lang = dict[l] ? l : 'en'; document.documentElement.lang = lang; }
export function getLang() { return lang; }
export function t(key) { return (dict[lang] && dict[lang][key]) ?? dict.en[key] ?? key; }
export function apply(root = document) {
  root.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  root.querySelectorAll('[data-i18n-title]').forEach(el => { el.title = t(el.dataset.i18nTitle); });
  root.querySelectorAll('[data-i18n-ph]').forEach(el => { el.placeholder = t(el.dataset.i18nPh); });
}
