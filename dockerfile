# build stage 
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .

RUN go mod tidy && CGO_ENABLED=0 go build -o /out/fraud-rules-api ./cmd/server

# runtime stage: small image
FROM alpine:3.20
RUN adduser -D -u 10001 app
USER app
COPY --from=build /out/fraud-rules-api /fraud-rules-api
EXPOSE 8080
ENTRYPOINT ["/fraud-rules-api"]