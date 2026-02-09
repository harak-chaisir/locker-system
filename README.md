# Locker System (Amazon Locker–Style) – Go

A complete, interview‑ready implementation of an **Amazon Locker–like system** written in **Go**, designed using clean Low‑Level Design (LLD) principles.

This project demonstrates how delivery agents can deposit packages into lockers and customers can securely retrieve them using **time‑bound, one‑time access codes**.

---

## ✨ Features

* 📦 Size‑based locker assignment (SMALL / MEDIUM / LARGE)
* 🔐 Secure, one‑time, expiring access codes
* 🔁 Locker auto‑release after pickup
* 🧠 Clean separation of concerns (Model / Store / Service)
* 🧪 Comprehensive unit tests (happy + failure paths)
* 🧵 Thread‑safe in‑memory storage
* 🎯 Interview‑grade Low Level Design

---

## 🏗️ Project Structure

```
locker-system/
│
├── cmd/
│   └── main.go              # Application entry point (demo run)
│
├── internal/
│   ├── model/               # Core domain entities
│   │   ├── enums.go
│   │   ├── locker.go
│   │   ├── package.go
│   │   └── access_code.go
│   │
│   ├── store/               # In-memory, thread-safe storage
│   │   └── memory_store.go
│   │
│   └── service/             # Business logic
│       ├── locker_service.go
│       └── locker_service_test.go
│
├── go.mod
└── README.md
```

---

## 🧠 System Design Overview

### Core Entities

#### Locker

Represents a physical locker.

* Size: SMALL, MEDIUM, LARGE
* Status: AVAILABLE, OCCUPIED
* Can hold at most one package

#### Package

Represents a delivery package.

* RequiredSize determines locker assignment
* Linked to a customer

#### AccessCode

Controls secure pickup.

* One‑time use
* Time‑bound expiration
* Mapped to a specific locker and package

---

## 🔄 Core Workflows

### 📦 Package Deposit Flow

1. Delivery agent submits a package
2. System finds an available locker of sufficient size
3. Locker is atomically assigned
4. Access code is generated with expiry
5. Access code is stored and shared with customer

### 🔑 Package Pickup Flow

1. Customer enters access code
2. System validates code (exists, not expired, not used)
3. Locker is opened
4. Package is retrieved
5. Locker is released
6. Access code is marked as used

---

## 🧪 Testing Strategy

Unit tests cover:

* ✅ Successful deposit & pickup
* ❌ No locker available
* ⏳ Expired access code
* 🔁 Access code reuse prevention

Tests are written using Go’s standard `testing` package and simulate time‑based behavior using short expiries.

Run all tests:

```bash
go test ./...
```

---

## 🚀 Running the Demo

Run the sample end‑to‑end flow:

```bash
go run cmd/main.go
```

Expected output:

```
📦 Package deposited
🔑 Access code: 483920
✅ Package picked up: PKG-101
```

---

## 🧵 Concurrency Considerations

* In‑memory storage is protected using `sync.Mutex`
* Locker assignment is atomic
* Prevents double allocation in concurrent scenarios

> For distributed systems, this design can be extended using **DB constraints** or **Redis‑based distributed locking**.

---

## 📈 Scalability & Extensions

This system can be extended to support:

* Multiple locker locations
* REST APIs (`/deposit`, `/pickup`)
* Persistent storage (SQL / NoSQL)
* Background jobs for expired package cleanup
* Distributed locking (Redis / etcd)
* Monitoring & metrics

---

## 🎯 Interview Talking Points

* Clean separation of responsibilities
* Business logic isolated in services
* Defensive error handling
* Time‑based security logic
* Strong unit test coverage
* Designed for extensibility

**Closing interview line:**

> “The system prioritizes correctness, security, and extensibility, while keeping the core logic testable and easy to reason about.”

---

## 📜 License

This project is for educational and interview‑preparation purposes.

Feel free to fork, extend, or adapt it for learning or demos.

---

## 🙌 Author

Built step‑by‑step with a focus on clarity, correctness, and real‑world design principles.
 (See <attachments> above for file contents. You may not need to search or read the file again.)
