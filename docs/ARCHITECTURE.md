# System Architecture

## Overview

The Food Delivery Order Processing Service follows an event-driven architecture where order events are generated independently, delivered through RabbitMQ, processed asynchronously by the Go backend, and stored in PostgreSQL. The backend also exposes a REST API for retrieving the latest state of all orders.

This architecture separates event production from event processing, allowing the system to process a continuous stream of events while keeping the API responsive.

---

# High-Level Architecture

```text
                     +---------------------------+
                     | Python Event Generator    |
                     +------------+--------------+
                                  |
                                  | Publish Events
                                  |
                                  ▼
                     +---------------------------+
                     | RabbitMQ Queue            |
                     | order.events              |
                     +------------+--------------+
                                  |
                                  | Consume Events
                                  |
                                  ▼
          +-----------------------------------------------+
          |           Go Backend Service                  |
          |-----------------------------------------------|
          | • RabbitMQ Consumer                           |
          | • Service Layer                               |
          | • Repository Layer                            |
          | • REST API (Gin)                              |
          +----------------------+------------------------+
                                 |
                                 | Store / Retrieve
                                 |
                                 ▼
                     +---------------------------+
                     | PostgreSQL                |
                     +---------------------------+
```

---

# System Components

## 1. Python Event Generator

The generator continuously creates randomized food order events and publishes them to RabbitMQ.

Supported events include:

- Order Creation
- Order Status Update
- Order Item Update

---

## 2. RabbitMQ

RabbitMQ acts as the message broker between the event generator and the backend.

Responsibilities:

- Receives order events
- Queues events for processing
- Delivers events to the Go consumer
- Supports asynchronous communication

---

## 3. Go Backend

The backend is responsible for:

- Consuming events
- Validating event payloads
- Applying business rules
- Updating PostgreSQL
- Serving REST API requests

---

## 4. PostgreSQL

PostgreSQL stores the latest state of every order and the associated order items.

It acts as the system of record for the application.

---

# Layered Architecture

The backend follows a layered architecture to separate responsibilities.

```text
REST API (Gin)
        │
        ▼
HTTP Handler
        │
        ▼
Service Layer
        │
        ▼
Repository Layer
        │
        ▼
PostgreSQL
```

### HTTP Handler

- Receives HTTP requests
- Validates request flow
- Formats JSON responses

### Service Layer

- Implements business logic
- Validates payloads
- Enforces status transitions
- Coordinates database operations

### Repository Layer

- Performs database operations using GORM
- Retrieves and updates order data
- Manages transactions where required

---

# Event Processing Flow

Every event passes through the following processing pipeline.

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
```

---

# Data Flow

1. The Python generator creates a food order event.
2. The event is published to the `order.events` RabbitMQ queue.
3. The Go consumer receives the event.
4. The event payload is validated.
5. Duplicate events are detected using processed event tracking.
6. Business logic is executed by the service layer.
7. Repository methods update PostgreSQL.
8. The event is acknowledged.
9. Clients retrieve the latest order state through the REST API.

---

# Database Design

The backend stores data in PostgreSQL using GORM.

Primary entities include:

- Orders
- Order Items
- Processed Events

The separation of processed events allows the service to detect duplicate messages and maintain idempotent event processing.

---

# Component Responsibilities

| Component | Responsibility |
|-----------|----------------|
| Python Generator | Generates random food order events |
| RabbitMQ | Transfers events asynchronously |
| Consumer | Receives and validates events |
| Service Layer | Applies business rules |
| Repository Layer | Performs database operations |
| PostgreSQL | Stores latest order state |
| REST API | Returns latest order information |

---

# Why This Architecture?

This architecture provides several advantages:

- Loose coupling between producer and consumer
- Continuous asynchronous event processing
- Clear separation of responsibilities
- Easier testing and maintenance
- Reliable message handling
- Scalable backend design

---

# Summary

The Food Delivery Order Processing Service uses an event-driven architecture with RabbitMQ, PostgreSQL, and a layered Go backend. This design enables continuous event processing while maintaining a clean separation between event generation, business logic, data persistence, and API access.