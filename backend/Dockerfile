FROM golang:1.22-alpine AS build

WORKDIR /src

COPY backend/go.mod backend/go.sum* ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/salestracker ./cmd/salestracker

FROM alpine:3.20

WORKDIR /app
COPY --from=build /out/salestracker /app/salestracker
COPY backend/migrations /app/migrations

EXPOSE 8080
CMD ["/app/salestracker"]
