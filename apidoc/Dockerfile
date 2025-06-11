FROM golang:1.24 AS builder

WORKDIR /app

COPY . .

WORKDIR /app/apidoc

RUN CGO_ENABLED=0 go build \
      -trimpath \
      -ldflags="-s -w" \
      -o /go/bin/apidoc \
      .

FROM scratch
ENV TZ=America/Sao_Paulo
ENV GODEBUG=madvdontneed=1
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /go/bin/apidoc /apidoc

COPY apidoc/web /app/web

WORKDIR /app

EXPOSE 8082
ENTRYPOINT ["/apidoc"]