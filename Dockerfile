FROM golang:1.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /worker worker/main.go
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /client init/main.go

FROM alpine:3.21.0

RUN apk --no-cache add ca-certificates

COPY --from=builder /worker /var/run/worker
COPY --from=builder /client /var/run/client

ENV APP_USER=appuser
ENV METRICS_PORT=9090

RUN addgroup -S $APP_USER && adduser -S $APP_USER -G $APP_USER
RUN chown -R $APP_USER:$APP_USER /var/run/worker /var/run/client
USER $APP_USER

ARG release
ENV RELEASE_SHA=${release:-"unreleased"}

EXPOSE $METRICS_PORT

CMD ["/var/run/worker"]