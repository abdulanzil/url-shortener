# Build stage: compile a static binary so the runtime image needs no libc.
FROM golang:1.22-alpine AS build

WORKDIR /app
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /url-shortener ./cmd/server

# Runtime stage: distroless-style minimal image, non-root user.
FROM alpine:3.20

RUN adduser -D -u 10001 appuser
USER appuser

COPY --from=build /url-shortener /usr/local/bin/url-shortener

EXPOSE 8080
ENTRYPOINT ["url-shortener"]
