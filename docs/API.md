# API Documentation

## Table of Contents

- [Overview](#overview)
- [Base URL](#base-url)
- [Authentication](#authentication)
- [API Summary](#api-summary)
- [Endpoints](#endpoints)
  - [Health Check](#1-health-check)
  - [List Orders](#2-list-orders)
- [Response Models](#response-models)
- [HTTP Status Codes](#http-status-codes)
- [Notes](#notes)

## Overview

The Food Delivery Order Processing Service exposes a simple REST API for monitoring the application and retrieving the latest state of all food orders.

The API is built using the Gin web framework and returns JSON responses.

---

## Base URL

```
http://localhost:8080
```

---

## Authentication

This API does not require authentication.

---

## API Summary

| Method | Endpoint | Description |
|---------|----------|-------------|
| GET | /health | Returns the health status of the application |
| GET | /orders | Returns the latest state of all food orders |

---

# Endpoints

## 1. Health Check

Checks whether the backend service is running and connected to its dependencies.

### Endpoint

```http
GET /health
```

### Success Response

**Status Code**

```
200 OK
```

**Response Body**

```json
{
  "status": "healthy",
  "database": "connected",
  "rabbitmq": "connected"
}
```

---

## 2. List Orders

Returns the latest state of every order currently stored in PostgreSQL.

### Endpoint

```http
GET /orders
```

### Success Response

**Status Code**

```
200 OK
```

### Response Body

```json
[
  {
    "orderId": "ORD-1001",
    "customerId": "CUST-101",
    "restaurantId": "REST-20",
    "status": "Preparing",
    "lastUpdated": "2026-07-18T10:15:30Z",
    "items": [
      {
        "itemId": "ITEM-1",
        "qty": 2
      },
      {
        "itemId": "ITEM-2",
        "qty": 1
      }
    ]
  }
]
```

If no orders exist, the API returns an empty array.

```json
[]
```

---

### Error Response

**Status Code**

```
500 Internal Server Error
```

```json
{
  "error": "failed to fetch orders"
}
```

---

# Response Models

## Order

| Field | Type | Description |
|--------|------|-------------|
| orderId | string | Unique order identifier |
| customerId | string | Customer identifier |
| restaurantId | string | Restaurant identifier |
| status | string | Current order status |
| lastUpdated | timestamp | Time of the latest update |
| items | array | List of ordered items |

---

## Item

| Field | Type | Description |
|--------|------|-------------|
| itemId | string | Item identifier |
| qty | integer | Quantity ordered |

---

# HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 OK | Request processed successfully |
| 500 Internal Server Error | Failed to retrieve orders |

---

# Notes

- All responses are returned in JSON format.
- The `/orders` endpoint always returns the latest persisted state of each order.
- Order data is retrieved from PostgreSQL.
- The API is read-only; order creation and updates occur through RabbitMQ event processing.