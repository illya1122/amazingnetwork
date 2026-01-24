# AmazingNetwork

**AmazingNetwork** — инструмент для сканирования сети, мониторинга хостов и отображения информации о подключениях.  
Проект написан на **Go** и кроссплатформенный: **Linux / macOS / Windows**.  
Простой, быстрый и лёгкий — можно запускать сразу через готовые бинарники или собирать из исходников.

---

## Особенности

- Сканирование сети и проверка доступности хостов (`ping`/ICMP)  
- Настраиваемый вывод в терминал  
- Кроссплатформенная поддержка: Linux, macOS, Windows  
- Лёгкий и быстрый  
- Работает без необходимости установки Go для конечного пользователя (через бинарники)  

---

## Установка и сборка

### Linux / macOS

```bash
# Клонируем репозиторий
git clone https://github.com/illya1122/amazingnetwork.git
cd amazingnetwork

# Сборка
go build -o amazingnetwork

# Запуск
./amazingnetwork
````

> ⚠️ На Linux/macOS, если используется raw ICMP, может понадобиться запуск с правами администратора:
>
> ```bash
> sudo ./amazingnetwork
> ```

---

### Windows

```powershell
# Клонируем репозиторий
git clone https://github.com/illya1122/amazingnetwork.git
cd amazingnetwork

# Сборка под Windows
GOOS=windows GOARCH=amd64 go build -o amazingnetwork.exe

# Запуск
.\amazingnetwork.exe
```

---

### Готовые бинарники (не требуется сборка)

Если не хочется собирать проект вручную:

1. Перейдите на вкладку **Releases** на GitHub.
2. Скачайте бинарник для вашей ОС:

   * Linux: `amazingnetwork-linux`
   * macOS: `amazingnetwork-macos`
   * Windows: `amazingnetwork-windows.exe`
3. На Linux сделайте бинарник исполняемым и запустите:

```bash
chmod +x amazingnetwork-linux
./amazingnetwork-linux
```
4. На Mac os сделайте бинарник исполняемым и запустите:

```bash
chmod +x amazingnetwork-macos
./amazingnetwork-macos
```

Теперь программа готова к использованию сразу.

---

## Лицензия

Проект распространяется под лицензией **MIT**. Подробности см. [LICENSE](LICENSE).

---

## Контакты

Автор: Illya Sakalo
GitHub: [illya1122](https://github.com/illya1122)
