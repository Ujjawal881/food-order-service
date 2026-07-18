import random
import time
import uuid
from datetime import datetime, UTC

import requests
from faker import Faker

from publisher import Publisher
from config import EVENT_RATE_SECONDS

fake = Faker()
publisher = Publisher()

API_URL = "http://localhost:8080/orders"

# Valid state transitions
VALID_TRANSITIONS = {
    "Received": ["Preparing", "Cancelled"],
    "Preparing": ["Complete", "Cancelled"],
    "Complete": [],
    "Cancelled": [],
}


def get_existing_orders():
    try:
        response = requests.get(API_URL, timeout=3)

        if response.status_code == 200:
            return response.json()

    except Exception:
        pass

    return []


def create_order_event():
    return {
        "eventId": str(uuid.uuid4()),
        "eventType": "order.create",
        "timestamp": datetime.now(UTC).isoformat(),
        "payload": {
            "customerId": str(uuid.uuid4()),
            "restaurantId": str(uuid.uuid4()),
            "items": [
                {
                    "itemId": str(uuid.uuid4()),
                    "qty": random.randint(1, 5),
                }
                for _ in range(random.randint(1, 4))
            ],
        },
    }


def status_update_event(order):
    current_status = order["status"]

    allowed = VALID_TRANSITIONS.get(current_status, [])

    if not allowed:
        return None

    return {
        "eventId": str(uuid.uuid4()),
        "eventType": "order.update.status",
        "timestamp": datetime.now(UTC).isoformat(),
        "payload": {
            "orderId": order["orderId"],
            "status": random.choice(allowed),
        },
    }


def items_update_event(order_id):
    return {
        "eventId": str(uuid.uuid4()),
        "eventType": "order.update.items",
        "timestamp": datetime.now(UTC).isoformat(),
        "payload": {
            "orderId": order_id,
            "items": [
                {
                    "itemId": str(uuid.uuid4()),
                    "qty": random.randint(1, 5),
                }
                for _ in range(random.randint(1, 4))
            ],
        },
    }


print("🚀 Generator Started")

try:
    while True:

        orders = get_existing_orders()

        # Create a new order
        if not orders or random.random() < 0.4:

            event = create_order_event()
            publisher.publish(event)

            print("Published:", event["eventType"])

            # Allow backend to persist the new order
            time.sleep(1)

        else:

            # Orders that can still move to another state
            active_orders = [
                order
                for order in orders
                if VALID_TRANSITIONS.get(order["status"])
            ]

            # 50% status update, 50% items update
            if active_orders and random.random() < 0.5:

                order = random.choice(active_orders)

                event = status_update_event(order)

            else:

                order = random.choice(orders)

                event = items_update_event(order["orderId"])

            publisher.publish(event)

            print(
                "Published:",
                event["eventType"],
                "->",
                order["orderId"],
            )

        time.sleep(EVENT_RATE_SECONDS)

except KeyboardInterrupt:
    print("\nStopping generator...")

finally:
    publisher.close()