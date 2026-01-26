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

> На Linux/macOS, если используется raw ICMP, может понадобиться запуск с правами администратора:
>
> ```bash
> sudo ./amazingnetwork
> ```

---


### Готовые бинарники (не требуется сборка)

Если не хочется собирать проект вручную:

Linux (x86-64)

```bash
# Скачуем бинарник
curl -LO https://github.com/illya1122/amazingnetwork/releases/download/v6.0/amazingnetwork-linux

# Видаем права
chmod +x amazingnetwork-linux

# Запуск
./amazingnetwork-linux
```

Linux aarch64

```bash
# Скачуем бинарник
curl -LO https://github.com/illya1122/amazingnetwork/releases/download/v6.0/amazingnetwork-linux-aarch64

# Видаем права
chmod +x amazingnetwork-linux-aarch64

# Запуск
./amazingnetwork-linux-aarch64
```

Termux

```bash
# Скачуем бинарник
curl -LO https://github.com/illya1122/amazingnetwork/releases/download/v6.0/amazingnetwork-termux

# Видаем права
chmod +x amazingnetwork-termux

# Запуск
./amazingnetwork-termux
```

Mac os 

```bash
# Скачуем бинарник
curl -LO https://github.com/illya1122/amazingnetwork/releases/download/v6.0/amazingnetwork-macos

# Видаем права
chmod +x amazingnetwork-macos

# Запуск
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
