## 📦 my-ls

Минималистичная реализация `ls` на Go. Поддерживает подмножество флагов и корректно работает в WSL/Linux и Windows.

**Поддержаны флаги:** `-a`, `-l`, `-R`, `-r`, `-t`  
**Поведение ошибок:** сообщения в стиле `ls`: `Permission denied`, `No such file or directory`.  
**Цель:** учебный проект с фокусом на совместимость и тестирование.


## ✨ Возможности

- 🕵️ Печать файлов и директорий, включая скрытые (`-a`).
- 📜 Длинный формат (`-l`) с правами, владельцем, размером и датой.
- 🌳 Рекурсивный обход (`-R`).
- ⏱️ Сортировка по времени (`-t`).
- 🔽 Обратный порядок (`-r`).
- 🛡️ Корректная обработка ошибок доступа и отсутствующих путей.
- 🔗 Работа с симлинками, включая поведение с завершающим `/`.


## 🔧 Сборка

### WSL/Linux
```bash
go build -o my-ls .
./my-ls -l
```

### Windows (PowerShell/CMD/Git Bash)
```bash
go build -o my-ls.exe .
.\my-ls.exe -l
```


## 🚀 Примеры

### Базовые
```bash
./my-ls -a
./my-ls -l /etc /tmp
./my-ls -R
./my-ls -lrt /var/log
```

### Ошибки (ожидаемое поведение)
```bash
./my-ls -l /root           # Permission denied (без sudo)
./my-ls -l /tmp/no_such    # No such file or directory
./my-ls -l /dev/null       # Файл, не директория
```

### Симлинки с завершающим слешем
```bash
./my-ls -l path/to/link_to_dir/   # как к каталогу
./my-ls -l path/to/link_to_file/  # Not a directory
```


## 🧪 Тестирование

```bash
# Все тесты (включая платформенные)
go test -race -count=1 ./...

# Быстрый прогон отдельных сценариев (пример)
go test -run TestSymlinkTrailingSlash -v
```

> Тесты покрывают поведение флагов, работу с ошибками, симлинки и сортировки.


## 🧹 Линтинг

Локально:
```bash
golangci-lint run
```

CI использует `golangci-lint` (см. `.golangci.yml`). Рекомендуется Go >= 1.24.


## 🖥️ Совместимость

- **WSL/Linux:** проверено на Ubuntu (WSL).
- **Windows:** проверено на MSYS2/Git Bash и PowerShell.
- Различия вывода (например, `..`/`.` и поле `total`) могут слегка отличаться от GNU coreutils - это нормально для учебного проекта.


## 📝 Замечания по проекту

- Эталонные данные для тестов - в `testdata/` (если появятся).
- Файлы с суффиксами `_windows.go`, `_unix.go`, `_linux.go` компилируются по build tags и подключаются только на соответствующей платформе.


## 📚 CI/Статус

Файл workflow: `.github/workflows/ci.yml`  

```
[![CI](https://github.com/nyestaye/my-ls-1/actions/workflows/ci.yml/badge.svg)](https://github.com/nyestaye/my-ls-1/actions/workflows/ci.yml)
```

---

## 📑 Оглавление (TOC)

- [📦 my-ls](#-my-ls)
- [✨ Возможности](#-возможности)
- [🔧 Сборка](#-сборка)
- [🚀 Примеры](#-примеры)
- [🧪 Тестирование](#-тестирование)
- [🧹 Линтинг](#-линтинг)
- [🖥️ Совместимость](#️-совместимость)
- [📝 Замечания по проекту](#-замечания-по-проекту)
- [📚 CI/Статус](#-ciстатус)
- [📑 Оглавление (TOC)](#-оглавление-toc)

---

## 🗂️ Структура проекта

```text
my-ls-1/
├─ .github/
│   └─ workflows/
│   └─ ci.yml               # CI: тесты Linux/Windows, линты
├─ .golangci.yml            # конфиг golangci-lint
├─ go.mod                   # модуль Go
├─ main.go                  # точка входа, парсинг флагов, диспетчер
├─ main_test.go             # тесты для Linux/WSL
├─ main_windows_test.go     # тесты только для Windows
├─ details_common.go        # общие части форматирования вывода (-l)
├─ details_unix.go          # Unix-специфика (права, owner/group, time)
├─ details_windows.go       # Windows-специфика (атрибуты, owner)
├─ details_other.go         # заглушки для прочих платформ
├─ device_linux.go          # номера major/minor, blocks на Linux
├─ device_other.go          # заглушки для не-Unix платформ
├─ doc.go                   # краткое описание пакета
└─ README.md
```

---

## 🧑‍💻 Авторы
- Daniyar Abdrashitov (@dabdrash)
- Nazar Yestayev (@nyestaye)
- Sultan Yersultan (@syersult)