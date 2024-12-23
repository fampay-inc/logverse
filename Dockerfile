FROM golang:1.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod tidy

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /worker worker/main.go

FROM alpine:3.21.0

RUN apk --no-cache add ca-certificates

COPY --from=builder /worker /var/run/worker

ENV APP_USER=appuser
ENV METRICS_PORT=9090

RUN addgroup -S $APP_USER && adduser -S $APP_USER -G $APP_USER
RUN chown -R $APP_USER:$APP_USER /var/run/worker
USER $APP_USER

ARG release
ENV RELEASE_SHA=${release:-"unreleased"}

EXPOSE $METRICS_PORT

# Set the default command to run the application binary
CMD ["/var/run/worker"]