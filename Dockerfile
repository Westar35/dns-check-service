FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/dns-check-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/dns-check-service /dns-check-service

EXPOSE 8080
ENTRYPOINT ["/dns-check-service"]
