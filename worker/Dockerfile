# ---------- Stage 1: Build static Go binary
FROM golang:1.24 AS builder

WORKDIR /app
COPY . .

WORKDIR /app/worker

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /go/bin/worker \
    .

# ---------- Stage 2: Minimal runtime with Python and Bash
FROM debian:bullseye-slim

ENV TZ=America/Sao_Paulo
ENV GODEBUG=madvdontneed=1

ARG OPENAPI_CLI_VERSION=7.6.0
ENV OPENAPI_CLI_JAR=/usr/local/bin/openapi-generator-cli.jar

# Instalar dependências (Python, Bash, Curl, Java 17, Certificados)
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        python3 python3-pip bash tzdata curl ca-certificates openjdk-17-jre-headless && \
    pip install --no-cache-dir --upgrade pip pyyaml requests && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

# Baixar OpenAPI Generator CLI
RUN curl -L https://repo1.maven.org/maven2/org/openapitools/openapi-generator-cli/${OPENAPI_CLI_VERSION}/openapi-generator-cli-${OPENAPI_CLI_VERSION}.jar \
    -o $OPENAPI_CLI_JAR

# Copiar binário Go e scripts Python
COPY --from=builder /go/bin/worker /worker
COPY worker/python /app/python
COPY worker/models-files-to-generate /app/models-files-to-generate
RUN chmod +x /app/python/*.py

WORKDIR /app
EXPOSE 8081
ENTRYPOINT ["/worker"]