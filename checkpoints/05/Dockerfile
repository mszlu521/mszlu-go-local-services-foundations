FROM golang:1.25-alpine@sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59 AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/notes .

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN mkdir -p /data && chown 10001:10001 /data
COPY --from=build /out/notes /usr/local/bin/notes
USER 10001:10001
ENV APP_ADDR=0.0.0.0:8080 APP_DATA_DIR=/data
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/notes"]
