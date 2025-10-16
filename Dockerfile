# --- build stage ---
FROM golang:1.25 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/scheduler .

# --- runtime stage
FROM ubuntu:latest
WORKDIR /app

COPY --from=build /out/scheduler /app/scheduler
COPY web /app/web

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
# ENV TODO_PASSWORD=qwerty

# база на хосте, не в образе
VOLUME ["/data"]

EXPOSE 7540
ENTRYPOINT ["/app/scheduler"]
