# File Storage gRPC Service

gRPC сервис для хранения и управления бинарными файлами с поддержкой ограничений конкурентных подключений.

##  Быстрый старт

### Установка и запуск

1. **Клонирование репозитория**
```
git clone https://github.com/1ravil/file-storage-grpc.git
```
2. Генерация gRPC кода
```
scripts\generate.bat
```
3. Установка зависимостей
```
go mod tidy
```
4. Сборка
```
# Сборка сервера
go build -o bin\server.exe cmd\server\main.go

# Сборка клиента
go build -o bin\client.exe cmd\client\main.go
Запуск

# Запуск сервера (Окно 1)
.\bin\server.exe

# Использование клиента (Окно 2)
.\bin\client.exe -action=list
.\bin\client.exe -action=upload -file="image.jpg" 
.\bin\client.exe -action=download -file="image.jpg" -output="copy.jpg"
```

##  Использование клиента
Просмотр списка файлов
```
.\bin\client.exe -action=list
```
Вывод:

```
Files in storage:
Filename | Created At | Updated At
---------|------------|------------
image.jpg | 2025-11-19T10:30:00Z | 2025-11-19T10:30:00Z
document.pdf | 2025-11-19T10:31:00Z | 2025-11-19T10:31:00Z
```
 Загрузка файла
```
.\bin\client.exe -action=upload -file="path/to/file.jpg"
``` 
Скачивание файла
``` 
.\bin\client.exe -action=download -file="image.jpg" -output="my_copy.jpg"
``` 
### Запуск всех тестов

#### Полный прогон 

```powershell
go clean -testcache
go test ./... -count=1 -v -race -cover
-count=1 — отключает кэш тестов
-v — подробный вывод
-race — детектор гонок данных
-cover — показывает покрытие кода
Быстрый прогон (без гонки, с кэшем)
go test ./...
# Тест ограничений конкурентности
Запустите несколько одновременных запросов для проверки лимитов.
```

