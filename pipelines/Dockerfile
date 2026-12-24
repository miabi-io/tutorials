ARG RUNTIME=alpine:3.20.0
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /server .

FROM ${RUNTIME}
COPY --from=build /server /server
COPY build.json /build.json
USER 65532
EXPOSE 8080
ENTRYPOINT ["/server"]
