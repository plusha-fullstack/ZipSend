ТЗ Go 13.08.2025

### Установка

Клонируйте репозиторий:

```bash
git clone https://github.com/plusha-fullstack/ZipSend.git
```

Запустите приложение:
```bash
go run .
```

### Примеры запросов  

```bash
#создание задачи
curl -X POST http://localhost:8080/tasks
# Ответ: {"task_id":"task_1"}
```
```bash
# добавление файлов (неоюходимо скопировать название задачи из предыдущего шага)
# Добавляем первый файл
curl -X POST http://localhost:8080/tasks/task_1/files \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/file1.pdf"}'

# Добавляем второй файл  
curl -X POST http://localhost:8080/tasks/task_1/files \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/file2.jpeg"}'

# Добавляем третий файл (после этого начнется обработка)
curl -X POST http://localhost:8080/tasks/task_1/files \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/file3.jpg"}'
```
```bash
# проверка статуса задачи
curl http://localhost:8080/tasks/task_1/status
```

```bash
# скачать готовый архив
wget http://localhost:8080/archives/archive_task_1_1640995200.zip
```

### Структура программы

```bash
archive-service/
├── main.go           # точка входа, инициализация
├── config.go         # конфигурация
├── models.go         # модели данных
├── storage.go        # хранилище в памяти
├── downloader.go     # загрузка файлов
├── archiver.go       # создание архивов
├── taskmanager.go    # управление задачами и воркерами
├── api.go            # REST API handlers
├── go.mod            # зависимости
├── archives/         # директория с готовыми архивами (создается автоматически)
└── temp/             # временные файлы (создается и очищается автоматически)
```

### Архитектура и принцип работы

1) Создание задачи - пользователь создает задачу, получает task_id
2) Добавление файлов - пользователь добавляет ссылки на файлы (до 3 штук)
3) Автоматическая обработка - как только добавлен 3-й файл, задача автоматически отправляется в очередь
4) Обработка воркером - один из 3-х воркеров берет задачу и начинает загрузку файлов
5) Создание архива - после загрузки всех доступных файлов создается ZIP архив
6) Готовность к скачиванию - пользователь может скачать архив по ссылке

## Паттерны проектирования:

Dependency Injection - все зависимости передаются в конструкторы  
Repository Pattern - абстракция Storage для работы с данными  
Strategy Pattern - интерфейсы FileDownloader и Archiver  
Worker Pool - пул из 3 воркеров для обработки задач  
Producer-Consumer - очередь задач с воркерами  
In-Memory Storage - хранение состояния задач в памяти  

## Компоненты системы:

TaskManager - центральный компонент, управляющий задачами и воркерами  
Storage - хранилище задач в памяти с thread-safe доступом  
FileDownloader - загрузчик файлов с валидацией расширений  
Archiver - создание ZIP архивов  
APIHandler - REST API endpoints  
Config - конфигурация через переменные окружения  