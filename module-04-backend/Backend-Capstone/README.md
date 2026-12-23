# Addis Eats — Backend Capstone

A Go REST API backend for **Addis Eats**, a food delivery application. This project is developed as part of the IBT College Canada CodeOps Full Stack Software Development program.

This submission consolidates the backend implementation completed through **Module 4, Day 65**.

## Project Overview

Addis Eats provides backend functionality for customers, restaurants, and couriers. The API supports authentication, menu management, food orders, image uploads, authorization, security middleware, and asynchronous notifications.

The project is organized into a modular Go application with HTTP handlers, domain packages, storage interfaces, middleware, and automated tests.

## Technology Stack

- **Language:** Go 1.27.5
- **HTTP:** Go standard library `net/http`
- **Authentication:** JWT
- **API documentation:** Swagger / OpenAPI 2.0
- **Validation:** Custom validation package
- **Image handling:** Go image packages, including WebP support
- **Notifications:** Notification interface, templates, MIME messages, SMTP integration
- **Local email testing:** MailHog and Docker Compose
- **Testing:** Go testing package and race detector

## Project Structure

```text
Backend-Capstone/
├── cmd/
│   └── api/                 # HTTP application, handlers and middleware
├── data/
│   └── dishes.json          # Dish data
├── docs/                    # Generated Swagger documentation
├── internal/
│   ├── auth/                # Authentication and token management
│   ├── delivery/            # Delivery fee calculations
│   ├── menu/                # Dish domain and storage
│   ├── notify/              # Notifications, templates and outbox
│   ├── order/               # Order domain and storage
│   ├── storage/             # Local file storage
│   ├── upload/               # Image upload validation
│   ├── user/                # User domain and in-memory store
│   └── validator/           # Input validation
├── compose.yaml             # MailHog development service
├── go.mod
├── go.sum
├── README.md
└── requests.http            # API request examples
