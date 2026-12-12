# Интеграция с ITAM.Bot

`event-parser` получает данные и пишет JSON по источникам. PostgreSQL, обработка черновиков, модерация и публикация принадлежат командному бэкенду.

## Передача событий

1. Запустите парсер и сохраните раздельные файлы. `confcal.json`, `sobestech.json` и `hackrus.json` содержат только `{"events":[...]}` с полями командного `import-events`. `*.native.json` содержат данные источника и причины исключения записей.
2. Проверьте происхождение, доступность участия и условия публикации. Подготовьте отдельный файл одобренных записей, сохраняя значение `id`.
3. Импортируйте файл из каталога командного бэкенда с настроенной БД. Для каждого файла используйте его источник.

```bash
go run . import-events -source confcal -format json /path/to/confcal-reviewed.json
go run . import-events -source confcal -format json -publish /path/to/confcal-reviewed.json
```

Команда без `-publish` создаёт черновики для новых карточек. В существующей реализации повторный файловый импорт может обновить опубликованную карточку даже без этого флага. Не запускайте его автоматически на необработанном фиде. Исчезновение записи из результата не является событием отмены и не снимает публикацию. В командном проекте уже есть `RawEvent`, `ExternalImporter` и репозиторий `external_imports`; их достаточно для совместимых записей. Код парсера подключать как зависимость основного API не требуется. [План исходного импорта](research/event-sources/integration.md)

## Стажировки без дат

`sobestech.json` соответствует структуре `ParseJSON`: корневой массив `events` и поля `RawEvent`. Поля времени сериализуются как RFC 3339 при наличии точного ненулевого значения. При отсутствии поля `ParseJSON` оставляет соответствующий указатель `nil`. Для прохождения бизнес-валидации у стажировок без точного начала и дедлайна нужны описанные ниже изменения командного бэкенда. Старый `NormalizeExternalEvent` отклонит такие записи после успешного чтения файла.

`sobestech.native.json` сохраняет метаданные источника. `publishedAt` относится к публикации вакансии и не становится началом мероприятия. Временная граница без часа и зоны остаётся в `startsOn` или `deadlineOn` в полном отчёте. `listed_unverified` означает присутствие в текущей выборке источника.

### Предлагаемый патч бэкенда

В `backend/internal/service/external_import.go` определите итоговую категорию с учётом `defaultKind` до проверки обязательности дат. Исключение действует только для `internship`. Проверка просроченного дедлайна выполняется при ненулевом указателе. Если указано лишь окончание, оно также должно быть в будущем.

```diff
--- a/backend/internal/service/external_import.go
+++ b/backend/internal/service/external_import.go
@@ -160,14 +160,15 @@
 		return ExternalEvent{}, errors.New("нет названия")
 	case !validHTTPS(event.URL):
 		return ExternalEvent{}, errors.New("нет HTTPS-ссылки на оригинал")
-	case event.StartsAt == nil && event.Deadline == nil:
-		return ExternalEvent{}, errors.New("нет даты начала и дедлайна")
 	}
 	if event.Kind == "" {
 		event.Kind = defaultKind
 	}
 	if !slices.Contains(importKinds, event.Kind) {
 		return ExternalEvent{}, fmt.Errorf("неизвестный формат %q", event.Kind)
+	}
+	if event.StartsAt == nil && event.Deadline == nil && event.Kind != "internship" {
+		return ExternalEvent{}, errors.New("нет даты начала и дедлайна")
 	}
 	if event.StartsAt != nil {
 		if event.EndsAt == nil || !event.EndsAt.After(*event.StartsAt) {
@@ -179,8 +180,12 @@
 		if !event.EndsAt.After(now) && (event.Deadline == nil || !event.Deadline.After(now)) {
 			return ExternalEvent{}, errors.New("событие уже прошло")
 		}
-	} else if !event.Deadline.After(now) {
-		return ExternalEvent{}, errors.New("дедлайн уже прошёл")
+	} else if event.Deadline != nil {
+		if !event.Deadline.After(now) {
+			return ExternalEvent{}, errors.New("дедлайн уже прошёл")
+		}
+	} else if event.EndsAt != nil && !event.EndsAt.After(now) {
+		return ExternalEvent{}, errors.New("событие уже прошло")
 	}
 	if event.Organizer == "" {
 		event.Organizer = source
```

1. Сохраните запись в `activities` и ключ `(source, external_id)`. В базовой реализации `saveExternalSession` при `StartsAt == nil` уже удаляет прежнюю импортную сессию и не создаёт новую. Проверьте этот путь тестом на новой карточке и на повторном импорте.
2. Проверьте, что такая стажировка появляется в каталоге и персональных рекомендациях без строки в `activity_sessions`. Сортировка и функции срочности должны выдерживать отсутствие дат. Календарь может по-прежнему показывать только запланированные активности.
3. После применения патча передайте одобренный файл в `import-events`. Отсутствие сессии не меняет редакторскую проверку и публикацию.

```bash
go run . import-events -source sobestech -format json /path/to/sobestech-reviewed.json
```

## Хакатоны.рус

`hackrus.json` использует категорию `hackathon`. Идентификатор берётся из постоянной части пути карточки `/tpost/`. В полях даты присутствуют только подтверждённые точные начало, окончание или дедлайн регистрации. Обновление в sitemap используется для выбора карточек. Подробности ограничений и отбора — в [разборе источника](research/hackrus.md).

```bash
go run . import-events -source hackrus -format json /path/to/hackrus-reviewed.json
```

## Регулярный сбор

Запускайте бинарник из существующего планировщика раз в день, укажите часовой пояс хоста и абсолютные пути. Для каждого запуска используйте отдельную директорию, чтобы результаты предыдущего успешного запуска нельзя было спутать с новыми. Планировщик должен исключать параллельные запуски. Код завершения 1 означает, что хотя бы один источник или экспорт завершился ошибкой. Успешные файлы других источников сохраняются. Модерацию и загрузку в командную систему выполняйте отдельным шагом.

```bash
/opt/itam/event-parser -source all -output "/var/lib/itam/import/$(date -u +%Y%m%dT%H%M%SZ)"
```
