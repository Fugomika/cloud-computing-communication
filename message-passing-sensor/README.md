# Message Passing Sensor

This project demonstrates a simple publish/subscribe pattern built with ZeroMQ. The application is split into two services:

- **Publisher** (`publisher/pub.py`): generates random temperature and humidity readings and publishes them on the `SENSOR` topic.
- **Subscriber** (`subscriber/sub.py`): subscribes to the `SENSOR` topic and prints every message it receives.

Both services are containerised so that the full system can be run easily with Docker Compose.

## Prerequisites

- Docker and Docker Compose installed.
- (Optional) Python 3.11 and the `pyzmq` package if you want to run the scripts locally without Docker.

## Running with Docker Compose

1. Open a terminal in the `message-passing-sensor` directory.
2. Build and start the services in detached mode:

   ```bash
   docker compose -p message-passing up --build -d
   ```

3. Watch the logs when needed:

   ```bash
   docker compose -p message-passing logs -f
   ```

4. Stop and remove the stack when you are done:

   ```bash
   docker compose -p message-passing down
   ```

## Running Locally (Optional)

1. Install the dependency:

   ```bash
   pip install pyzmq
   ```

2. Launch the publisher and subscriber from two different terminals in their respective directories:

   ```bash
   # Terminal 1
   python pub.py

   # Terminal 2
   python sub.py
   ```

   Both scripts use port `12345` by default, so make sure nothing else is bound to that port.

## Directory Structure

- `publisher/`: Publisher source code and Dockerfile.
- `subscriber/`: Subscriber source code and Dockerfile.
- `docker-compose.yml`: Orchestration definition for both services.

## Notes

- The `MODE` environment variable selects the connection/bind address. The Dockerfiles set `MODE=docker`, while the scripts default to `local`; adjust as needed when running outside containers.
- The publisher sends a message every 60 seconds. Update `publisher/pub.py` if you need a different interval.
