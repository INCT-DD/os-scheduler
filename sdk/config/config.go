package config

import "github.com/jeffotoni/goscheduler/sdk/env"

var (
	MAIN_MONGO_SERVER     = env.GetString("MAIN_MONGO_SERVER", "mongodb")
	MAIN_MONGO_HOST       = env.GetString("MAIN_MONGO_HOST", "localhost")
	MAIN_MONGO_DB_NAME    = env.GetString("MAIN_MONGO_DB_NAME", "goscheduler")
	MAIN_MONGO_USER       = env.GetString("MAIN_MONGO_USER", "root")
	MAIN_MONGO_PASS       = env.GetString("MAIN_MONGO_PASS", "password")
	MAIN_MONGO_OPTIONS    = env.GetString("MAIN_MONGO_OPTIONS", "retryWrites=true&w=majority&authSource=admin&ssl=false")
	MAIN_MONGO_TLS_SECURE = env.GetBool("MAIN_MONGO_TLS_SECURE", false)

	GLOGS_MONGO_SERVER     = env.GetString("GLOGS_MONGO_SERVER", "mongodb")
	GLOGS_MONGO_HOST       = env.GetString("GLOGS_MONGO_HOST", "localhost")
	GLOGS_MONGO_DB_NAME    = env.GetString("GLOGS_MONGO_DB_NAME", "goscheduler_log")
	GLOGS_MONGO_USER       = env.GetString("GLOGS_MONGO_USER", "root")
	GLOGS_MONGO_PASS       = env.GetString("GLOGS_MONGO_PASS", "password")
	GLOGS_MONGO_OPTIONS    = env.GetString("GLOGS_MONGO_OPTIONS", "retryWrites=true&w=majority&authSource=admin&ssl=false")
	GLOGS_MONGO_TLS_SECURE = env.GetBool("GLOGS_MONGO_TLS_SECURE", false)
	GLOGS_COLLECTION_NAME  = env.GetString("GLOGS_COLLECTION_NAME", "goscheduler_logs")
	GLOGS_LOG_TYPE         = env.GetString("GLOGS_LOG_TYPE", "text")
	GLOGS_WRITE_STDOUT     = env.GetBool("GLOGS_WRITE_STDOUT", true)
	GLOGS_INSERT_MONGODB   = env.GetBool("GLOGS_INSERT_MONGODB", true)

	RABBITMQ_USERNAME     = env.GetString("RABBITMQ_USERNAME", "guest")
	RABBITMQ_PASSWORD     = env.GetString("RABBITMQ_PASSWORD", "guest")
	RABBITMQ_DOMAIN       = env.GetString("RABBITMQ_DOMAIN", "localhost")
	RABBITMQ_PORT         = env.GetString("RABBITMQ_PORT", "5672")
	RABBITMQ_QUEUE_NAME   = env.GetString("RABBITMQ_QUEUE_NAME", "task_goscheduler")
	RABBITMQ_CONSUMER_TAG = env.GetString("RABBITMQ_CONSUMER_TAG", "go-consumer")

	REDIS_ADDR     = env.GetString("REDIS_ADDR", "127.0.0.1:6379")
	REDIS_PASSWORD = env.GetString("REDIS_PASSWORD", "")
	REDIS_DB       = env.GetInt("REDIS_DB", 0)
	REDIS_POOL     = env.GetInt("REDIS_POOL", 5)
	REDIS_USE_TLS  = env.GetBool("REDIS_USE_TLS", false)

	API_HEADER_TRACE_ID_KEY     = env.GetString("API_HEADER_TRACE_ID_KEY", "X-TRACE-ID")
	API_SCHEDULER_AUTH_USERNAME = env.GetString("API_SCHEDULER_AUTH_USERNAME", "admin")
	API_SCHEDULER_AUTH_PASSWORD = env.GetString("API_SCHEDULER_AUTH_PASSWORD", "")

	API_PORT    = env.GetString("API_PORT", "0.0.0.0:8080")
	WORKER_PORT = env.GetString("WORKER_PORT", "0.0.0.0:8081")
	APIDOC_PORT = env.GetString("APIDOC_PORT", "0.0.0.0:8082")

	ENVIRONMENT_IS_DOCKER = env.GetBool("ENVIRONMENT_IS_DOCKER", false)

	PYTHON_VERSION              = env.GetString("PYTHON_VERSION", "python")
	OPENAPI_GENERATOR_JAVA_PATH = env.GetString("OPENAPI_GENERATOR_JAVA_PATH", "/usr/local/bin/openapi-generator-cli.jar")
)
