FROM golang:1.20.3-alpine3.17 AS build-satge

WORKDIR /src

# Cretae unprivileged user
RUN addgroup -S go && adduser -S -u 10000 -G go go

COPY src/go.mod ./
RUN <<EOF
go mod download
go mod verify
EOF

COPY ./src/go.sum ./
COPY ./src/cmd ./cmd/
COPY ./src/internal ./internal/
COPY ./src/pkg ./pkg/

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o ./app ./cmd

FROM scratch AS release

WORKDIR /
USER go
EXPOSE 8080
ENTRYPOINT [ "/app" ]
COPY --from=build-satge /etc/passwd /etc/passwd
COPY --from=build-satge /src/app ./