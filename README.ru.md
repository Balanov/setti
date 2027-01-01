<div align="center">
  <img src="assets/setti-icon.png" width="128" alt="Иконка Setti">
  <h1>Setti</h1>
  <p>Нативная замена «Параметров» Windows: мгновенный нечёткий поиск по всем 220 страницам и 25 нативных переключателей в одном файле размером 3,5 МБ.</p>
  <p>
    <a href="https://github.com/Balanov/setti/actions/workflows/ci.yml"><img src="https://github.com/Balanov/setti/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
    <a href="https://github.com/Balanov/setti/releases/latest"><img src="https://img.shields.io/github/v/release/Balanov/setti?display_name=tag&sort=semver" alt="release"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-blue" alt="license"></a>
    <img src="https://img.shields.io/badge/platform-Windows%2011-0078D4" alt="platform">
    <img src="https://img.shields.io/badge/Go-1.27-00ADD8" alt="Go 1.27">
  </p>
  <p>
    <a href="README.md">English</a> · <a href="#зачем">Зачем</a> · <a href="#что-умеет">Что умеет</a> · <a href="#замеры">Замеры</a> · <a href="#скачать">Скачать</a> · <a href="#управление">Управление</a> · <a href="#лицензия">Лицензия</a>
  </p>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/ru-dark-search.png">
    <img src="docs/screenshots/ru-light-search.png" width="760" alt="Setti: результаты поиска по «звук»">
  </picture>
</div>

## Зачем

Открыть страницу в «Параметрах» — это два расхода времени: приложение показывает окно за 488,1 мс (медиана из 20 запусков), а потом вы кликаете по категориям, пока не найдёте нужную. Setti показывает окно за 47,1 мс (медиана из 20 запусков, тот же харнесс) и находит страницу прямо во время ввода — по русскому или английскому названию, ключевому слову или URI, с опечатками и сокращениями.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/ru-dark-toggles.png">
  <img src="docs/screenshots/ru-light-toggles.png" width="760" alt="Setti: нативные переключатели">
</picture>

Setti — не деблоатер, не «твикер» и не «оптимизатор». Он не отключает телеметрию, рекламу, фоновые приложения и службы. Каждый переключатель — это пользовательская настройка, которая уже есть в «Параметрах» или «Параметрах папок»; каждое изменение пишется в журнал, а последнее можно отменить через Ctrl+Z.

## Что умеет

- **Поиск** по 220 страницам `ms-settings:` и 25 переключателям. Ищет по русским и английским названиям, ключевым словам, категориям и URI; терпит опечатки, перестановки букв и сокращения (`bt` → Bluetooth). Подсвечиваются только совпавшие буквы.
- **25 нативных переключателей** читаются и пишутся напрямую в `HKCU`, без открытия «Параметров»: тема приложений и системы, прозрачность, анимация окон, расширения имён файлов, скрытые файлы, полный путь в заголовке, выравнивание панели задач и поиск на ней, журнал буфера обмена, игровой режим и другие.
- **Журнал и отмена.** Каждое изменение дописывается в `%LocalAppData%\Setti\journal.jsonl` со старым значением; Ctrl+Z возвращает последнее изменение.
- **Хоткей.** `Ctrl+Alt+Space` показывает и скрывает окно (`--hotkey` меняет его, `--no-hotkey` отключает).
- **Один файл.** Без установщика, без рантайма, без фоновых служб, без сети.

**220 страниц**: URI `ms-settings:` из списка Microsoft [Launch the Windows Settings app](https://learn.microsoft.com/en-us/windows/apps/develop/launch/launch-settings-app), сверены с каталогом 23 декабря 2026 года, расхождений нет.

<details>
<summary>Каталог: 25 переключателей</summary>

Все 25 переключателей — пользовательские значения в `HKCU`.

| Переключатель | Значение реестра | Когда действует |
|---|---|---|
| Тема приложений | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\AppsUseLightTheme` | сразу |
| Тема системы | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\SystemUsesLightTheme` | сразу |
| Прозрачность | `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\EnableTransparency` | сразу |
| Анимация окон | `Control Panel\Desktop\WindowMetrics\MinAnimate` | сразу |
| Расширения имён файлов | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\HideFileExt` | сразу |
| Скрытые файлы | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\Hidden` | сразу |
| Защищённые системные файлы | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowSuperHidden` | сразу |
| Полный путь в заголовке | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\FullPath` | после перезапуска Проводника |
| Строка состояния | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowStatusBar` | после перезапуска Проводника |
| Все папки в области навигации | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\NavPaneShowAllFolders` | после перезапуска Проводника |
| Значки вместо эскизов | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\IconsOnly` | после перезапуска Проводника |
| Мастер общего доступа | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\SharingWizardOn` | после перезапуска Проводника |
| Отдельный процесс для папок | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\SeparateProcess` | для новых окон |
| Восстанавливать окна папок | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\PersistBrowsers` | после перезапуска Проводника |
| Компактный вид | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\UseCompactMode` | после перезапуска Проводника |
| Цвета зашифрованных и сжатых файлов | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowEncryptCompressedColor` | после перезапуска Проводника |
| Скрывать пустые диски | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\HideDrivesWithNoMedia` | после перезапуска Проводника |
| Подсказки для папок и файлов | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\ShowInfoTip` | после перезапуска Проводника |
| Встряхивание окна | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\DisallowShaking` | после перезапуска Проводника |
| Открывать Проводник в | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\LaunchTo` | после перезапуска Проводника |
| Выравнивание панели задач | `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced\TaskbarAl` | после перезапуска Проводника |
| Поиск на панели задач | `Software\Microsoft\Windows\CurrentVersion\Search\SearchboxTaskbarMode` | после перезапуска Проводника |
| Классическое контекстное меню | `Software\Classes\CLSID\{86ca1aa0-34aa-4e8b-a509-50c905bae2a2}\InprocServer32` (сам ключ) | после перезапуска Проводника |
| Журнал буфера обмена | `Software\Microsoft\Clipboard\EnableClipboardHistory` | сразу |
| Игровой режим | `Software\Microsoft\GameBar\AllowAutoGameMode` | сразу |

</details>

## Замеры

Все замеры, кроме загрузки каталога, выполнены 23 декабря 2026 года на компьютере с AMD Ryzen AI 7 445 (6 ядер, 12 потоков), 32 ГБ ОЗУ, Windows 11 Pro сборка 26300, Go 1.27.5. Каждое число ниже — измерение, рядом с ним метод и число прогонов.

### Холодный старт: время до видимого окна

| Цель | Медиана | Мин | Макс | Среднее | n |
|---|---|---|---|---|---|
| `setti.exe` | **47,1 мс** | 46,0 мс | 56,7 мс | 47,5 мс | 20 |
| `ms-settings:display` («Параметры») | 488,1 мс | 457,4 мс | 540,2 мс | 495,5 мс | 20 |

Медиана к медиане: **×10,4**.

Метод — один харнесс на обе цели, [`bench/cold-start.ps1`](bench/cold-start.ps1). Секундомер запускается перед `Start-Process` и останавливается, когда `EnumWindows` впервые видит видимое окно верхнего уровня не меньше 200×200 пикселей, принадлежащее запущенному процессу. Опрос раз в 1 мс с `timeBeginPeriod(1)`; по 2 прогревочных запуска на цель отброшены; затем по 20 запусков на цель с чередованием порядка; пауза 300 мс между запусками; оба процесса убиваются между запусками. Кэш файлов ОС прогрет: это «процесс не запущен», а не «холодный диск».

Ограничения: окно фиксируется в момент, когда оно стало видимым, за несколько миллисекунд до полной отрисовки содержимого. `ms-settings:display` запускается через оболочку — так же, как Windows запускает его из «Выполнить». Его окно живёт в общем процессе `ApplicationFrameHost.exe`; харнесс ловит именно это новое окно.

### Поиск

| Что | Результат | Метод |
|---|---|---|
| Поиск, среднее по 8 запросам, русский интерфейс | 128,7 мкс, 3434 байта, 9 аллокаций на запрос | `go test -run XXX -bench BenchmarkSearch -benchmem -benchtime=2s`, медиана из 3 прогонов |
| Поиск, среднее по 8 запросам, английский интерфейс | 126,2 мкс, 3434 байта, 9 аллокаций на запрос | то же |
| Самый быстрый из 8 запросов | 59,1 мкс (английский интерфейс: 58,4 мкс) | `setti.exe --bench`, 2000 повторов на запрос, медиана из 3 прогонов |
| Самый медленный из 8 запросов | 228,5 мкс (английский интерфейс: 229,7 мкс) | то же |
| Сборка индекса, один раз, при первом нажатии клавиши | 0,44 мс | то же, 200 повторов |
| Загрузка встроенного каталога (220 страниц и 25 переключателей) | 43,5 мкс, 51760 байт, 235 аллокаций на загрузку | `go test -run XXX -bench BenchmarkCatalogLoad -benchmem -benchtime=2s -count=3`, медиана из 3 прогонов |

Загрузка каталога измерена отдельно 28 декабря 2026 года на Apple M1 Max, macOS 15.8, Go 1.27.5 (`GOMAXPROCS=2`). На каждой итерации по одному разу вызываются `loadPages` и `loadControls`. Обращение к реестру, построение индекса и создание окна в замер не входят.

Восемь запросов: `тема`, `bluetooth`, `сеть`, `экран`, `буфер`, `панель задач`, `дисплй` (опечатка), `ms settings display`. Индекс покрывает все 245 элементов (220 страниц и 25 переключателей); одно нажатие клавиши — один поиск.

### Память и размер

| | `setti.exe` | «Параметры» (`SystemSettings.exe`) |
|---|---|---|
| Рабочий набор в момент появления окна | 12,3 МБ | 103,4 МБ |
| Рабочий набор через 3 с | 13,6 МБ | 146,3 МБ |
| Исполняемый файл | 3,5 МБ (3 523 584 байта) | часть Windows |

Рабочий набор — `WorkingSet64`, среднее по тем же 20 запускам. Для «Параметров» учтён только `SystemSettings.exe`, без общего процесса-хоста, которому принадлежит его окно.

Размер в байтах — локальная сборка командой из раздела «Скачать»; `setti.exe` в релизе собирается workflow релиза на `windows-latest` с тем же Go 1.27.5 и теми же флагами.

## Скачать

Возьмите `setti.exe` из [последнего релиза](releases/latest). Файл переносимый: положите куда угодно и запустите. Бинарник не подписан, поэтому SmartScreen спросит подтверждение («Подробнее» → «Выполнить в любом случае»).

Сборка из исходников, Go 1.27 или новее:

```
go build -ldflags="-H=windowsgui -s -w" -o setti.exe .
```

## Управление

| Действие | Как |
|---|---|
| Поиск | набирать текст |
| Перемещение | ↑ ↓, PgUp PgDn, Ctrl+Home, Ctrl+End, колесо мыши |
| Открыть страницу | Enter или двойной клик |
| Переключить | клик по переключателю или значению, двойной клик по строке, Enter |
| Отменить последнее изменение | Ctrl+Z |
| Скрыть окно | Esc (если хоткей зарегистрирован) или хоткей |
| Выйти | Esc (без хоткея) или закрыть окно |

| Флаг | Что делает |
|---|---|
| `--hotkey Ctrl+Alt+Space` | хоткей показа и скрытия окна: `Ctrl`, `Alt`, `Shift`, `Win` плюс буква или `Space` |
| `--no-hotkey` | не регистрировать хоткей |
| `--lang ru\|en\|auto` | язык интерфейса: как в системе (по умолчанию) или принудительно русский или английский |
| `--theme auto\|light\|dark` | тема окна: как в системе (по умолчанию) или принудительно светлая или тёмная |
| `--dry-run` | переключатели ничего не меняют (безопасный способ попробовать) |
| `--journal <путь>` | файл журнала, по умолчанию `%LocalAppData%\Setti\journal.jsonl` |
| `--list` | напечатать каталог и текущие состояния переключателей и выйти |
| `--json` | напечатать каталог страниц в JSON (`id`, `title`, `path`) и выйти |
| `--bench` | напечатать замеры поиска и индекса в JSON и выйти |
| `--shot <png>` | сохранить снимок окна и выйти; `--shot-query <q>` сначала заполняет поле поиска |

Пример: `setti.exe --json --lang en` печатает одну строку, которая начинается с `[{"id":"workplace","title":"Access work or school","path":"ms-settings:workplace"},` (по записи на страницу, всего 220).

## Чего не делает

- Пишет только в `HKCU`. Никаких служб, заданий планировщика и сети.
- Не заменяет панели `Win+A`, `Win+N` и «Пуск», их задержки не измерялись. Хоткей по умолчанию — `Ctrl+Alt+Space`.
- Интерфейс на русском и английском, следует языку системы; `--lang ru|en|auto` переопределяет его. Поиск ищет по русским и английским названиям, ключевым словам, категориям и URI в обоих случаях.
- Проверено только на Windows 11 сборка 26300.

## Проверка и ограничения

- `go test ./...`: 43 теста проходят, 2 пропускаются на машине разработчика; `go vet ./...` чист. Пропущенные пишут в реестр и запускаются только при `SETTI_TEST_WRITE=1` — так их запускает CI на одноразовой Windows-машине: запись, чтение, отмена, чтение — для DWORD, строк и ключей, и ещё раз через собственные методы окна.
- Проверено на реальном рабочем столе: чтение всех 25 переключателей, поиск, отрисовка (снимки выше), `--list` и `--bench`. Не проверялось: клики и ввод с клавиатуры синтетическим вводом. Чтобы попробовать переключатели, ничего не меняя, запустите `setti.exe --dry-run`.
- «После перезапуска Проводника» означает, что изменение не видно, пока вы не перезапустите Проводник или не выйдете из системы.
- Если значения в реестре нет, переключатель показывает то значение, которое Windows использует в этом случае. Если в реестре лежит значение, которое Setti не знает, показывается «не задано» (в английском интерфейсе — «not set»).

## Состав проекта

| Файл | Что внутри |
|---|---|
| `main.go` | окно, цикл сообщений, отрисовка, хоткей, флаги командной строки |
| `win32.go` | привязки Win32 и GDI |
| `catalog.go` | 220 страниц и 25 переключателей |
| `search.go` | индекс нечёткого поиска |
| `controls.go` | чтение и запись `HKCU`, уведомление системы |
| `journal.go` | журнал в JSONL и отмена |
| `i18n.go` | выбор языка, двуязычные строки и таблицы интерфейса |
| `tools/mkicon/main.go` | собирает `setti.ico` из `assets/setti-icon.png` |
| `setti.ico`, `rsrc_windows_amd64.syso` | иконка приложения и её ресурс для `go build` |
| `assets/setti-icon.png` | иконка 512 px, показанная в этом README |
| `docs/screenshots/` | снимки окна на двух языках и в двух темах |
| `bench/cold-start.ps1` | харнесс холодного старта для таблицы выше |

## Лицензия

У Setti две лицензии:

- **AGPL-3.0-or-later** — бесплатно, действует по умолчанию. Полный текст: [LICENSE](LICENSE).
- **Коммерческая лицензия** — платная, от правообладателя, для организаций, которые не могут соблюдать AGPL: например, когда Setti встраивают в проприетарный продукт или распространяют без исходников.

Внутреннее использование внутри компании без распространения коммерческой лицензии не требует.

Вопросы по коммерческой лицензии: balanov_anton@bk.ru, Telegram `@balanov_anton`, +79528584412.

Этот раздел — краткое пояснение, а не юридическая консультация; юридически значим текст [LICENSE](LICENSE).
