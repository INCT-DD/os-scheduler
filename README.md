
# GoScheduler

GoScheduler is a robust, distributed scheduling system written in Go. It orchestrates and processes scheduled tasks using a microservices architecture, leveraging MongoDB, RabbitMQ, and Redis for persistence, messaging, and caching.

```
goscheduler/
├── api/
│   ├── config/
│   ├── handlers/
│   ├── models/
│   │   ├── scheduler/
│   │   └── spec/
│   ├── repo/
│   │   ├── scheduler/
│   │   └── spec/
│   ├── Dockerfile
│   └── main.go
├── apidoc/
│   ├── config/
│   ├── web/
│   │   ├── index.html
│   │   └── api.scheduler.yaml
│   ├── Dockerfile
│   └── main.go
├── docs/
│   ├── postman/
│   └── swagger/
├── nginx/
├── sdk/
│   ├── config/
│   ├── connects/
│   ├── crypt/
│   ├── env/
│   ├── errors/
│   ├── fmts/
│   ├── glogs/
│   ├── middleware/
│   ├── mongo/
│   │   └── conn/
│   ├── rabbitmq/
│   │   └── v1/
│   └── redis/
│       └── v2/
├── worker/
│   ├── config/
│   ├── scheduler.process/
│   ├── Dockerfile
│   └── main.go
├── .env
├── docker-compose.yaml
├── go.mod
├── go.sum
└── LICENSE
```

---

## Table of Contents
- [Architecture Overview](#architecture-overview)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Deployment with Docker Compose](#deployment-with-docker-compose)
- [Docker Compose Commands](#docker-compose-commands)
- [API Documentation](#api-documentation)
- [Worker, RabbitMQ, and MongoDB Flow](#worker-rabbitmq-and-mongodb-flow)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [License](#license)

---

## Architecture Overview

```
┌────────────┐     ┌────────────┐     ┌────────────┐
│            │     │            │     │            │
│   Client   │ --> │    API     │ --> │ RabbitMQ   │
│            │     │            │     │            │
└────────────┘     └────────────┘     └─────┬──────┘
                                           │
                                           ▼
                                      ┌────────────┐
                                      │  Worker    │
                                      └─────┬──────┘
                                            │
                                            ▼
                                       ┌─────────┐
                                       │ MongoDB │
                                       └─────────┘
```

- **API**: Receives and manages scheduling requests, exposes RESTful endpoints.
- **Worker**: Consumes tasks from RabbitMQ, processes them, and updates their status in MongoDB.
- **RabbitMQ**: Message broker for decoupling API and Worker.
- **MongoDB**: Stores process/task state and data.
- **Redis**: (Optional) Used for caching or fast access.

---

## Prerequisites

- Docker and Docker Compose
- Go 1.19 or higher (for local development)

---

## Project Structure

```
/
├── api/        # API service (Dockerfile, handlers, models)
├── worker/     # Worker service (Dockerfile, processing logic)
├── sdk/        # Shared Go packages and utilities
├── .env        # Environment variables
├── docker-compose.yaml # Orchestration of all services
└── README.md
```

---

## Prerequisites
- Docker & Docker Compose
- Go 1.19+ (for local development only)

---

## Deployment with Docker Compose

### 1. Clone the Repository
```bash
git clone https://github.com/jeffotoni/INCT-DD/os-scheduler.git
git checkout main
cd goscheduler
```

### 2. Configure Environment Variables
Edit the `.env` file to set ports, credentials, and connection strings for MongoDB, RabbitMQ, and Redis as needed.

### 3. Start All Services
```bash
docker-compose up -d
```
This will launch:
- **RabbitMQ** (with management UI on port 15672)
- **MongoDB**
- **Redis**
- **API** (default: http://localhost:8080)
- **Worker**

### 4. Stopping Services
```bash
docker-compose down
```

### 5. Checking Service Health
- RabbitMQ UI: [http://localhost:15672](http://localhost:15672) (default user/pass: guest/guest)
- MongoDB: [localhost:27017](mongodb://localhost:27017)
- Redis: [localhost:6379](redis://localhost:6379)
- API: [http://localhost:8080/v1/scheduler/ping](http://localhost:8080/v1/scheduler/ping)

---

## Docker Compose Commands

GoScheduler uses Docker Compose to orchestrate all its services. Here are the most useful commands for managing the application:

### View Running Services
```bash
docker-compose ps
```

### View Running Services API
```bash
docker compose logs -f api
```

### View Running Services APIDOC
```bash
docker compose logs -f apidoc
```

### View Running Services WORKER
```bash
docker compose logs -f worker
```

Shows all running services, their ports, and current status.

### Start Services
```bash
# Start all services in the background
docker-compose up -d

# Build all services in the background
docker-compose up -d --build

# Build all services in the background no-cache
docker-compose build --no-cache

# Start specific services
docker-compose up -d api worker
```

### Stop Services
```bash
# Stop all services but keep containers
docker-compose stop

# Stop and remove containers, networks, and volumes
docker-compose down

# Stop and remove ALL containers, networks, and volumes
docker-compose down -v

# Stop and remove containers, networks, volumes, and images
docker-compose down --rmi all
```

### Remove Volumes
```bash
# Remove a volume by name
docker volume rm goscheduler_redis_data
docker volume rm goscheduler_mongodb_data
docker volume rm goscheduler_rabbitmq_data

# Remove ALL images in the machine
docker system prune -f
```

### View Logs
```bash
# View logs from all services
docker-compose logs

# View logs from specific services
docker-compose logs api worker

# Follow logs in real-time
docker-compose logs -f

# Follow logs from specific service with last 100 lines
docker-compose logs -f --tail=100 api
```

### Restart Services
```bash
# Restart all services
docker-compose restart

# Restart specific services
docker-compose restart api worker
```

### Scale Services
```bash
# Run multiple instances of the worker
docker-compose up -d --scale worker=3
```

### Execute Commands in Containers
```bash
# Execute a command in a running container
docker-compose exec api sh

# Run a one-off command in a new container
docker-compose run --rm api go test ./...
```

### Check Resource Usage
```bash
docker stats
```

### If you want to test individual services

### API
```bash
docker build \
  --platform=linux/amd64 \
  --no-cache \
  -f ./api/Dockerfile \
  -t goscheduler_api:latest \
  .
```

```bash
docker run --rm -p 8080:8080 goscheduler_api:latest 
```

### APIDOC
```bash
docker build \
  --platform=linux/amd64 \
  --no-cache \
  -f apidoc/Dockerfile \
  -t goscheduler_apidoc:latest \
  .
```

```bash
docker run --rm -p 8082:8082 goscheduler_apidoc:latest
```

### WORKER
```bash
docker build \
  --platform=linux/amd64 \
  --no-cache \
  -f ./worker/Dockerfile \
  -t goscheduler_worker:latest \
  .
```

```bash
docker run --rm -p 8080:8080 goscheduler_worker:latest 
```

---

## API Documentation

All endpoints require **Basic Auth** (set in your `.env`).

### Scheduler Process Endpoints

#### Create a Process
```
POST /v1/api/scheduler/process
Content-Type: application/json
Authorization: Basic <base64>

{
  "service": "Filmot",
  "query": "hello world",
  "channel": "Technology Explained",
  "channelCount": 5,
  "queryVideoID": "dQw4w9WgXcQ",
  "lang": "en",
  "page": 2,
  "category": "Science & Technology",
  "excludeCategory": "Music,Gaming",
  "license": 2,
  "maxViews": 50000,
  "minViews": 5000,
  "maxLikes": 2000,
  "minLikes": 100,
  "country": 14,
  "channelID": "UCBJycsmduvYEL83R_U4JriQ",
  "title": "Tutorial",
  "startDuration": 300,
  "endDuration": 600,
  "searchManualSubs": 1,
  "startDate": "2023-01-01",
  "endDate": "2023-12-31"
}
```
**Response:**
```json
{
  "trace_id": "...",
  "status": "WAITING",
  "msg": "Your request is waiting to be processed."
}
```

#### Get Process by ID
```
GET /v1/api/scheduler/process/{id}
```
**Response:**
```json
{
  "uuid": "abc123",
  "trace_id": "trace-456",
  "timestamp": "2023-01-01T12:00:00Z",
  "status": "SUCCESS",
  "data": { "key1": "value1", "key2": "value2" }
}
```

#### Get Process Status
```
GET /v1/api/scheduler/process/{id}/status
```
**Response:**
```json
{
  "status": "SUCCESS",
  "description": "The request has been tested and the process has been completed successfully."
}
```

### Spec Endpoints

#### Create a Spec
```
POST /v1/api/spec
{
  "username": "user1",
  "password": "pass123",
  "token": "token123"
}
```
**Response:**
```json
{
  "trace_id": "trace-789"
}
```

#### Get Spec by ID
```
GET /v1/api/spec/{id}
```
**Response:**
```json
{
  "trace_id": "trace-789",
  "created_at": "2023-01-01T12:00:00Z",
  "updated_at": "2023-01-02T12:00:00Z",
  "username": "user1",
  "token": "token123"
}
```

#### Update Spec
```
PUT /v1/api/spec/{id}
{
  "username": "user1_updated",
  "token": "token123_updated"
}
```

#### Delete Spec
```
DELETE /v1/api/spec/{id}
```

#### Get All Specs
```
GET /v1/api/spec/{offset}/{limit}
```
**Response:**
```json
{
  "count": 10,
  "results": [
    {
      "trace_id": "trace-123",
      "username": "user1"
    },
    {
      "trace_id": "trace-456",
      "username": "user2"
    }
  ]
}
```

### Example API Log

```text
2023/01/01 13:01:43 ✅ Redis connected successfully!
2023/01/01 13:02:46 ⏳ Trying to reconnect MongoDB in 4s...
2023/01/01 13:30:47 ⏳ Trying to reconnect RabbitMQ in 8s...
2023/01/01 13:31:17 ✅ RabbitMQ connected successfully!
2023/01/01 13:51:17 ✅ Connected to MongoDB successfully!
```

### Example API Log (stdout)

| Key | Type | Description |
| -- | -- | -- |
| @timestamp | string | Timestamp of when the log happened. (Format: `2006-01-02T15:04:05.000Z`) |
| data | string | Date and time of when the log happened. (Format: `2006-01-02 15:04:05`) |
| service | string | Name of the service (e.g. `api.goscheduler`) |
| handler | string | Signature or name of the function called (e.g. `func (s *connects.HConn) MyFunc(c *quick.Ctx)`) |
| time_start | string | Date and time of when the `handler` function started. (Format: `2006-01-02T15:04:05.000Z`) |
| time_end | string | Date and time of when the `handler` function ended. (Format: `2006-01-02T15:04:05.000Z`) |
| latency | string | Amount of time it took for the `handler` function to complete. Measured by the difference between `time_start` and `time_end` (e.g. `0.2 ms`) |
| status | int | Status of the response (e.g. `400`) |
| url | string | URL path of the endpoint of the request (e.g. `/v1/my/url/path`) |
| req_headers | object | Header array of the request |
| resp_headers | object | Header array of the response |
| content_length | int | Size of the request body in bytes (e.g. `136`) |
| method | string | Method of the request (e.g. `GET`) |

---

## Worker, RabbitMQ, and MongoDB Flow

### Architecture Diagram
```
┌────────────┐     ┌────────────┐     ┌────────────┐
│            │     │            │     │            │
│   Client   │ --> │    API     │ --> │ RabbitMQ   │
│            │     │            │     │            │
└────────────┘     └────────────┘     └─────┬──────┘
                                           │
                                           ▼
                                      ┌────────────┐
                                      │  Worker    │
                                      │ (5 concurrent│
                                      │  workers)  │
                                      └─────┬──────┘
                                            │
                                            ▼
                                       ┌─────────┐
                                       │ MongoDB │
                                       └─────────┘
```

### Detailed Flow
1. **Client** sends a scheduling request to the API service.
2. **API** validates the request, stores the process in MongoDB with status `WAITING`, and publishes a message to RabbitMQ queue.
3. **Worker** service (with 5 concurrent workers) listens to RabbitMQ, consumes the message, and updates the process status to `IN_PROGRESS` in MongoDB.
4. **Worker** processes the task according to its business logic.
5. **Worker** updates the process status to `SUCCESS` or `ERROR` in MongoDB after processing.
6. **Client** can query the API to check the status of their request.

### Status Transition Diagram
```
┌──────────┐    ┌─────────────┐    ┌───────┐    ┌─────────┐
│          │    │             │    │       │    │         │
│ WAITING  │ -> │ IN_PROGRESS │ -> │ READY │ -> │ SUCCESS │
│          │    │             │    │       │    │         │
└──────────┘    └─────────────┘    └───────┘    └─────────┘
       │                                   ▲
       │                                   │
       ▼                                   │
   ┌─────────┐                             │
   │         │                             │
   │  ERROR  │─────────────────────────────┘
   │         │
   └─────────┘
```

### Worker Implementation
The worker service:
- Consumes messages from RabbitMQ queue
- Runs 5 concurrent workers for parallel processing
- Updates task status in MongoDB at each stage
- Handles errors and retries when necessary
- Provides logging for monitoring and debugging

### Example Worker Log
```
2023/01/01 12:00:00 Starting worker service on port 8081
2023/01/01 12:00:01 Connected to RabbitMQ at amqp://guest:guest@rabbitmq:5672/
2023/01/01 12:00:01 Connected to MongoDB at mongodb://mongodb:27017
2023/01/01 12:00:01 Starting 5 concurrent workers
2023/01/01 12:00:10 Consumer received message with ID: 123e4567-e89b-12d3-a456-426614174000
2023/01/01 12:00:10 Processing task: {"key1":"value1","key2":"value2"}
2023/01/01 12:00:11 Task completed successfully, status updated in MongoDB
```

---

## Troubleshooting
- **Ports already in use**: Change the ports in `.env` or `docker-compose.yaml`.
- **RabbitMQ not reachable**: Ensure the service is up and check logs with `docker-compose logs rabbitmq`.
- **MongoDB connection issues**: Confirm credentials and network settings.
- **API 401 Unauthorized**: Check Basic Auth credentials in `.env`.
- **Worker not processing**: Check logs for errors and ensure RabbitMQ is accessible.

---

## Contributing
Pull requests are welcome! For major changes, open an issue first to discuss what you would like to change.

1. Fork the repo
2. Create your feature branch (`git checkout -b feature/fooBar`)
3. Commit your changes (`git commit -am 'Add some fooBar'`)
4. Push to the branch (`git push origin feature/fooBar`)
5. Create a new Pull Request

---

## License
MIT License. See [LICENSE](LICENSE) for details.
