# 🍔 Food Delivery Order Processing Service

An event-driven backend service built with Go, RabbitMQ, PostgreSQL, and Gin.

![Go](https://img.shields.io/badge/Go-1.26-blue)
![Gin](https://img.shields.io/badge/Gin-REST_API-green)
![RabbitMQ](https://img.shields.io/badge/RabbitMQ-Message_Broker-orange)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-blue)


## Table of Contents

- [Project Overview](#project-overview)
- [Key Features](#key-features)
- [System Architecture](#system-architecture)
- [Technology Stack](#technology-stack)
- [Project Structure](#project-structure)
- [How the System Works](#how-the-system-works)
- [Prerequisites](#prerequisites)
- [Installation & Setup](#installation--setup)
- [Running the Application](#running-the-application)
- [API Overview](#api-overview)
- [Documentation](#documentation)
- [Assignment Requirements Covered](#assignment-requirements-covered)
- [Future Improvements](#future-improvements)


## Project Overview

The Food Delivery Order Processing Service is an event-driven backend application developed in Go that processes food order events in real time. The system continuously consumes events from RabbitMQ, updates the latest order state in PostgreSQL, and exposes a REST API to retrieve order information.

The application simulates how modern food delivery platforms handle a continuous stream of order updates. Instead of processing requests synchronously, order events are published to a message queue and processed asynchronously by the backend. This approach improves reliability, keeps the producer and consumer independent, and allows the system to process events continuously.

The project was developed as part of the **Vaurd Backend Engineering Assignment** to demonstrate event-driven architecture, asynchronous message processing, REST API development, database persistence, and clean backend design using Go.

## Key Features

- **Event-Driven Architecture**
  - Processes food order events asynchronously using RabbitMQ.
  - Supports continuous event consumption without blocking API requests.

- **Order Event Processing**
  - Handles order creation, status updates, and item updates.
  - Maintains the latest state of every order in the database.

- **Business Rule Validation**
  - Validates incoming event payloads before processing.
  - Enforces valid order status transitions to maintain data consistency.
  - Rejects invalid events without affecting the system.

- **Reliable Event Processing**
  - Prevents duplicate event processing using event ID tracking.
  - Uses appropriate RabbitMQ ACK/NACK strategies based on the type of error.
  - Ensures failed transient operations can be retried safely.

- **Database Persistence**
  - Stores order and order item information in PostgreSQL.
  - Uses GORM for database operations and database transactions to ensure consistent order creation.

- **REST API**
  - Provides endpoints to retrieve the latest order information.
  - Includes a health check endpoint for service monitoring.

- **Clean Project Architecture**
  - Follows a layered architecture with API, Service, Repository, and Database layers.
  - Separates business logic, data access, and message processing for better maintainability.

- **Structured Logging**
  - Uses Zap for structured logging to simplify debugging and monitoring.

## System Architecture

The application follows an event-driven architecture where order events are generated independently and processed asynchronously by the backend service. RabbitMQ acts as the communication layer between the event generator and the backend, while PostgreSQL stores the latest state of every order.

```text
                           +-------------------------+
                           |   Python Event Generator|
                           +-----------+-------------+
                                       |
                                       | Publish Events
                                       |
                                       v
                            +----------------------+
                            |      RabbitMQ        |
                            |   order.events Queue |
                            +----------+-----------+
                                       |
                                       | Consume Events
                                       |
                                       v
                     +--------------------------------------+
                     |        Go Backend Service            |
                     |--------------------------------------|
                     | • RabbitMQ Consumer                  |
                     | • Service Layer                      |
                     | • Repository Layer                   |
                     | • REST API (Gin)                     |
                     +----------------+---------------------+
                                      |
                                      | Store & Retrieve
                                      |
                                      v
                             +--------------------+
                             |    PostgreSQL      |
                             +--------------------+
```

The Python event generator acts as the producer, RabbitMQ serves as the message broker, and the Go backend consumes, validates, and processes events through a layered architecture consisting of the Consumer, Service, and Repository layers. PostgreSQL stores the latest state of every order, while clients interact with the system through the REST API.


## Technology Stack

| Category | Technology | Purpose |
|----------|------------|---------|
| Programming Language | Go 1.26 | Backend application development |
| Web Framework | Gin | REST API development |
| Message Broker | RabbitMQ | Asynchronous event communication |
| Database | PostgreSQL 17 | Persistent storage for orders and processed events |
| ORM | GORM | Database access and transaction management |
| Event Generator | Python | Generates order events for testing the system |
| Logging | Zap | Structured application logging |
| Configuration | godotenv | Loads environment variables from `.env` |
| Containerization | Docker & Docker Compose | Runs PostgreSQL and RabbitMQ locally |
| Version Control | Git & GitHub | Source code management |

## Project Structure

```text
food-order-service/
│
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
│
├── docs/
│   ├── API.md                   # API documentation
│   ├── ARCHITECTURE.md          # System architecture
│   └── DESIGN.md               # Design decisions
│
├── generator/                  # Python event generator
│   ├── generator.py
│   ├── publisher.py
│   ├── config.py
│   └── requirements.txt
│
├── internal/
│   ├── api/                    # HTTP handlers and routes
│   ├── config/                 # Configuration loading
│   ├── consumer/               # RabbitMQ consumer
│   ├── database/               # PostgreSQL connection
│   ├── events/                 # Event definitions
│   ├── logger/                 # Zap logger
│   ├── models/                 # Database models
│   ├── queue/                  # RabbitMQ connection
│   ├── repository/             # Database operations
│   └── service/                # Business logic
│
├── tests/                      # Test files
│
├── docker-compose.yml          # PostgreSQL & RabbitMQ
├── go.mod                      # Go dependencies
└── README.md
```

## How the System Works

The application follows an event-driven workflow where food order events are generated, processed asynchronously, and stored in the database. The REST API always returns the latest state of each order.

### Step 1: Generate an Event

The Python event generator creates different types of order events, such as:

- Order Creation
- Order Status Update
- Order Item Update

Each event is published to the **RabbitMQ** queue.


### Step 2: Consume the Event

The Go backend continuously listens to the `order.events` queue.

When a new message arrives, the consumer immediately receives it for processing.


### Step 3: Validate the Event

Before any business logic is executed, the application validates:

- Event structure
- Required fields
- Event payload

Invalid events are rejected and are not processed further.


### Step 4: Check for Duplicate Events

Each event contains a unique Event ID.

Before processing, the application checks whether the event has already been handled.

If the event is found in the processed events table, it is acknowledged and ignored. This prevents duplicate updates caused by message retries.


### Step 5: Process the Business Logic

Depending on the event type, the service performs one of the following operations:

- Create a new order
- Update the order status
- Update the order items

Business rules, such as valid status transitions and payload validation, are enforced before any database changes are made.


### Step 6: Update PostgreSQL

Once validation succeeds, the latest order information is stored in PostgreSQL.

For order creation, the application uses a database transaction to ensure that both the order and its items are saved successfully.


### Step 7: Acknowledge the Message

After the event has been processed successfully, it is marked as processed and acknowledged to RabbitMQ.

This removes the message from the queue and prevents it from being processed again.


### Step 8: Retrieve Order Information

Clients can retrieve the latest state of all orders through the REST API.

The API always returns the current data stored in PostgreSQL.

### Event Processing Flow

```text
    Python Generator
        │
        ▼
    RabbitMQ Queue
        │
        ▼
    Go Consumer
        │
        ▼
    Validate Event
        │
        ▼
    Check Processed Event
        │
        ▼
    Service Layer
        │
        ▼
    Repository Layer
        │
        ▼
    PostgreSQL
        │
        ▼
    ACK / NACK
        │
        ▼
    REST API (/orders)
```

## Prerequisites

Before running the project, make sure the following software is installed on your system:

| Software | Version |
|----------|---------|
| Go | 1.26 or later |
| Python | 3.10 or later |
| Docker | Latest |
| Docker Compose | Latest |
| Git | Latest |

You should also have the following services available:

- PostgreSQL (started using Docker Compose)
- RabbitMQ with Management Plugin (started using Docker Compose)

## Installation & Setup

### 1. Clone the Repository

```bash
git clone https://github.com/Ujjawal881/food-order-service.git
cd food-order-service
```

### 2. Start PostgreSQL and RabbitMQ

```bash
docker compose up -d
```

This starts:

- PostgreSQL
- RabbitMQ Management Server

RabbitMQ Management UI:

```
http://localhost:15672
```

Username:

```
guest
```

Password:

```
guest
```

### 3. Configure Environment Variables

Create a `.env` file in the project root and configure the required environment variables.

Example:

```env
APP_NAME=Food Order Service
APP_ENV=development
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=food_orders
DB_SSLMODE=disable

RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest
QUEUE_NAME=order.events
```

## Running the Application

### Start the Go Backend

```bash
go run cmd/server/main.go
```

The backend starts on:

```
http://localhost:8080
```

---

### Start the Python Event Generator

Navigate to the generator directory:

```bash
cd generator
```

Create a Python virtual environment:

```bash
python3 -m venv .venv
```

Activate the virtual environment:

**macOS / Linux**

```bash
source .venv/bin/activate
```

**Windows**

```powershell
.venv\Scripts\activate
```

Install the required dependencies:

```bash
pip install -r requirements.txt
```

Run the generator:

```bash
python generator.py
```

The generator continuously publishes randomized order events to RabbitMQ.

### Verify the Application

Health Check:

```bash
curl http://localhost:8080/health
```

Retrieve Orders:

```bash
curl http://localhost:8080/orders
```

## API Overview

| Method | Endpoint | Description |
|---------|----------|-------------|
| GET | `/health` | Checks whether the application is running |
| GET | `/orders` | Returns the latest state of all orders |

For detailed API documentation, see:

[API Documentation](docs/API.md)

## Documentation

Detailed documentation for the project is available in the `docs` directory.

| Document | Description |
|----------|-------------|
| [API Documentation](docs/API.md) | REST API reference |
| [Architecture Documentation](docs/ARCHITECTURE.md) | System architecture and event flow |
| [Design Documentation](docs/DESIGN.md) | Design decisions, trade-offs, and implementation details |

## Assignment Requirements Covered

This implementation satisfies the core requirements of the Vaurd Backend Engineering Assignment, including:

- Continuous event consumption using RabbitMQ
- Processing of order creation, status update, and item update events
- PostgreSQL persistence for order data
- REST API to retrieve the latest order information
- Event validation before processing
- Idempotent event handling using processed event tracking
- Business rule validation for order status transitions


## Future Improvements

Some possible enhancements for future versions include:

- Support pagination and filtering in the Orders API.
- Add automated unit and integration tests.
- Add metrics and monitoring using Prometheus and Grafana.
- Implement authentication and authorization.
- Add Dead Letter Queue (DLQ) support for failed events.
- Containerize the Go backend and Python event generator.
- Deploy the application using Kubernetes or a cloud platform.
- Add support for multiple RabbitMQ consumers to improve throughput.