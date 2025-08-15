FROM golang:1.19-alpine as build

WORKDIR /app

COPY go.mod ./

COPY go.sum ./

RUN go mod download

RUN go mod tidy

COPY . ./

RUN go build -o pluk-ps-redis-api-wrapper ./cmd/service

FROM alpine

COPY --from=build /app ./app

WORKDIR /app
# ENTRYPOINT ["tail", "-f", "/dev/null"]

EXPOSE 8080
CMD [ "./pluk-ps-redis-api-wrapper" ]
