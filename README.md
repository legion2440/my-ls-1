## 📦 my-ls

Минималистичная реализация `ls` на Go. Поддерживает подмножество флагов и корректно работает в WSL/Linux и Windows.

**Поддержаны флаги:** `-a`, `-l`, `-R`, `-r`, `-t`, `-F`/`--classify`, `--color[=none|auto|always]`
**Цвета:** упрощенная поддержка (dir/link/exec) через `LS_COLORS` + fallback.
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
- 🎨 Цветной вывод (опционально): `--color=auto|always` для каталогов/симлинков/исполняемых.
- 🏷️ Индикаторы типов (`-F`/`--classify`): добавляет суффиксы `/`, `@`, `*` к именам (dir/link/exec).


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
go test ./...

# полный прогон без кеша, с проверкой data race
go test -race -count=1 ./...

# быстрый прогон отдельных сценариев (пример)
go test -run TestSymlinkTrailingSlash -v
```

- Linux: тесты сравнивают вывод `my-ls` с системным `ls` для набора кейсов (интеграционная проверка поведения).
- Windows: есть набор smoke-тестов, которые не зависят от внешнего `ls` и проверяют базовые флаги и сортировки.

### Цвета (--color)

WSL/Linux:
```bash
export LS_COLORS='di=01;34:ln=01;36:ex=01;32'

# always - цвета всегда (даже в pipe)
./my-ls --color=always .

# auto - цвета только если stdout это TTY (в pipe отключатся)
./my-ls --color=auto . | cat -v | head -n 5
```

Windows (Git Bash):
```bash
export LS_COLORS='di=01;34:ln=01;36:ex=01;32'
./my-ls.exe --color=always .
./my-ls.exe --color=auto . | cat -v | head -n 5
```

Примечание: cat -v показывает ANSI-коды как ^[[... (это норм, так проще проверить, что коды реально вставляются).

### Проверка -F/--classify

WSL/Linux:
```bash
tmp=$(mktemp -d)
cd "$tmp"

mkdir d
touch a
printf '#!/bin/sh\necho hi\n' > x
chmod +x x
ln -s a l

/path/to/my-ls -F .
/path/to/my-ls -l -F .
```
Ожидаемо:
short: a, d/, l@, x*
long: d/, l@ -> a, x*


## 🧹 Линтинг

Локально:
```bash
golangci-lint run
```

CI использует `golangci-lint` (см. `.golangci.yml`). Рекомендуется Go >= 1.24.


## 🖥️ Совместимость

- **WSL/Linux:** проверено на Ubuntu (WSL).
- **Windows:** проверено на MSYS2/Git Bash и PowerShell.


## 📝 Замечания по проекту

- Файлы с суффиксами `_windows.go`, `_unix.go`, `_linux.go` компилируются по build tags и подключаются только на соответствующей платформе.


## 📚 CI/Статус

Файл workflow: `.github/workflows/ci.yml`  

```
[![CI](https://github.com/nyestaye/my-ls-1/actions/workflows/ci.yml/badge.svg)](https://github.com/nyestaye/my-ls-1/actions/workflows/ci.yml)
```

---

## ➕ Дополнительно

### Упрощенные цвета

Реализована минимальная поддержка цветов, только для 3 типов:
- `di` (directory)
- `ln` (symlink)
- `ex` (executable)

Цвета берутся из переменной окружения `LS_COLORS` (используются только ключи `di/ln/ex`).
Если `LS_COLORS` не задана или ключ отсутствует, используется fallback:
- `di=01;34`
- `ln=01;36`
- `ex=01;32`

### Поведение --color

- `--color=none` - никогда не выводить ANSI-коды (значение по умолчанию).
- `--color=auto` - выводить цвета только если stdout это терминал (TTY).
- `--color=always` - выводить цвета всегда (включая pipe/redirect).

### Примечание про WSL (/mnt/*)

В WSL на путях вида `/mnt/d/...` права файлов могут выглядеть как `rwx` (drvfs/metadata нюансы).
В таком случае обычные файлы могут определяться как executable и получать суффикс `*` (при `-F`) и/или цвет `ex` (при `--color`).
Для "обычного" поведения удобнее держать проект в файловой системе WSL (например `~/projects/...`).

### Дополнительные флаги

В рамках бонусной части добавлен флаг, которого нет в тексте задания:

- `-F` / `--classify` - добавляет индикаторы типов к именам:
  - directory -> `/`
  - symlink -> `@`
  - executable -> `*`

По умолчанию (без `-F`) вывод не меняется.

---

## 🗂️ Структура проекта

```text
my-ls-1/
├─ .github/
│   └─ workflows/
│      └─ ci.yml            # CI: тесты Linux/Windows, линты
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
- [➕ Дополнительно](#-дополнительно)
- [🗂️ Структура проекта](#️-структура-проекта)

---

## 🧑‍💻 Авторы
- Daniyar Abdrashitov (@dabdrash)
- Nazar Yestayev (@nyestaye)
- Sultan Yersultan (@syersult)