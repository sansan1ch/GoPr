# 📋 Todo API

[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://golang.org)
[![Swagger](https://img.shields.io/badge/swagger-2.0-brightgreen.svg)](https://swagger.io)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> 🎯 Простой и надёжный REST API для управления списком задач (Todo List) с полной Swagger-документацией.

## 📖 Оглавление

- [О проекте](#-о-проекте)
- [Функционал](#-функционал)
- [Технологии](#-технологии)
- [Установка и запуск](#-установка-и-запуск)
- [Использование API](#-использование-api)
- [Структура проекта](#-структура-проекта)
- [Тестирование](#-тестирование)
- [Вклад в проект](#-вклад-в-проект)
- [Лицензия](#-лицензия)
- [Контакты](#-контакты)

## ✨ О проекте

Todo API — это полнофункциональный RESTful сервис для создания, чтения, обновления и удаления задач (CRUD). Проект разработан с соблюдением лучших практик Go и включает:

- ✅ Полную Swagger 2.0 документацию с интерактивным UI
- ✅ Валидацию входных данных
- ✅ Обработку ошибок в едином формате
- ✅ Поддержку пагинации и фильтрации
- ✅ Безопасность через API-ключи (Bearer Token)

## 🚀 Функционал

| Метод | Эндпоинт | Описание | Аутентификация |
|-------|----------|----------|---------------|
| `GET` | `/api/v1/todos` | Получить список задач | ✅ |
| `GET` | `/api/v1/todos/:id` | Получить задачу по ID | ✅ |
| `POST` | `/api/v1/todos` | Создать новую задачу | ✅ |
| `PUT` | `/api/v1/todos/:id` | Обновить задачу | ✅ |
| `DELETE` | `/api/v1/todos/:id` | Удалить задачу | ✅ |

## 🛠 Технологии

- **Язык**: Go 1.21+
- **Фреймворк**: Gin / Echo / Chi (на выбор)
- **Документация**: Swagger 2.0 via [swaggo/swag](https://github.com/swaggo/swag)
- **Валидация**: go-playground/validator
- **Логирование**: zap / logrus
- **Конфигурация**: viper / envconfig

## 📦 Зависимости

```bash
# Основные зависимости
go get -u github.com/gin-gonic/gin
go get -u github.com/swaggo/swag/cmd/swag
go get -u github.com/swaggo/gin-swagger
go get -u github.com/swaggo/files

# Опциональные (рекомендуемые)
go get -u github.com/go-playground/validator/v10
go get -u go.uber.org/zap
go get -u github.com/spf13/viper