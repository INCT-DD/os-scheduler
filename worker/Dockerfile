FROM golang:1.24 AS builder

WORKDIR /app

COPY ../../ ./

WORKDIR /app/worker

RUN CGO_ENABLED=0 go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /go/bin/worker \
      .

FROM scratch
ENV TZ=America/Sao_Paulo
ENV GODEBUG=madvdontneed=1
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /go/bin/worker /worker
EXPOSE 8081
ENTRYPOINT ["/worker"]