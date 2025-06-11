# ---------- Stage 1: Build static Go binary
FROM golang:1.24 AS builder

# Set working directory
WORKDIR /app

# Copy all project files
COPY ../../ ./

# Change to worker folder
WORKDIR /app/worker

# Build statically linked Go binary
RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /go/bin/worker \
    .

# ---------- Stage 2: Minimal runtime with Python and Bash
FROM debian:bullseye-slim

# Set timezone and Go memory optimization flag
ENV TZ=America/Sao_Paulo
ENV GODEBUG=madvdontneed=1

# Install Python, Bash, and timezone info
RUN apt-get update && \
    apt-get install -y python3 bash tzdata && \
    apt-get install -y python3-pip && \
    pip install --upgrade pip && \
    pip install pyyaml && \
    pip install requests && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

# Copy Go binary and timezone data
COPY --from=builder /go/bin/worker /worker
# COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy Python scripts to the container
COPY worker/python /app/python
RUN chmod +x /app/python/*.py

# Set working directory if needed (optional)
WORKDIR /app

# Expose Go app port
EXPOSE 8081

# Default command: run Go worker binary
ENTRYPOINT ["/worker"]


# FROM golang:1.24 AS builder

# WORKDIR /app

# COPY ../../ ./

# WORKDIR /app/worker

# RUN CGO_ENABLED=0 go build \
#       -trimpath \
#       -ldflags="-s -w" \
#       -o /go/bin/worker \
#       .

# FROM scratch
# ENV TZ=America/Sao_Paulo
# ENV GODEBUG=madvdontneed=1
# COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
# COPY --from=builder /go/bin/worker /worker
# EXPOSE 8081
# ENTRYPOINT ["/worker"]