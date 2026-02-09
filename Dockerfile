FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN go build -o /agent .

FROM alpine:3.20
COPY --from=build /agent /agent
EXPOSE 8080
CMD ["/agent"]
