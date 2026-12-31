FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /server .

FROM alpine:3
COPY --from=build /server /server
USER nobody
ENTRYPOINT ["/server"]
