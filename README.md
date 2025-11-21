
# ☕ hot-coffee

A **coffee shop management system** built in Go.
This project implements a backend REST API for managing **orders, menu items, and inventory**, following a clean, layered architecture.

---

## Key features

* REST API design
* JSON data handling
* Logging with `log/slog`
* Layered software architecture
* Basic software design principles

---

## 🧩 Overview

`hot-coffee` simulates the backend of a coffee shop.
It allows you to:

* **Manage Orders** – Create, update, close, and delete orders.
* **Oversee Inventory** – Track and update ingredient stock levels.
* **Maintain Menu** – Add, edit, or remove menu items and their ingredients.
* **Generate Reports** – Calculate total sales and identify popular items.

All data is persisted in **local JSON files**, and the system follows a **three-layered architecture**:

```
hot-coffee/
├── cmd/               # Application entry point
├── internal/
│   ├── handler/       # HTTP handlers (Presentation Layer)
│   ├── service/       # Business logic (Service Layer)
│   ├── dal/           # Data access (Repository Layer)
│   └── ...
├── models/            # Data models
└── data/              # JSON storage (orders.json, menu_items.json, inventory.json)
```

---


## 🚀 Build & Run

```sh
# Build
go build -o hot-coffee ./cmd

# Run with defaults
./hot-coffee

# Custom port and data directory
./hot-coffee --port 8080 --dir ./data
```

### Usage

```sh
./hot-coffee --help
  -dir string
        Path to the directory (default "./data")
  -help
        Show this screen
  -port string
        Port number (default "8080")
```

---

## 📡 Endpoints

| Method   | Endpoint                 | Description                   |
| -------- | ------------------------ | ----------------------------- |
| `POST`   | `/orders`                | Create new order              |
| `GET`    | `/orders`                | Retrieve all orders           |
| `GET`    | `/orders/{id}`           | Retrieve specific order       |
| `PUT`    | `/orders/{id}`           | Update order                  |
| `DELETE` | `/orders/{id}`           | Delete order                  |
| `POST`   | `/orders/{id}/close`     | Close order                   |
| `POST`   | `/menu`                  | Add new menu item             |
| `GET`    | `/menu`                  | Retrieve all menu items       |
| `GET`    | `/menu/{id}`             | Retrieve specific menu item   |
| `PUT`    | `/menu/{id}`             | Update menu item              |
| `DELETE` | `/menu/{id}`             | Delete menu item              |
| `POST`   | `/inventory`             | Add inventory item            |
| `GET`    | `/inventory`             | Retrieve all inventory items  |
| `GET`    | `/inventory/{id}`        | Retrieve specific inventory   |
| `PUT`    | `/inventory/{id}`        | Update inventory item         |
| `DELETE` | `/inventory/{id}`        | Delete inventory item         |
| `GET`    | `/reports/total-sales`   | Get total sales report        |
| `GET`    | `/reports/popular-items` | Get popular menu items report |


---

## 👨‍💻 Creatorsp

- **[Aiya Zhakupova](https://platform.alem.school/git/aizhakupo)**

- **[Amina Yerdes](https://platform.alem.school/git/amyerdes)**

