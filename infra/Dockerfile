FROM golang:1.22-alpine AS build

WORKDIR /app

COPY apps/backend/go.mod apps/backend/go.sum ./apps/backend/
WORKDIR /app/apps/backend
RUN go mod download

WORKDIR /app
COPY . .

WORKDIR /app/apps/backend
RUN go build -o /green-api-demo ./cmd/server

FROM alpine:3.20

WORKDIR /app

COPY --from=build /green-api-demo /usr/local/bin/green-api-demo
COPY --from=build /app/apps/frontend /app/apps/frontend

ENV PORT=8080
ENV REQUEST_TIMEOUT=15s
ENV FRONTEND_DIR=/app/apps/frontend
ENV GREEN_API_BASE_URL=https://api.green-api.com

EXPOSE 8080

CMD ["green-api-demo"]
