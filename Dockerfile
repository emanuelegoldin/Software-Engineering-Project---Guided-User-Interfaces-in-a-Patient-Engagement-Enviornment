FROM golang:1.20.3-alpine3.17@sha256:72eae4c801897511db78c94e94b4282ba5d8627637aa2126a593f12e0437add6 as build-satge

# Cretae unprivileged user
RUN addgroup -S go && adduser -S -u 10000 -G go go

WORKDIR /src

COPY src/go.mod ./
RUN go mod download
RUN go mod verify

COPY ./src ./

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o ./app ./cmd

#FROM build-stage as test
#RUN go test -v ./...

FROM scratch as release

WORKDIR /
COPY --from=build-satge /src ./
COPY --from=build-satge /etc/passwd /etc/passwd
USER go
EXPOSE 8080
ENTRYPOINT [ "/app" ]