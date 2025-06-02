FROM golang:1.24 AS builder

WORKDIR /app

COPY ../../ ./

WORKDIR /app/api

RUN CGO_ENABLED=0 go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /go/bin/api \
      .

FROM scratch
ENV TZ=America/Sao_Paulo
ENV GODEBUG=madvdontneed=1
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /go/bin/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]