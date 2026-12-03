# 🕷️ FunPay Crawler & Telegram Bot

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg?style=flat-square)](https://opensource.org/licenses/Apache-2.0)
[![Telegram](https://img.shields.io/badge/Telegram-Bot-2CA5E0?style=flat-square&logo=telegram)](https://t.me/)

Набор инструментов на Go для мониторинга FunPay и отправки уведомлений через Telegram-бота. Проект состоит из двух независимых модулей:
1. **`grab.go`** — краулер, собирающий данные.
2. **`bot.go`** — Telegram-бот, обрабатывающий команды и отправляющий уведомления.

## ✨ Возможности
- Парсинг данных с FunPay.
- Удобный Telegram-бот для взаимодействия.
- Гибкая настройка через переменные окружения (`.env`).
- Легкая сборка в один исполняемый файл (без внешних зависимостей).

## 🚀 Быстрый старт

### 1. Клонирование и установка
Убедитесь, что у вас установлен [Go](https://go.dev/doc/install) версии 1.21 или выше.

```bash
git clone https://github.com/SweetEnigmaChain/FunPay-Crayler.git
cd FunPay-Crayler
go mod download
