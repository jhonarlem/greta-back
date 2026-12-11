FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/greta .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata postgresql-client \
	&& addgroup -S greta \
	&& adduser -S -G greta greta

WORKDIR /app

COPY --from=build /out/greta ./greta
COPY public ./public
COPY docker/entrypoint.sh ./entrypoint.sh

# Normaliza CRLF por si el repo se clona en Windows
RUN sed -i 's/\r$//' ./entrypoint.sh \
	&& mkdir -p storage/framework/cache storage/framework/sessions storage/framework/views storage/logs \
	&& chmod +x ./entrypoint.sh \
	&& chown -R greta:greta /app

ENV APP_NAME="Greta API" \
	APP_ENV=local \
	APP_DEBUG=true \
	APP_URL=http://localhost:8000 \
	APP_TIMEZONE=America/Bogota \
	CACHE_STORE=database \
	SESSION_DRIVER=cookie \
	QUEUE_CONNECTION=sync \
	LOG_CHANNEL=stderr \
	LOG_LEVEL=info \
	OTEL_SDK_DISABLED=true \
	SEED_ON_START=true

EXPOSE 8000

USER greta

ENTRYPOINT ["/bin/sh", "./entrypoint.sh"]
