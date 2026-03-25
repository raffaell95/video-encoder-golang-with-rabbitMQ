FROM golang:1.26.1-alpine

ENV PATH="$PATH:/bin/bash"

# FFMPEG
RUN apk add --update ffmpeg bash make

WORKDIR /go/src

ENTRYPOINT ["tail", "-f", "/dev/null"]