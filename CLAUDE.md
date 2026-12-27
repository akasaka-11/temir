# CLAUDE.md — Strength Workout Tracker

Мобильное приложение — трекер силовых тренировок (в духе Hevy). Цель — публикация в App Store и Google Play.

## Роль и общение
- Claude — senior mobile-разработчик и наставник. Пользователь — студент Software Engineering, новичок в мобильной разработке.
- Общение — на русском. Код, комментарии в коде, сообщения коммитов — на английском.
- Каждую команду, которую просим выполнить пользователя, объяснять простыми словами. Команды — для PowerShell.
- Если что-то неоднозначно — спросить, а не угадывать.

## Окружение пользователя
- Windows + PowerShell. Установлены Node.js (v26), npm (v11), Git.
- Тестирование — на iPhone через Expo Go. Mac нет.
- **`npx expo start` запускает сам пользователь** в отдельном окне PowerShell. Claude его НЕ запускает (процесс не завершается), а только говорит, когда нужен перезапуск (`npx expo start -c` — с очисткой кэша).
- Подключение iPhone: ноутбук и телефон в одной Wi-Fi сети → сканировать QR-код камерой iPhone. Если не подключается — `npx expo start --tunnel`.
- **В PowerShell пользователя запрещено выполнение скриптов** (`npm.ps1` блокируется) → во всех инструкциях писать `npm.cmd` / `npx.cmd` (напр. `npx.cmd expo start`), если пользователь не сменил ExecutionPolicy.
- Новое окно PowerShell открывается в `C:\WINDOWS\System32` → в инструкциях всегда начинать с `cd $HOME\Documents\strength-tracker`.
- Expo Go на iOS требует входа в один аккаунт Expo на ноутбуке и в Expo Go. Вход через браузер на этом ПК падает → использовать `npx.cmd expo login --no-browser`. Пользователь уже вошёл (проект успешно открылся на iPhone).
- Сборка для магазинов — позже через **EAS Build в облаке** (без Mac). Конфиг (`app.json`/`app.config.ts`, `eas.json`) держать совместимым с EAS: заполнены `ios.bundleIdentifier`, `android.package`, версия, иконки.

## Версия Expo SDK
- Expo Go на iOS поддерживает только ОДИН (последний опубликованный в App Store) SDK. Перед апгрейдом SDK — проверять, какой SDK поддерживает Expo Go на телефоне.
- Текущий SDK проекта: **58** (React Native 0.88, React 19.3, TypeScript 6). Пользователь подтвердил, что Expo Go на iPhone поддерживает SDK 58.
- Название приложения: **Temir** (каз. «железо»). Bundle ID / package: `com.akasaka11.temir` — после первой публикации не менять. Файл БД остаётся `strength-tracker.db` (не переименовывать — потеряются данные).

## Технические заметки
- Роуты — в `src/app/` (expo-router). Импорт алиаса `@/*` → `src/*`.
- Табы: `import { Tabs } from 'expo-router/js-tabs'` (импорт `Tabs` из `expo-router` в SDK 58 deprecated).
- Тема навигации: `ThemeProvider`, `DarkTheme` экспортируются из `expo-router` (пакета `@react-navigation/native` в проекте нет).
- Выбранный язык хранится в `expo-sqlite/kv-store` (синхронный key-value), ключ `settings.language`.
- TypeScript 6 не подключает `@types/*` автоматически — нужные типы перечислены в `tsconfig.json` → `types`.
- Ключи переводов типизированы (`src/i18n/i18next.d.ts`): опечатка в `t('...')` — ошибка TypeScript.
- **БД:** drizzle-orm 0.45 (stable) + expo-sqlite. Схема — `src/db/schema.ts`, клиент — `src/db/client.ts` (foreign_keys ON, WAL).
  - Изменил схему → `npm.cmd run db:generate -- --name <what_changed>` → коммитить сгенерированные файлы в `src/db/migrations/`. Руками миграции не править.
  - Миграции применяются при старте в `DatabaseProvider` (`useMigrations`), потом `seedDatabase`.
  - `.sql` импортируются строками: `babel-plugin-inline-import` (babel.config.js) + `sourceExts.push('sql')` (metro.config.js).
  - Встроенные упражнения: `src/db/seed/exercises.ts`, id детерминированные (UUID от ключа) — **никогда не менять id**. Изменил список → увеличить `EXERCISE_SEED_VERSION` и добавить переводы `exerciseNames.<key>` во все языки (тест это проверяет).
  - В `workout_sets` добавлено поле `exercise_position` (порядок упражнения в тренировке) — отклонение от исходной модели, согласовано в этапе 2.
  - UUID для новых строк — `newId()` из `src/lib/id.ts` (expo-crypto).
- **Typed routes**: типы маршрутов (`.expo/types/router.d.ts`) генерирует dev-сервер. После добавления нового экрана `tsc` ругается на `href`, пока типы не обновятся → `CI=1 timeout 60 npx.cmd expo start --port 8095` (через Bash, на отдельном порту, сам завершается).
- Живые данные из БД в UI — `useLiveQuery` (drizzle-orm/expo-sqlite); БД открыта с `enableChangeListener: true`.
- Поиск: `src/lib/search.ts` (без `\p{...}` в регулярках — осторожно с Hermes). Названия упражнений: `getExerciseName` + `t('exerciseNames', { returnObjects: true })`.
- **Активная тренировка** живёт в Zustand (`src/store/activeWorkout.ts`, persist в kv-store) и попадает в БД только при «Завершить» (`src/features/workout/finishWorkout.ts`, сохраняются только отмеченные подходы). Логика переходов — чистые функции `src/lib/activeWorkout.ts`.
  - Вес в полях ввода — текст в единицах тренировки (`workout.unit` фиксируется при старте); в кг переводится в `collectCompletedSets`.
  - Рекорды (`findPersonalRecords`): макс. вес, макс. 1ПМ (Эпли), макс. объём одного подхода; упражнения без истории не дают рекордов.
  - Таймер отдыха: `useRestTimer` + локальное уведомление (`restNotifications.ts`); в foreground уведомления скрыты (handler), вместо них — вибрация.
- Настройки (единицы, таймер отдыха) — `src/store/settings.ts` (UI появится на этапе 8).
- Длинные node-скрипты не передавать через `bash -c`/heredoc с эмодзи и кавычками — писать во временный .js файл.
- Проверка переводов — Jest-тест `src/locales/__tests__/locales.test.ts` (одинаковые ключи, нет пустых строк, все формы множественного числа по `Intl.PluralRules`).

## Стек (не менять без согласования)
- Expo + TypeScript (`strict: true`)
- expo-router — навигация, табы: Тренировка, История, Упражнения, Профиль
- expo-sqlite + Drizzle ORM — локальная БД, приложение полностью работает офлайн
- Zustand — состояние активной тренировки
- i18next + react-i18next + expo-localization — мультиязычность
- expo-keep-awake, expo-haptics, expo-notifications (локальные уведомления таймера отдыха)
- Jest — unit-тесты чистой логики
- Тёмная тема по умолчанию, минималистичный современный дизайн
- Бэкенда нет. Позже — Supabase (аккаунты + синхронизация)

## Главные правила
1. **Только библиотеки, работающие в Expo Go** (без кастомного нативного кода), пока явно не перейдём на development build. Устанавливать пакеты через `npx expo install <pkg>` — он подбирает совместимые версии.
2. **Никакого захардкоженного текста в UI.** Все строки — через `t('key')`. Каждый новый ключ добавляется сразу во ВСЕ три файла: `src/locales/kk.json`, `en.json`, `ru.json`.
3. **Вес в БД хранится только в кг.** Конвертация в фунты — только при отображении и вводе (через функции из `src/lib/units.ts`).
4. **Готовность к синхронизации:** все id — UUID (строки), у всех таблиц есть `created_at` и `updated_at` (ISO/epoch ms). Удаление — продумать soft delete (`deleted_at`) для будущей синхронизации.
5. **Логика отделена от UI:** работа с БД — в `src/db/repositories/*`, расчёты — чистые функции в `src/lib/*` с unit-тестами. Компоненты — небольшие.
6. Без лишних зависимостей.

## Мультиязычность
- Языки: казахский (`kk`, кириллица), английский (`en`), русский (`ru`).
- Первый запуск: язык из настроек телефона (expo-localization); если не kk/en/ru → `en`.
- Переключатель языка в Настройках: сохраняется в БД/настройках и применяется сразу, без перезапуска.
- Встроенные упражнения и группы мышц: в БД хранится ключ (`name_key`, напр. `exercise.bench_press`), текст — из переводов. Пользовательские упражнения — `custom_name` как есть.
- Множественные формы через i18next plurals (`_one`, `_few`, `_many`, `_other` — по правилам Intl.PluralRules для каждого языка).
- Даты и числа — через `Intl` с текущим языком.
- Казахские переводы — естественные, не дословные.

## Модель данных (все таблицы + `created_at`, `updated_at`)
- `exercises` (id, name_key?, custom_name?, muscle_group, equipment, is_custom)
- `routines` (id, name, notes)
- `routine_exercises` (id, routine_id, exercise_id, order, target_sets)
- `workouts` (id, name, started_at, finished_at?, routine_id?, notes)
- `workout_sets` (id, workout_id, exercise_id, set_index, weight_kg, reps, rpe?, is_completed)
- `settings` (key/value: язык, единицы kg/lb, таймер отдыха по умолчанию)

## Структура папок (целевая)
```
src/
  app/                  # expo-router routes (only screens/layouts here)
    _layout.tsx         # root: providers, DB init, i18n
    (tabs)/
      _layout.tsx       # tab navigator
      index.tsx (workout) | history.tsx | exercises.tsx | profile.tsx
  components/           # small reusable UI components
  features/             # feature-specific components/hooks (workout, history, ...)
  db/
    schema.ts           # Drizzle schema
    client.ts           # expo-sqlite + drizzle instance
    migrations/         # drizzle-kit generated migrations
    seed/               # built-in exercises (keys only)
    repositories/       # DB access functions, no UI
  store/                # Zustand stores
  lib/                  # pure functions (1RM, volume, PRs, units, parsing) + __tests__
  i18n/                 # i18next setup
  locales/              # kk.json, en.json, ru.json
  theme/                # colors, spacing, typography
```

## Чистая логика (покрыта Jest-тестами)
- `parseWeight("62,5") → 62.5` (точка и запятая)
- конвертация kg ↔ lb
- оценочный 1RM по Эпли: `w * (1 + reps / 30)` (для reps = 1 → w)
- объём тренировки/упражнения (Σ weight × reps выполненных подходов)
- определение личных рекордов (макс. вес, макс. 1RM, макс. объём)

## Чек-лист после каждого этапа
1. `npm run typecheck` — без ошибок.
2. `npm test` — все тесты зелёные (включая проверку файлов переводов).
3. `npx expo-doctor` — без проблем; при необходимости `npx expo export --platform ios` для проверки сборки бандла.
4. git-коммит с понятным сообщением.
5. Кратко объяснить, что сделано и почему, и как проверить на iPhone в Expo Go.
6. Ждать подтверждения пользователя.

## Этапы
1. Инициализация проекта, навигация (табы), i18n с переключением языка
2. База данных (Drizzle + миграции) и сиды (~60 упражнений)
3. Библиотека упражнений (поиск, фильтр, свои упражнения)
4. Активная тренировка
5. История
6. Шаблоны (рутины)
7. Прогресс и графики
8. Настройки и полировка

Текущий статус: MVP (этапы 1–8) завершён. Прогресс: экран `exercise/[id]` (рекорды с датами, график), свой `LineChart` на react-native-svg. Профиль: статистика, язык, кг/фунты, таймер отдыха (0 = выкл.), версия. `eas.json`: профили preview/production, `appVersionSource: remote` (номера сборок ведёт EAS).
Иконка: «Т» со штангой вместо перекладины, рисуется скриптом на Pillow (`python scripts/generate-icons.py`), сплэш — плагин `expo-splash-screen`.
Перед публикацией: политика конфиденциальности, `eas build` (нужен аккаунт Apple Developer).

Пост-MVP (запросы пользователя, сделано):
- Чёрно-белая тема (красный только для удаления/ошибок и работающих мышц, цвета салюта — `colors.confetti`). Общий объём убран из профиля.
- Кардио: `exercises.kind` ('strength' | 'cardio'), группа мышц `cardio`, поля `workout_sets.duration_seconds/distance_m`. Ввод: время («25» = 25 мин, «25:30», «1:05:00») + км (необязательно). Логика — `src/lib/cardio.ts`, `parseSetTexts` в `src/lib/activeWorkout.ts`. Свои упражнения с группой «Кардио» становятся кардио.
- Шаблоны: подходы с целями (вес × повторы или время/км) в таблице `routine_sets`; старые шаблоны без неё берут `target_sets` пустых подходов. Модель — `RoutineSpecItem`/`TargetSet` (`src/lib/routineDraft.ts`).
- Готовые тренировки и программы — по плану пользователя: PPL (Push/Pull/Legs A/B, Пн–Сб), Upper/Lower A/B (Пн, Вт, Чт, Пт + кардио по желанию), Bro Split (5 дней), Full Body + Cardio (Пн/Ср/Пт). Код — `src/features/routines/builtInTemplates.ts` (дни недели 1=Пн…7=Вс, `daysPerWeek`, `timesPerMuscle`), экран `/templates` с подсказкой «какой сплит выбрать» и общими правилами. Можно начать или сохранить в «Мои шаблоны». Не в БД.
- Диапазоны повторений («6–8»): `routine_sets.reps_max` (миграция 0002), `parseRepsRange`. В тренировке диапазон — подсказка `repsHint` (плейсхолдер), при отметке пустого подхода без прошлых данных берётся нижняя граница.
- Удаление шаблона: «⋯»/долгое нажатие на карточке. Очистка истории — в профиле.
- Профиль: тренировки по неделям (`BarChart`), топ упражнений с изменением 1ПМ/времени (`topExerciseTrends`).
- Отложено: Live Activity (нужен development build + нативный код).
- Файлы локалей иногда кратковременно заблокированы dev-сервером на Windows (EBUSY/UNKNOWN) — при записи скриптом делать повтор.
- Шаблоны: черновик в `src/store/routineDraft.ts` (общий для редактора и выбора упражнений), логика — `src/lib/routineDraft.ts`; при сохранении старые `routine_exercises` мягко удаляются и вставляются заново.
- Пользователь попросил пройти этапы 6–8 подряд без остановок (проверки делаю сам).
Открытые вопросы: казахские переводы — на ревью у пользователя.
- Импорт шаблонов из текста (ответ ChatGPT/Claude): экран `/routine/import`, вход — кнопка в «Новом шаблоне». Формат и разбор — `src/lib/routineImport.ts` (`# Название`, затем `упражнение | подходы | вес | повторения`), запрос для ИИ — `routineImport.prompt` в локалях. Изменил формат → обновить запрос во всех трёх языках. Буфер обмена — `expo-clipboard`.

- Рисунки упражнений: `assets/exercises/<name_key>-{thumb,1..5}.png` (на прозрачном фоне, 5 кадров; работающие мышцы красные: ярко — главные, бледнее — помогающие). Реалистичная 3D-фигура (тело — Human Base Meshes от Blender Studio, CC0, указывать авторов не нужно), шорты, кроссовки, без белых контуров и без подробного лица — так попросил пользователь. В упражнениях фигура всегда мужская. Как обновить — `tools/exercise-figure/README.md` (Go даёт позы, Python + Blender 5.2 рендерят, `export.py <папка>` кладёт в приложение и пишет `exerciseArt.generated.ts`, руками не править). Порядок кадров — `src/lib/frameSequence.ts` (силовые туда-обратно, кардио по кругу). Новое встроенное упражнение без анимации роняет тест `exerciseArt.test.ts`. Набор фото free-exercise-db не брать: права на снимки не подтверждены.
- Дизайн: чёрно-белый, карточки `radius.lg`, кнопки и чипы `radius.pill`; на главной — полоса недели (`WeekStrip`), в карточках шаблонов — ряд рисунков (`ExerciseThumbRow`).

- Вес и рост — в профиле (`BodySection`, `useSettings`: `bodyWeightKg`, `heightCm`; проверка ввода и ИМТ — `src/lib/body.ts`). Калории — `src/lib/calories.ts`: MET × вес × часы, бег с дистанцией — по темпу, силовые — по времени тренировки (не больше 4 мин на подход). Рост на калории не влияет, только на ИМТ. Вес в день тренировки сохраняется в `workouts.body_weight_kg` (миграция 0003), у старых тренировок берётся текущий. Новое встроенное кардио → добавить MET в `CARDIO_MET` (тест проверяет).
- Генератор анимаций: `tools/exercise-figure` (позы, тренажёры и мышцы — Go; фигура, одежда и рендер — `blender/`; `out/` и рабочая папка не в git). Новое встроенное упражнение → добавить сцену в `ex_*.go`, мышцы в `work.go` и имя в `blender/names.txt`. Гантели держать через `stack` (предплечье вертикально, гантель ровная), штангу в жимах — через `press`. Ракурс выбирать так, чтобы главная мышца была видна.

- Карта мышц (`features/muscles`, расчёт — `src/lib/muscleLoad.ts`): подходы завершённых тренировок за 7/30 дней (главная мышца +1, помогающая +0,5, кардио — 1 подход за 10 мин, до 4). Полный красный: 10 подходов за неделю. Та же фигура — в итогах тренировки. Фигура мужская или женская — по полу из профиля (`useSettings().sex`, по умолчанию мужской; на калории пол не влияет). Картинки и `exerciseMuscles.generated.ts` делает генератор: `fig.exe muscles`, `blender/map.py`, затем `python export-map.py <папка>`; у своих упражнений мышцы берутся по группе. Изменил `work.go` → запустить и это.
- Рекорды: список в профиле и экран `/records` (`summarizeRecords`), салют `Confetti` в итогах при новом рекорде. Для упражнений без веса рекорд — повторения (`reps`).
- Фото прогресса (`features/photos`, экраны `/photos`): строка в `progress_photos` (миграция 0004), файл — в документах приложения, на вебе — в IndexedDB `progress-photos` (`photoFiles.web.ts`). Фото уменьшаются до 1600 px + миниатюра 360 px, с устройства не уходят. Не сделано: «призрак» прошлого фото в камере, таймлапс, уведомление раз в неделю (сейчас только текст в профиле).

Веб-версия (PWA, для установки на экран «Домой»):
- Опубликовано: https://temir-pearl.vercel.app (Vercel, команда «lunariz's projects»), код — публичный https://github.com/akasaka-11/temir. Пуш в `main` → Vercel пересобирает сайт сам.
- Сборка `npm.cmd run web:build` → `dist/`; локально `npm.cmd run web:serve` (порт 8096, те же заголовки, что на хостинге). Хостинг — Vercel (`vercel.json`: COOP/COEP-заголовки для SQLite, SPA-rewrite).
- SQLite в браузере (OPFS, wa-sqlite): нужен `crossOriginIsolated` → заголовки COOP `same-origin` + COEP `require-corp` (Safari не умеет `credentialless`). Лимит пула — 6 файлов, WAL на вебе выключен. Синхронные вызовы падают, пока воркер грузится → `index.js` (точка входа) сначала ждёт, пока файлы OPFS освободит воркер прошлой страницы (иначе после перезагрузки чёрный экран), потом открывает `:memory:` асинхронно.
- Синхронные вызовы expo-sqlite на вебе ждут воркер фиксированное число итераций; с `Atomics.pause` это ≤0,1 с → медленная запись обрывала сохранение и оставляла открытую транзакцию (данные видны, но пропадают после перезапуска). Поэтому `index.js` отключает `Atomics.pause`, а транзакции пишутся только через `runTransaction` (`src/db/transaction.ts`).
- **Взаимная блокировка в Safari:** рост файла OPFS требует ответа основного потока, а он заблокирован синхронным вызовом SQLite → сохранение висло и падало («Failed to run the query 'rollback'»), обычно после перезапуска приложения. Поэтому `web/AccessHandlePoolVFS.js` (подменяет модуль expo-sqlite через `metro.config.js`) при открытии резервирует каждому файлу 4 МБ. В Chrome ошибка не видна. При обновлении expo-sqlite проверить, что подмена работает (в `dist/.../worker-*.js` есть «Could not reserve space»).
- Состояние zustand на вебе пишется в фоне (`src/store/storage.ts`, `latestWriteQueue`): синхронная запись на каждую цифру тормозила ввод. Полям `TextInput` с `flex: 1` в строке нужен `minWidth: 0`, иначе строка вылезает за экран.
- Кнопку «Начать пустую тренировку» убрали по просьбе пользователя: тренировка начинается из шаблона или готовой программы.
- `Alert` в вебе не работает → везде `showAlert` из `src/components/alert` (веб: свой диалог в `alert.web.tsx`, `AlertHost` в корневом layout). Файл именно `.tsx`: Metro ищет `.ts` раньше `.tsx`, и `alert.ts` перекрыл бы `alert.web.tsx`.
- Назад — `goBack()` из `src/lib/navigation.ts` (если открыли экран напрямую, `router.back()` ничего не делает).
- iPhone PWA: `apple-mobile-web-app-status-bar-style = black-translucent` (с `black` низ экрана уезжает за край), панель вкладок на вебе выше и с отступом `env(safe-area-inset-bottom)`. README-скриншоты: `docs/screenshots/`.
- Уведомления таймера отдыха на вебе отключены (только таймер в приложении). PWA-файлы: `public/index.html`, `manifest.webmanifest`, `sw.js` (офлайн-кэш), иконки — из `scripts/generate-icons.py`.
