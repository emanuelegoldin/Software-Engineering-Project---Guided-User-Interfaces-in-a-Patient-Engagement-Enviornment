FROM golang:1.19-alpine as build-satge

# Cretae unprivileged user
RUN addgroup -S myapp && adduser -S -u 10000 -G myapp myapp

WORKDIR /src

COPY src/go.mod ./
RUN go mod download
RUN go mod verify

COPY ./src ./

# Build go app
RUN CGO_ENABLED=0 GOOS=linux go build -o ./app ./cmd

FROM builder as test
RUN go test -v ./...

FROM scratch as release

WORKDIR /
COPY --from=build-satge /src ./
COPY --from=build-satge /etc/passwd /etc/passwd
USER myapp
EXPOSE 8080
ENTRYPOINT [ "/app" ]