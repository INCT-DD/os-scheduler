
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
│   ├── java/
│   ├── models/
│   ├── python/
│   ├── scheduler.process/
│   ├── repo/
│   │   └── scheduler.process/
│   │   └── spec/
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
- **RabbitMQ**: Message broker for decoupling API and Worker.
- **Worker**: Consumes tasks from RabbitMQ, processes them, and updates their status in MongoDB.
- **Python**: Generates client from API spec, executes scheduler process commands.
- **MongoDB**: Stores process/task state and data.
- **Redis**: (Optional) Used for caching or fast access.

---

## Prerequisites

- Docker and Docker Compose
- Go 1.19 or higher (for local development)

---

## Project Structure

```bash
/
├── api/        # API service (Dockerfile, handlers, models)
├── apidoc/     # API doc service for documentation
├── docs/       # Documentation files (Swagger, postman collection)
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
git clone https://github.com/jeffotoni/goscheduler.git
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
- **Worker** (with python and python lib requirements)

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
docker run --rm -p 8081:8081 goscheduler_worker:latest 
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
  "endpoint": "/getsearchsubtitles",
  "method": "GET",
  "query_params": {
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

Example scheduler process success 
```json
{
    "status": "SUCCESS",
    "message": "The request has been executed and the process has been completed successfully.",
    "step": [
        "Received in the API",
        "Received in the worker",
        "Executed command successfully"
    ]
}
```

Example scheduler process with error
```json
{
    "status": "ERROR",
    "message": "There was one or more errors trying to execute scheduler process.",
    "error": "The command could not be executed because the service requested (Filmot) is not available.",
    "step": [
        "Received in the API",
        "Received in the worker"
    ]
}
```

#### Get Process Response
```
GET /v1/api/scheduler/process/{id}/response
```
**Response:**

Example of a scheduler process response that executed successfully. Notice that this is just as the response from the request.
```json
{
  "totalresultcount": 0,
  "result": []
}
```

Example of a scheduler process response that had one or more errors.
```json
{
    "error": "HTTPError",
    "message": "401 Client Error: Unauthorized for url",
    "status_code": 401
}
```

### Spec Endpoints

#### Create a Spec
```
POST /v1/api/spec
{
  "name": "Filmot",
  "method": "GET",
  "headers": {
      "x-rapidapi-host": "filmot-tube-metadata-archive.p.rapidapi.com",
      "x-rapidapi-key": "THEi6IKsE3mshLA9rbwj6DMQLAI1p1BHU0qjsn1xqbzwX5ArMB"
  },
  "spec": "b3BlbmFwaTogMy4wLjMKaW5mbzoKICB0aXRsZTogQVBJCiAgdmVyc2lvbjogMS4wLjAKICBjb250YWN0OiB7fQpzZXJ2ZXJzOiBbXQpwYXRoczoge30KdGFnczogW10K"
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

Use the query param `spec` to return field spec. (Default value: `false`)

```
GET /v1/api/spec/{id}?spec=true
```
**Response:**
```json
{
  "trace_id": "trace-789",
  "created_at": "2023-01-01T12:00:00Z",
  "updated_at": "2023-01-02T12:00:00Z",
  "username": "user1",
  "token": "token123",
  "spec": "b3BlbmFwaTogMy4wLjMKaW5mbzoKICB0aXRsZTogQVBJCiAgdmVyc2lvbjogMS4wLjAKICBjb250YWN0OiB7fQpzZXJ2ZXJzOiBbXQpwYXRoczoge30KdGFnczogW10K"
}
```

#### Get Spec Status
```
GET /v1/api/spec/{id}/status
```
**Response:**

Example spec 
```json
{
    "status": "READY",
    "message": "The spec has been processed and is now ready to be tested.",
    "step": [
        "Received in the API",
        "Received in the worker",
        "Generated query YAML"
    ]
}
```

Example spec with error
```json
{
    "status": "ERROR",
    "message": "The spec has one or more errors.",
    "error": "failed to execute the script",
    "step": [
        "Received in the API",
        "Received in the worker",
        "Generated query YAML"
    ]
}
```

#### Update Spec
```
PUT /v1/api/spec/{id}
{
    "name": "Filmot",
    "method": "GET",
    "headers": {
        "x-rapidapi-host": "filmot-tube-metadata-archive.p.rapidapi.com",
        "x-rapidapi-key": "THEi6IKsE3mshLA9rbwj6DMQLAI1p1BHU0qjsn1xqbzwX5ArMB"
    },
    "spec": "b3BlbmFwaTogMy4wLjMKaW5mbzoKICB0aXRsZTogQVBJCiAgdmVyc2lvbjogMS4wLjAKICBjb250YWN0OiB7fQpzZXJ2ZXJzOiBbXQpwYXRoczoge30KdGFnczogW10K"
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
      "created_at": "2025-06-04T14:57:59.589Z",
      "updated_at": "2025-06-04T16:55:32.84Z",
      "name": "Filmot",
      "method": "GET",
      "status": "READY",
      "headers": {
          "x-rapidapi-host": "filmot-tube-metadata-archive.p.rapidapi.com",
          "x-rapidapi-key": "THEi6IKsE3mshLA9rbwj6DMQLAI1p1BHU0qjsn1xqbzwX5ArMB"
      }
    },
    {
      "trace_id": "trace-456",
      "created_at": "2025-06-04T14:57:59.589Z",
      "updated_at": "2025-06-04T16:55:32.84Z",
      "name": "Filmot",
      "method": "GET",
      "status": "READY",
      "headers": {
          "x-rapidapi-host": "filmot-tube-metadata-archive.p.rapidapi.com",
          "x-rapidapi-key": "THEi6IKsE3mshLA9rbwj6DMQLAI1p1BHU0qjsn1xqbzwX5ArMB"
      }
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
| host | string | Host name from the HTTP request (e.g. `localhost:8080`) |
| agent | string | `User-Agent` value from the HTTP request Header (e.g. `PostmanRuntime/7.37.3`) |
| remote_ip | string | `X-Real-IP` value from the HTTP request Header (e.g. `127.0.0.1`) |
| req_body | string | Payload of the HTTP request |
| queue_msg_body | string | Body of the message received in queue. Usually used in the worker |
| other_data | object | Any other relevant data that can be useful in the log |

### Configure API Log

There are options to control the logs in the `.env` file.

- **GLOGS_LOG_TYPE** (string) (Default: `text`)

Defines the type of the output of the log. (Values `json`, `text`)

**Text**

```bash
6:14PM ERR json: cannot unmarshal number into Go struct field CreateSpecReq.username of type string @timestamp=2025-06-03T18:14:36.606Z X-TRACE-ID=aKmtdLr6B7KvWiE8 agent=PostmanRuntime/7.37.3 content_length=270 data="2025-06-03 18:14:36" handler="func (s *connects.HConn) SpecCreate(c *quick.Ctx)" host=localhost:8080 latency="0 ms" method=POST remote_ip=127.0.0.1 req_body={"password":"5wDBqSQRb6Ujm1JezXMvwjBHaqJO1RBs","spec":"b3BlbmFwaTogMy4wLjMKaW5mbzoKICB0aXRsZTogQVBJCiAgdmVyc2lvbjogMS4wLjAKICBjb250YWN0OiB7fQpzZXJ2ZXJzOiBbXQpwYXRoczoge30KdGFnczogW10K","token":"8710aeb6-0ded-48e9-80d6-8e55ffd4d6bc","username":1} req_headers={"Accept":["*/*"],"Accept-Encoding":["gzip, deflate, br"],"Authorization":["Basic xxxx"],"Cache-Control":["no-cache"],"Connection":["keep-alive"],"Content-Length":["270"],"Content-Type":["application/json"],"Postman-Token":["76105005-6180-417e-8bee-83a91ef01f1e"],"User-Agent":["PostmanRuntime/7.37.3"]} resp_headers={"Content-Encoding":["gzip"],"Content-Type":["application/json"],"Vary":["Accept-Encoding"],"X-Trace-Id":["aKmtdLr6B7KvWiE8"]} service=api.goscheduler status=400 time_end=2025-06-03T18:14:36.606Z time_start=2025-06-03T18:14:36.606Z url=/v1/api/spec
```

**JSON**

```json
{"level":"error","@timestamp":"2025-06-03T18:14:10.277Z","data":"2025-06-03 18:14:10","X-TRACE-ID":"RfZ3NhX7noIF26tZ","service":"api.goscheduler","handler":"func (s *connects.HConn) SpecCreate(c *quick.Ctx)","time_start":"2025-06-03T18:14:10.277Z","time_end":"2025-06-03T18:14:10.277Z","latency":"0 ms","url":"/v1/api/spec","req_headers":{"Accept":["*/*"],"Accept-Encoding":["gzip, deflate, br"],"Authorization":["Basic xxxx"],"Cache-Control":["no-cache"],"Connection":["keep-alive"],"Content-Length":["270"],"Content-Type":["application/json"],"Postman-Token":["4f7c1ac7-f102-4cc4-b29d-736433c1d47e"],"User-Agent":["PostmanRuntime/7.37.3"]},"resp_headers":{"Content-Encoding":["gzip"],"Content-Type":["application/json"],"Vary":["Accept-Encoding"],"X-Trace-Id":["RfZ3NhX7noIF26tZ"]},"content_length":270,"method":"POST","host":"localhost:8080","agent":"PostmanRuntime/7.37.3","remote_ip":"127.0.0.1","req_body":{
    "username": 1,
    "password": "5wDBqSQRb6Ujm1JezXMvwjBHaqJO1RBs",
    "token": "8710aeb6-0ded-48e9-80d6-8e55ffd4d6bc",
    "spec": "b3BlbmFwaTogMy4wLjMKaW5mbzoKICB0aXRsZTogQVBJCiAgdmVyc2lvbjogMS4wLjAKICBjb250YWN0OiB7fQpzZXJ2ZXJzOiBbXQpwYXRoczoge30KdGFnczogW10K"
},"status":400,"message":"json: cannot unmarshal number into Go struct field CreateSpecReq.username of type string"}
```

- **GLOGS_WRITE_STDOUT** (boolean) (Default: `true`)

Whether or not to display the log output. (Values `false`, `true`)

- **GLOGS_INSERT_MONGODB** (boolean) (Default: `true`)

Whether or not to save log to MongoDB. (Values `false`, `true`)

---

## Worker, RabbitMQ, and MongoDB Flow

### Architecture Diagram
```
 ┌────────────┐
 │            │
 │   Client   │
 │            │
 └────────────┘
    │     ▲
    ▼     |
 ┌────────────┐     ┌────────────┐
 │            │     │            │
 │    API     │────▶│  RabbitMQ  │
 │            │     │            │
 └────────────┘     └────────────┘
    │     ▲                │ 
    ▼     |                ▼ 
 ┌────────────┐     ┌────────────┐     ┌────────────┐
 │            │----▶│            │────▶│            │
 │  MongoDB   │     │   Worker   │     │   Python   │
 │            │◀────│            │◀----│            │
 └────────────┘     └────────────┘     └────────────┘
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
 ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
 │             │    │             │    │             │
 │   WAITING   │───▶│ IN_PROGRESS │───▶│    ERROR    │
 │             │    │             │    │             │
 └─────────────┘    └─────────────┘    └─────────────┘
                           │                ▲  ▲
                           │                │  │
                           ▼                │  │
                    ┌─────────────┐         │  │
                    │             │         │  │
                    │  READY SPEC │─────────┘  |
                    │             │            |
                    └─────────────┘            |
                           │                   |
                           │                   |
                           ▼                   |
                    ┌─────────────┐            │
                    │             │            │
                    │  READY CLI  │────────────┘
                    │             │
                    └─────────────┘
                           │
                           │
                           ▼
                    ┌─────────────┐
                    │             │
                    │   SUCCESS   │
                    │             │
                    └─────────────┘
```

### Worker Implementation

The worker service receives messages from the RabbitMQ consumer client and executes a function based in the type of the message.

Overview of the worker service:
- Consumes messages from RabbitMQ queue
- Runs 5 concurrent workers for parallel processing
- Updates task status in MongoDB at each stage
- Handles errors and retries when necessary
- Provides logging for monitoring and debugging

#### Queue Message Format

| Key | Type | Description |
| -- | -- | -- |
| trace_id | string | Trace ID of the object of the action. |
| timestamp | string | Date and time of when the message was sent. (Format: `2006-01-02T15:04:05.000Z`) |
| type | string | Used to describe what function worker will execute. (Values: `SPEC`, `SPEC_CLIENT_GENERATED`, `SCHEDULER_PROCESS` and `SCHEDULER_PROCESS_RESPONSE`) |
| data | any | Used to send any data relevant to the message. This field is not required and should be used with caution to avoid sending large amounts of data to queue. |

Example of JSON queue message:

```json
{
  "trace_id": "InWNbud8bBNLmRdo",
  "timestamp": "2025-06-01T11:04:14.250Z",
  "type": "SPEC"
}
```

#### Queue Message Types

**SPEC**: Handles spec created in the API.
- Validates Trace ID and finds spec data in MongoDB
- Updates status of spec for each stage
- Generates `client/<client_name>/spec.yaml` file for the service unique name
- Executes `generate_client.py` script to get endpoint, headers and URL information
- Generates the raw client code `client/<client_name>/go_client` files for the spec generated
- Publishes to RabbitMQ queue and send spec to be generated and reviewed
- Saves the script response in MongoDB and updates status accordingly

**SPEC_CLIENT_GENERATED**: Handles spec code generation in the worker.
- Validates Trace ID and finds spec data in MongoDB
- Remove go.mod and go.sum files from the client code generated
- Create necessary files to execute all endpoints in the spec
- Execute `go mod init <client_name>` and `go mod tidy`
- Updates spec status to make it available to use in scheduler process

**SCHEDULER_PROCESS**: Handles scheduler process created in the API.
- Validates Trace ID and finds scheduler process data in MongoDB
- Validates scheduler process service and finds spec by name
- Validates spec status to make sure it is available
- Executes `exec_command.py` script, encrypt response in base64
- Publishes base64 response to RabbitMQ and updates status accordingly

**SCHEDULER_PROCESS_RESPONSE**: Handles responses from scheduler process client requests.
- Validates Trace ID and finds scheduler process data in MongoDB
- Updates scheduler process with base64 encoded response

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
