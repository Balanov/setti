// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "strings"

// Kind — тип значения реестра, которым управляет контрол.
type Kind uint8

const (
	KindKeyExists Kind = iota // состояние — существование ключа
	KindDword                 // REG_DWORD
	KindString                // REG_SZ
)

// Notify — какое сообщение отправить системе после записи.
type Notify uint8

const (
	NotifyNone Notify = iota
	NotifyTheme
	NotifyAnimation
	NotifyShell
)

// Page — встроенная страница «Параметров».
type Page struct {
	URI      string
	Name     Text
	Keywords string
	Category Text
}

// Option — вариант значения контрола.
type Option struct {
	Label Text
	Num   uint64
	Str   string
}

// Control — нативный переключатель настройки (только HKCU).
type Control struct {
	ID       string
	Name     Text
	Category Text
	Keywords string
	Key      string // путь относительно HKCU
	Value    string // имя значения; пусто — значение по умолчанию
	Kind     Kind
	Options  []Option
	Default  int // индекс варианта, когда значение отсутствует; -1 — неизвестно
	Notify   Notify
	Effect   Text // когда изменение вступает в силу
}

// pagesTSV — официальный список URI Microsoft Learn, по одной странице на строку:
// uri<TAB>en<TAB>ru<TAB>keywords
const pagesTSV = `
ms-settings:workplace	Access work or school	Доступ к работе или школе	работа школа домен
ms-settings:emailandaccounts	Email & app accounts	Электронная почта и учётные записи приложений	почта аккаунты
ms-settings:otherusers	Family & other people	Семья и другие пользователи	пользователи гость
ms-settings:provisioning	Provisioning	Подготовка
ms-settings:workplace-provisioning	Provisioning	Подготовка (работа или школа)	работа школа домен
ms-settings:workplace-repairtoken	Repair token	Токен восстановления
ms-settings:assignedaccess	Set up a kiosk	Настроить киоск	киоск
ms-settings:signinoptions	Sign-in options	Параметры входа	вход пароль пин pin
ms-settings:signinoptions-dynamiclock	Dynamic lock	Динамическая блокировка	блокировка
ms-settings:sync	Sync your settings	Синхронизация параметров	синхронизация
ms-settings:windowsanywhere	Windows Anywhere	Windows Anywhere
ms-settings:signinoptions-launchfaceenrollment	Windows Hello setup (face)	Настройка Windows Hello (лицо)	лицо face
ms-settings:signinoptions-launchfingerprintenrollment	Fingerprint enrollment	Регистрация отпечатка пальца	отпечаток палец
ms-settings:signinoptions-launchpinenrollment	PIN enrollment	Создание ПИН-кода	пин pin
ms-settings:signinoptions-launchsecuritykeyenrollment	Security key enrollment	Регистрация ключа безопасности	ключ безопасности
ms-settings:yourinfo	Your info	Ваши данные	профиль имя
ms-settings:appsfeatures	Apps & Features	Приложения и возможности	программы установка удаление
ms-settings:appsfeatures-app	App features	Возможности приложения
ms-settings:appsforwebsites	Apps for websites	Приложения для веб-сайтов
ms-settings:defaultapps	Default apps	Приложения по умолчанию	по умолчанию браузер
ms-settings:defaultbrowsersettings	Default browser settings	Параметры браузера по умолчанию	браузер
ms-settings:optionalfeatures	Manage optional features	Дополнительные компоненты	компоненты функции
ms-settings:maps	Offline Maps	Карты (офлайн)	карты
ms-settings:maps-downloadmaps	Download maps	Скачивание карт	карты
ms-settings:startupapps	Startup apps	Приложения автозагрузки	автозагрузка запуск
ms-settings:videoplayback	Video playback	Воспроизведение видео	видео
ms-settings:controlcenter	Control center	Панель управления
ms-settings:autoplay	AutoPlay	Автозапуск	автозапуск
ms-settings:bluetooth	Bluetooth	Bluetooth	блютуз
ms-settings:connecteddevices	Connected Devices	Подключённые устройства	устройства
ms-settings:camera	Camera	Камера	камера вебка
ms-settings:mousetouchpad	Mouse & touchpad	Мышь и сенсорная панель	мышь тачпад курсор
ms-settings:pen	Pen & Windows Ink	Перо и Windows Ink	перо стилус
ms-settings:pen-button	Pen shortcut button	Кнопка пера
ms-settings:printers	Printers & scanners	Принтеры и сканеры	принтер сканер печать
ms-settings:devices-touch	Touch	Сенсорный ввод	сенсор
ms-settings:devices-touchpad	Touchpad	Сенсорная панель	тачпад
ms-settings:devicestyping-hwkbtextsuggestions	Text Suggestions	Предложения текста	подсказки текста
ms-settings:typing	Typing	Ввод текста	клавиатура ввод
ms-settings:usb	USB	USB	юсб
ms-settings:wheel	Wheel	Колесо	колесо прокрутка
ms-settings:mobile-devices	Your phone	Ваш телефон	телефон
ms-settings:mobile-devices-addphone	Add phone	Добавить телефон	телефон
ms-settings:mobile-devices-addphone-direct	Phone Link app	Phone Link (приложение)	телефон
ms-settings:easeofaccess-audio	Audio	Звук (специальные возможности)	звук
ms-settings:easeofaccess-closedcaptioning	Closed captions	Субтитры	субтитры
ms-settings:easeofaccess-colorfilter	Color filters	Цветовые фильтры	фильтр цвета дальтонизм
ms-settings:easeofaccess-colorfilter-adaptivecolorlink	Color filters: adaptive	Цветовые фильтры: адаптивные
ms-settings:easeofaccess-colorfilter-bluelightlink	Color filters: blue light	Цветовые фильтры: синий свет
ms-settings:easeofaccess-display	Display	Экран (специальные возможности)	экран
ms-settings:easeofaccess-eyecontrol	Eye control	Управление глазами	глаза
ms-settings:easeofaccess-hearingaids	Hearing devices	Слуховые аппараты	слух
ms-settings:easeofaccess-highcontrast	High contrast	Высокая контрастность	контрастность
ms-settings:easeofaccess-keyboard	Keyboard	Клавиатура (специальные возможности)	клавиатура
ms-settings:easeofaccess-magnifier	Magnifier	Экранная лупа	лупа увеличение
ms-settings:easeofaccess-mouse	Mouse	Мышь (специальные возможности)	мышь
ms-settings:easeofaccess-mousepointer	Mouse pointer & touch	Указатель мыши и сенсорный ввод	указатель курсор
ms-settings:easeofaccess-narrator	Narrator	Экранный диктор	диктор озвучка
ms-settings:easeofaccess-narrator-isautostartenabled	Narrator auto start	Автозапуск диктора	диктор
ms-settings:easeofaccess-speechrecognition	Speech	Распознавание речи	речь
ms-settings:easeofaccess-cursor	Text cursor	Текстовый курсор	курсор
ms-settings:easeofaccess-visualeffects	Visual Effects	Визуальные эффекты	эффекты анимация
ms-settings:extras	Extras	Дополнительно
ms-settings:family-group	Family Group	Семейная группа	семья
ms-settings:gaming-gamebar	Game bar	Игровая панель	игры
ms-settings:gaming-gamedvr	Game DVR	Записи (Game DVR)	игры запись
ms-settings:gaming-gamemode	Game Mode	Игровой режим	игры режим
ms-settings:gaming-fullscreen	Xbox Mode	Режим Xbox	xbox
ms-settings:quietmomentsgame	Playing a game full screen	Игра в полноэкранном режиме	игры
ms-settings:gaming-trueplay	TruePlay	TruePlay
ms-settings:holographic-audio	Audio and speech	Звук и речь (смешанная реальность)
ms-settings:privacy-holographic-environment	Environment	Окружение
ms-settings:holographic-headset	Headset display	Дисплей гарнитуры	гарнитура
ms-settings:holographic-management	Uninstall	Удаление (смешанная реальность)
ms-settings:holographic-startupandesktop	Startup and desktop	Запуск и рабочий стол
ms-settings:network-status	Network & internet	Сеть и Интернет	сеть интернет
ms-settings:network-advancedsettings	Advanced settings	Дополнительные параметры сети	сеть
ms-settings:network-airplanemode	Airplane mode	Режим полёта	самолёт авиарежим
ms-settings:proximity	Proximity	Бесконтактное подключение
ms-settings:network-cellular	Cellular & SIM	Сотовая связь и SIM	сим симка
ms-settings:network-dialup	Dial-up	Удалённый доступ	модем
ms-settings:network-directaccess	DirectAccess	DirectAccess
ms-settings:network-ethernet	Ethernet	Ethernet	кабель локальная сеть
ms-settings:network-wifisettings	Manage known networks	Управление известными сетями	вайфай
ms-settings:network-mobilehotspot	Mobile hotspot	Мобильная точка доступа	раздача интернет хотспот
ms-settings:network-proxy	Proxy	Прокси-сервер	прокси
ms-settings:network-vpn	VPN	VPN	впн
ms-settings:network-wifi	Wi-Fi	Wi-Fi	вайфай беспроводная сеть
ms-settings:wifi-provisioning	Wi-Fi provisioning	Подготовка Wi-Fi
ms-settings:personalization-background	Background	Фон	обои рабочий стол
ms-settings:personalization-start-places	Choose which folders appear on Start	Папки в меню «Пуск»	пуск папки
ms-settings:personalization-colors	Colors	Цвета	цвет тема оформление
ms-settings:colors	Colors (legacy)	Цвета (устаревшее)	цвет
ms-settings:personalization-textinput-copilot-hardwarekey	Customize Copilot key	Настройка клавиши Copilot	копилот
ms-settings:personalization-lighting	Dynamic Lighting	Динамическое освещение	подсветка rgb
ms-settings:fonts	Fonts	Шрифты	шрифт
ms-settings:personalization-glance	Glance	Быстрый взгляд
ms-settings:lockscreen	Lock screen	Экран блокировки	блокировка заставка
ms-settings:personalization-navbar	Navigation bar	Панель навигации
ms-settings:personalization	Personalization	Персонализация	оформление тема
ms-settings:personalization-start	Start	Пуск	пуск меню
ms-settings:taskbar	Taskbar	Панель задач	панель задач трей
ms-settings:personalization-textinput	Text input	Ввод текста	ввод
ms-settings:personalization-touchkeyboard	Touch Keyboard	Сенсорная клавиатура	клавиатура экранная
ms-settings:themes	Themes	Темы	тема оформление
ms-settings:deviceusage	Device Usage	Использование устройства
ms-settings:privacy-accessoryapps	Accessory apps	Приложения аксессуаров
ms-settings:privacy-accountinfo	Account info	Сведения об учётной записи	аккаунт
ms-settings:privacy-activityhistory	Activity history	Журнал действий	журнал
ms-settings:privacy-advertisingid	Advertising ID	Рекламный идентификатор	реклама
ms-settings:privacy-appdiagnostics	App diagnostics	Диагностика приложений	диагностика
ms-settings:privacy-automaticfiledownloads	Automatic file downloads	Автоматическое скачивание файлов	скачивание
ms-settings:privacy-backgroundapps	Background Apps	Фоновые приложения	фон
ms-settings:privacy-backgroundspatialperception	Background Spatial Perception	Фоновое пространственное восприятие
ms-settings:privacy-calendar	Calendar	Календарь	календарь
ms-settings:privacy-callhistory	Call history	Журнал вызовов	звонки
ms-settings:privacy-webcam	Camera	Камера (конфиденциальность)	камера
ms-settings:privacy-contacts	Contacts	Контакты	контакты
ms-settings:privacy-documents	Documents	Документы	документы
ms-settings:privacy-downloadsfolder	Downloads folder	Папка «Загрузки»	загрузки
ms-settings:privacy-email	Email	Электронная почта	почта
ms-settings:privacy-eyetracker	Eye tracker	Устройство отслеживания взгляда	взгляд
ms-settings:privacy-feedback	Feedback & diagnostics	Отзывы и диагностика	отзывы телеметрия
ms-settings:privacy-broadfilesystemaccess	File system	Файловая система	файлы
ms-settings:privacy	Privacy	Конфиденциальность	приватность
ms-settings:privacy-general	General	Общие (конфиденциальность)	общие
ms-settings:privacy-graphicscaptureprogrammatic	Graphics capture (programmatic)	Захват графики (программный)	захват
ms-settings:privacy-graphicscapturewithoutborder	Graphics capture without border	Захват графики без границы	захват
ms-settings:privacy-speechtyping	Inking & typing	Рукописный ввод и ввод текста	рукописный
ms-settings:privacy-location	Location	Расположение	геолокация местоположение
ms-settings:privacy-messaging	Messaging	Сообщения	сообщения
ms-settings:privacy-microphone	Microphone	Микрофон	микрофон
ms-settings:privacy-motion	Motion	Движение	движение
ms-settings:privacy-musiclibrary	Music Library	Музыкальная библиотека	музыка
ms-settings:privacy-notifications	Notifications	Уведомления (конфиденциальность)	уведомления
ms-settings:privacy-customdevices	Other devices	Другие устройства	устройства
ms-settings:privacy-phonecalls	Phone calls	Телефонные звонки	звонки
ms-settings:privacy-pictures	Pictures	Рисунки	фото картинки
ms-settings:privacy-radios	Radios	Радиомодули	радио
ms-settings:privacy-speech	Speech	Речь	речь
ms-settings:privacy-tasks	Tasks	Задачи	задачи
ms-settings:privacy-videos	Videos	Видео	видео
ms-settings:privacy-voiceactivation	Voice activation	Голосовая активация	голос
ms-settings:search	Search	Поиск	поиск
ms-settings:search-moredetails	Search more details	Подробности поиска	поиск
ms-settings:search-permissions	Search Permissions	Разрешения поиска	поиск разрешения
ms-settings:apps-volume	Volume mixer	Микшер громкости	громкость звук микшер
ms-settings:sound	Sound	Звук	звук аудио динамики
ms-settings:sound-devices	Sound devices	Звуковые устройства	звук устройства
ms-settings:sound-defaultinputproperties	Default microphone	Микрофон по умолчанию	микрофон
ms-settings:sound-defaultoutputproperties	Default audio output	Динамики по умолчанию	динамики
ms-settings:sound-properties	Audio device properties	Свойства звукового устройства	звук
ms-settings:about	About	О системе	версия система о компьютере
ms-settings:display-advanced	Advanced display settings	Дополнительные параметры дисплея	экран монитор частота
ms-settings:batterysaver	Battery Saver	Экономия заряда	батарея энергосбережение
ms-settings:batterysaver-settings	Battery Saver settings	Параметры экономии заряда	батарея
ms-settings:batterysaver-usagedetails	Battery use	Использование батареи	батарея расход
ms-settings:clipboard	Clipboard	Буфер обмена	буфер обмена копирование
ms-settings:savelocations	Default Save Locations	Расположения сохранения по умолчанию	сохранение
ms-settings:display	Display	Дисплей	экран разрешение яркость масштаб монитор
ms-settings:screenrotation	Display orientation	Ориентация дисплея	поворот экрана
ms-settings:quietmomentspresentation	Duplicating my display	Дублирование дисплея	дублирование
ms-settings:quietmomentsscheduled	During these hours	В эти часы
ms-settings:deviceencryption	Encryption	Шифрование устройства	шифрование
ms-settings:energyrecommendations	Energy recommendations	Рекомендации по энергопотреблению	энергия
ms-settings:quiethours	Focus assist	Фокусировка внимания	фокус не беспокоить
ms-settings:display-advancedgraphics	Graphics Settings	Параметры графики	графика видеокарта
ms-settings:display-advancedgraphics-default	Graphics Default Settings	Параметры графики по умолчанию	графика
ms-settings:multitasking	Multitasking	Многозадачность	окна прикрепление
ms-settings:multitasking-sgupdate	Snap settings	Прикрепление окон	прикрепление снап
ms-settings:nightlight	Night light settings	Ночной свет	ночной режим синий свет
ms-settings:project	Projecting to this PC	Проецирование на этот компьютер	проектор
ms-settings:crossdevice	Shared experiences	Общие возможности	общий доступ
ms-settings:tabletmode	Tablet mode	Режим планшета	планшет
ms-settings:notifications	Notifications & actions	Уведомления и действия	уведомления
ms-settings:remotedesktop	Remote Desktop	Удалённый рабочий стол	удалённый доступ rdp
ms-settings:phone	Phone	Телефон	телефон
ms-settings:powersleep	Power & sleep	Питание и спящий режим	питание сон спящий режим
ms-settings:presence	Presence sensing	Обнаружение присутствия	присутствие
ms-settings:storagesense	Storage	Хранилище	диск память хранилище
ms-settings:storagepolicies	Storage Sense	Контроль памяти	очистка диска
ms-settings:storagerecommendations	Storage recommendations	Рекомендации по хранилищу	хранилище
ms-settings:disksandvolumes	Disks & volumes	Диски и тома	диск раздел том
ms-settings:dateandtime	Date & time	Дата и время	дата время часы часовой пояс
ms-settings:regionformatting	Region	Регион	регион формат
ms-settings:keyboard	Language	Язык	язык раскладка
ms-settings:keyboard-advanced	Advanced keyboard settings	Дополнительные параметры клавиатуры	клавиатура раскладка
ms-settings:regionlanguage	Language & region	Язык и регион	язык регион
ms-settings:regionlanguage-jpnime	Japan IME settings	Параметры японского IME	японский
ms-settings:regionlanguage-bpmfime	Bopomofo IME settings	Параметры IME бопомофо
ms-settings:regionlanguage-cangjieime	Cangjie IME settings	Параметры IME чанцзе
ms-settings:regionlanguage-quickime	Quick IME settings	Параметры быстрого IME
ms-settings:regionlanguage-korime	Korean IME settings	Параметры корейского IME	корейский
ms-settings:regionlanguage-chsime-pinyin	Pinyin IME settings	Параметры IME пиньинь	китайский
ms-settings:regionlanguage-chsime-pinyin-domainlexicon	Pinyin domain lexicon	Словарь доменов пиньинь
ms-settings:regionlanguage-chsime-pinyin-keyconfig	Pinyin key config	Конфигурация клавиш пиньинь
ms-settings:regionlanguage-chsime-pinyin-udp	Pinyin user dictionary	Пользовательский словарь пиньинь
ms-settings:regionlanguage-chsime-wubi	Wubi IME settings	Параметры IME уби
ms-settings:regionlanguage-chsime-wubi-udp	Wubi user dictionary	Пользовательский словарь уби
ms-settings:speech	Speech	Речь	речь голос
ms-settings:activation	Activation	Активация	лицензия ключ
ms-settings:backup	Backup	Резервное копирование	резервная копия
ms-settings:delivery-optimization	Delivery Optimization	Оптимизация доставки	обновления
ms-settings:delivery-optimization-activity	Delivery Optimization activity	Действия оптимизации доставки	обновления
ms-settings:delivery-optimization-advanced	Delivery Optimization advanced	Дополнительные параметры оптимизации доставки	обновления
ms-settings:findmydevice	Find My Device	Поиск устройства	найти устройство
ms-settings:developers	For developers	Для разработчиков	разработчик отладка
ms-settings:recovery	Recovery	Восстановление	восстановление сброс
ms-settings:troubleshoot	Troubleshoot	Устранение неполадок	диагностика проблемы
ms-settings:windowsdefender	Windows Security	Безопасность Windows	защитник антивирус безопасность
ms-settings:windowsinsider	Windows Insider Program	Программа предварительной оценки Windows	инсайдер
ms-settings:windowsinsider-optin	Windows Insider opt-in	Присоединение к программе предварительной оценки	инсайдер
ms-settings:windowsupdate	Windows Update	Центр обновления Windows	обновления
ms-settings:windowsupdate-action	Windows Update: restart	Центр обновления: перезагрузка	обновления перезагрузка
ms-settings:windowsupdate-activehours	Active hours	Активные часы	активные часы
ms-settings:windowsupdate-options	Advanced options	Дополнительные параметры обновления	обновления
ms-settings:windowsupdate-optionalupdates	Optional updates	Необязательные обновления	обновления драйверы
ms-settings:windowsupdate-restartoptions	Restart options	Параметры перезапуска	перезапуск
ms-settings:windowsupdate-seekerondemand	Seeker on demand	Поиск обновлений по запросу	обновления
ms-settings:windowsupdate-history	View update history	Журнал обновлений	история обновлений
`

var (
	pages    = loadPages()
	controls = loadControls()
)

func loadPages() []Page {
	out := make([]Page, 0, 256)
	for _, line := range strings.Split(pagesTSV, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 3 {
			continue
		}
		p := Page{URI: f[0], Name: Text{RU: f[2], EN: f[1]}}
		if len(f) > 3 {
			p.Keywords = f[3]
		}
		p.Category = categoryOf(p.URI)
		out = append(out, p)
	}
	return out
}

var (
	catSystem          = Text{"Система", "System"}
	catGaming          = Text{"Игры", "Gaming"}
	catMixedReality    = Text{"Смешанная реальность", "Mixed reality"}
	catNetwork         = Text{"Сеть и Интернет", "Network & Internet"}
	catPrivacy         = Text{"Конфиденциальность", "Privacy & security"}
	catPersonalization = Text{"Персонализация", "Personalization"}
	catAccessibility   = Text{"Специальные возможности", "Accessibility"}
	catDevices         = Text{"Устройства", "Devices"}
	catApps            = Text{"Приложения", "Apps"}
	catSearch          = Text{"Поиск", "Search"}
	catUpdate          = Text{"Обновление и безопасность", "Update & Security"}
	catTime            = Text{"Время и язык", "Time & language"}
	catAccounts        = Text{"Учётные записи", "Accounts"}
	catAbout           = Text{"О системе", "About"}
	catExtras          = Text{"Дополнительно", "Extras"}
	catOther           = Text{"Прочее", "Other"}
)

// categoryOf возвращает категорию страницы по префиксу URI; выигрывает первое совпадение.
func categoryOf(uri string) Text {
	s := strings.TrimPrefix(uri, "ms-settings:")
	for _, r := range categoryRules {
		if strings.HasPrefix(s, r.prefix) {
			return r.name
		}
	}
	return catOther
}

var categoryRules = []struct {
	prefix string
	name   Text
}{
	{"apps-volume", catSystem},
	{"quietmomentsgame", catGaming},
	{"privacy-holographic", catMixedReality},
	{"network", catNetwork},
	{"proximity", catNetwork},
	{"privacy", catPrivacy},
	{"personalization", catPersonalization},
	{"themes", catPersonalization},
	{"taskbar", catPersonalization},
	{"lockscreen", catPersonalization},
	{"fonts", catPersonalization},
	{"colors", catPersonalization},
	{"deviceusage", catPersonalization},
	{"gaming", catGaming},
	{"easeofaccess", catAccessibility},
	{"devices-", catDevices},
	{"devicestyping", catDevices},
	{"bluetooth", catDevices},
	{"connecteddevices", catDevices},
	{"camera", catDevices},
	{"mousetouchpad", catDevices},
	{"pen", catDevices},
	{"printers", catDevices},
	{"usb", catDevices},
	{"wheel", catDevices},
	{"typing", catDevices},
	{"mobile-devices", catDevices},
	{"autoplay", catDevices},
	{"apps", catApps},
	{"defaultapps", catApps},
	{"defaultbrowsersettings", catApps},
	{"optionalfeatures", catApps},
	{"maps", catApps},
	{"startupapps", catApps},
	{"videoplayback", catApps},
	{"controlcenter", catApps},
	{"search", catSearch},
	{"windowsupdate", catUpdate},
	{"delivery-optimization", catUpdate},
	{"activation", catUpdate},
	{"backup", catUpdate},
	{"recovery", catUpdate},
	{"troubleshoot", catUpdate},
	{"windowsdefender", catUpdate},
	{"windowsinsider", catUpdate},
	{"findmydevice", catUpdate},
	{"developers", catUpdate},
	{"dateandtime", catTime},
	{"region", catTime},
	{"keyboard", catTime},
	{"speech", catTime},
	{"yourinfo", catAccounts},
	{"signinoptions", catAccounts},
	{"emailandaccounts", catAccounts},
	{"otherusers", catAccounts},
	{"sync", catAccounts},
	{"workplace", catAccounts},
	{"provisioning", catAccounts},
	{"assignedaccess", catAccounts},
	{"windowsanywhere", catAccounts},
	{"family-group", catAccounts},
	{"holographic", catMixedReality},
	{"display", catSystem},
	{"screenrotation", catSystem},
	{"sound", catSystem},
	{"notifications", catSystem},
	{"powersleep", catSystem},
	{"batterysaver", catSystem},
	{"storage", catSystem},
	{"storagesense", catSystem},
	{"disksandvolumes", catSystem},
	{"savelocations", catSystem},
	{"multitasking", catSystem},
	{"clipboard", catSystem},
	{"project", catSystem},
	{"tabletmode", catSystem},
	{"remotedesktop", catSystem},
	{"phone", catSystem},
	{"presence", catSystem},
	{"nightlight", catSystem},
	{"quiethours", catSystem},
	{"quietmoments", catSystem},
	{"energyrecommendations", catSystem},
	{"deviceencryption", catSystem},
	{"crossdevice", catSystem},
	{"about", catAbout},
	{"extras", catExtras},
}

func loadControls() []Control {
	const adv = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	const pers = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	restart := Text{"после перезапуска Проводника", "after Explorer restart"}
	now := Text{"сразу", "immediately"}
	newWindows := Text{"для новых окон", "for new windows"}
	catAppearance := Text{"Оформление", "Appearance"}
	catExplorer := Text{"Проводник", "File Explorer"}
	catTaskbar := Text{"Панель задач", "Taskbar"}
	catSystemCtl := Text{"Система", "System"}
	onoff := []Option{{Label: Text{"Выкл", "Off"}, Num: 0}, {Label: Text{"Вкл", "On"}, Num: 1}}
	return []Control{
		{ID: "theme.apps", Name: Text{"Тема приложений", "Apps theme"}, Category: catAppearance,
			Keywords: "тёмная тема темная ночная dark theme оформление",
			Key:      pers, Value: "AppsUseLightTheme", Kind: KindDword, Default: 1, Notify: NotifyTheme, Effect: now,
			Options: []Option{{Label: Text{"Тёмная", "Dark"}, Num: 0}, {Label: Text{"Светлая", "Light"}, Num: 1}}},
		{ID: "theme.system", Name: Text{"Тема системы", "System theme"}, Category: catAppearance,
			Keywords: "тёмная тема темная ночная dark theme панель задач пуск",
			Key:      pers, Value: "SystemUsesLightTheme", Kind: KindDword, Default: 1, Notify: NotifyTheme, Effect: now,
			Options: []Option{{Label: Text{"Тёмная", "Dark"}, Num: 0}, {Label: Text{"Светлая", "Light"}, Num: 1}}},
		{ID: "theme.transparency", Name: Text{"Прозрачность", "Transparency effects"}, Category: catAppearance,
			Keywords: "прозрачность эффекты transparency акрил",
			Key:      pers, Value: "EnableTransparency", Kind: KindDword, Default: 1, Notify: NotifyTheme, Effect: now,
			Options: onoff},
		{ID: "anim.windows", Name: Text{"Анимация окон", "Window animations"}, Category: catAppearance,
			Keywords: "анимация эффекты плавность animation",
			Key:      `Control Panel\Desktop\WindowMetrics`, Value: "MinAnimate", Kind: KindString, Default: 1, Notify: NotifyAnimation, Effect: now,
			Options: []Option{{Label: Text{"Выкл", "Off"}, Str: "0"}, {Label: Text{"Вкл", "On"}, Str: "1"}}},
		{ID: "explorer.ext", Name: Text{"Расширения имён файлов", "File name extensions"}, Category: catExplorer,
			Keywords: "расширения файлов показывать extension",
			Key:      adv, Value: "HideFileExt", Kind: KindDword, Default: 0, Notify: NotifyShell, Effect: now,
			Options: []Option{{Label: Text{"Показаны", "Shown"}, Num: 0}, {Label: Text{"Скрыты", "Hidden"}, Num: 1}}},
		{ID: "explorer.hidden", Name: Text{"Скрытые файлы", "Hidden files"}, Category: catExplorer,
			Keywords: "скрытые файлы показать hidden",
			Key:      adv, Value: "Hidden", Kind: KindDword, Default: 0, Notify: NotifyShell, Effect: now,
			Options: []Option{{Label: Text{"Скрыты", "Hidden"}, Num: 2}, {Label: Text{"Показаны", "Shown"}, Num: 1}}},
		{ID: "explorer.superhidden", Name: Text{"Защищённые системные файлы", "Protected system files"}, Category: catExplorer,
			Keywords: "системные файлы скрытые показать",
			Key:      adv, Value: "ShowSuperHidden", Kind: KindDword, Default: 0, Notify: NotifyShell, Effect: now,
			Options: []Option{{Label: Text{"Скрыты", "Hidden"}, Num: 0}, {Label: Text{"Показаны", "Shown"}, Num: 1}}},
		{ID: "explorer.fullpath", Name: Text{"Полный путь в заголовке", "Full path in title bar"}, Category: catExplorer,
			Keywords: "полный путь заголовок адрес",
			Key:      adv, Value: "FullPath", Kind: KindDword, Default: 0, Effect: restart,
			Options: onoff},
		{ID: "explorer.statusbar", Name: Text{"Строка состояния", "Status bar"}, Category: catExplorer,
			Keywords: "строка состояния статус",
			Key:      adv, Value: "ShowStatusBar", Kind: KindDword, Default: 1, Effect: restart,
			Options: onoff},
		{ID: "explorer.allfolders", Name: Text{"Все папки в области навигации", "Show all folders"}, Category: catExplorer,
			Keywords: "все папки навигация панель",
			Key:      adv, Value: "NavPaneShowAllFolders", Kind: KindDword, Default: 0, Effect: restart,
			Options: onoff},
		{ID: "explorer.iconsonly", Name: Text{"Значки вместо эскизов", "Always show icons"}, Category: catExplorer,
			Keywords: "эскизы значки миниатюры thumbnails",
			Key:      adv, Value: "IconsOnly", Kind: KindDword, Default: 0, Effect: restart,
			Options: onoff},
		{ID: "explorer.sharewizard", Name: Text{"Мастер общего доступа", "Sharing wizard"}, Category: catExplorer,
			Keywords: "мастер общего доступа общий доступ",
			Key:      adv, Value: "SharingWizardOn", Kind: KindDword, Default: 1, Effect: restart,
			Options: onoff},
		{ID: "explorer.separateprocess", Name: Text{"Отдельный процесс для папок", "Separate process for folders"}, Category: catExplorer,
			Keywords: "отдельный процесс папки",
			Key:      adv, Value: "SeparateProcess", Kind: KindDword, Default: 0, Effect: newWindows,
			Options: onoff},
		{ID: "explorer.restore", Name: Text{"Восстанавливать окна папок", "Restore folder windows"}, Category: catExplorer,
			Keywords: "восстанавливать окна папок вход",
			Key:      adv, Value: "PersistBrowsers", Kind: KindDword, Default: 0, Effect: restart,
			Options: onoff},
		{ID: "explorer.compact", Name: Text{"Компактный вид", "Compact view"}, Category: catExplorer,
			Keywords: "компактный вид плотный",
			Key:      adv, Value: "UseCompactMode", Kind: KindDword, Default: 0, Effect: restart,
			Options: onoff},
		{ID: "explorer.colors", Name: Text{"Цвета зашифрованных и сжатых файлов", "Encrypted and compressed colors"}, Category: catExplorer,
			Keywords: "цвета зашифрованных сжатых файлов",
			Key:      adv, Value: "ShowEncryptCompressedColor", Kind: KindDword, Default: 1, Effect: restart,
			Options: onoff},
		{ID: "explorer.emptydrives", Name: Text{"Скрывать пустые диски", "Hide empty drives"}, Category: catExplorer,
			Keywords: "пустые диски скрывать",
			Key:      adv, Value: "HideDrivesWithNoMedia", Kind: KindDword, Default: 1, Effect: restart,
			Options: onoff},
		{ID: "explorer.infotip", Name: Text{"Подсказки для папок и файлов", "Show info tips"}, Category: catExplorer,
			Keywords: "подсказки описания файлов",
			Key:      adv, Value: "ShowInfoTip", Kind: KindDword, Default: 1, Effect: restart,
			Options: onoff},
		{ID: "explorer.shake", Name: Text{"Встряхивание окна", "Aero shake"}, Category: catExplorer,
			Keywords: "встряхивание окна aero shake",
			Key:      adv, Value: "DisallowShaking", Kind: KindDword, Default: 0, Effect: restart,
			Options: []Option{{Label: Text{"Разрешить", "Allowed"}, Num: 0}, {Label: Text{"Запретить", "Disallowed"}, Num: 1}}},
		{ID: "explorer.launchto", Name: Text{"Открывать Проводник в", "Open File Explorer to"}, Category: catExplorer,
			Keywords: "открывать проводник главная компьютер",
			Key:      adv, Value: "LaunchTo", Kind: KindDword, Default: 0, Effect: restart,
			Options: []Option{{Label: Text{"Главная", "Home"}, Num: 1}, {Label: Text{"Этот компьютер", "This PC"}, Num: 2}}},
		{ID: "taskbar.align", Name: Text{"Выравнивание панели задач", "Taskbar alignment"}, Category: catTaskbar,
			Keywords: "выравнивание панели задач слева центр",
			Key:      adv, Value: "TaskbarAl", Kind: KindDword, Default: 1, Effect: restart,
			Options: []Option{{Label: Text{"Слева", "Left"}, Num: 0}, {Label: Text{"По центру", "Center"}, Num: 1}}},
		{ID: "taskbar.search", Name: Text{"Поиск на панели задач", "Search on taskbar"}, Category: catTaskbar,
			Keywords: "поиск панель задач значок поле скрыть",
			Key:      `Software\Microsoft\Windows\CurrentVersion\Search`, Value: "SearchboxTaskbarMode", Kind: KindDword, Default: 2, Effect: restart,
			Options: []Option{{Label: Text{"Скрыт", "Hidden"}, Num: 0}, {Label: Text{"Значок", "Icon"}, Num: 1}, {Label: Text{"Поле", "Box"}, Num: 2}, {Label: Text{"Значок с подписью", "Icon with label"}, Num: 3}}},
		{ID: "taskbar.classicmenu", Name: Text{"Классическое контекстное меню", "Classic context menu"}, Category: catTaskbar,
			Keywords: "классическое контекстное меню правый клик",
			Key:      `Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32`, Value: "", Kind: KindKeyExists, Default: 0, Effect: restart,
			Options: []Option{{Label: Text{"Новое меню", "New menu"}}, {Label: Text{"Классическое меню", "Classic menu"}}}},
		{ID: "system.clipboard", Name: Text{"Журнал буфера обмена", "Clipboard history"}, Category: catSystemCtl,
			Keywords: "буфер обмена журнал история clipboard",
			Key:      `Software\Microsoft\Clipboard`, Value: "EnableClipboardHistory", Kind: KindDword, Default: 0, Effect: now,
			Options: onoff},
		{ID: "system.gamemode", Name: Text{"Игровой режим", "Game mode"}, Category: catSystemCtl,
			Keywords: "игровой режим игры game mode",
			Key:      `Software\Microsoft\GameBar`, Value: "AllowAutoGameMode", Kind: KindDword, Default: 1, Effect: now,
			Options: onoff},
	}
}
