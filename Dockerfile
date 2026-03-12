# Step 1: Modules caching
FROM golang:alpine as modules
ENV CGO_ENABLED=0 \
  GOOS=linux \
  GO111MODULE=on
COPY go.mod go.sum /modules/
WORKDIR /modules
RUN go mod download

# Step 2: Builder
FROM golang:alpine as builder
COPY --from=modules /go/pkg /go/pkg
COPY . /app
WORKDIR /app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -tags migrate -o /bin/app ./cmd/app
RUN mkdir /usr/local/bin/log && \
    mkdir /usr/local/bin/attachments && \
    touch /usr/local/bin/log/seahorse.log

# Step 3: Final
FROM scratch
COPY --from=builder /usr/local/bin/log/seahorse.log /usr/local/bin/log/seahorse.log
COPY --from=builder /usr/local/bin/attachments /usr/local/bin/attachments
COPY --from=builder /app/config /config
COPY --from=builder /app/migrations /migrations
COPY --from=builder /bin/app /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
CMD ["/app"]