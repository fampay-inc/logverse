FROM golang:1.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod tidy

COPY . ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /client init/main.go

FROM alpine:3.21.0

RUN apk --no-cache add ca-certificates

COPY --from=builder /client /var/run/client

ENV APP_USER=appuser
RUN addgroup -S $APP_USER && adduser -S $APP_USER -G $APP_USER
RUN chown -R $APP_USER:$APP_USER /var/run/client
USER $APP_USER

ARG release
ENV RELEASE_SHA=${release:-"unreleased"}

# Set the default command to run the application binary
ENTRYPOINT ["/var/run/client"]