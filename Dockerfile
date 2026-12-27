FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod *.go ./
RUN go mod tidy && CGO_ENABLED=0 go build -ldflags="-s -w" -o /app .

FROM alpine:3.20
COPY --from=build /app /app
USER 65534
EXPOSE 8080
ENTRYPOINT ["/app"]