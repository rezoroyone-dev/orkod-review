### Build and install packages
FROM golang:1.15.7-alpine as build-go
RUN apk add git

COPY ./src/phealing /opt/PhealingServer/code

WORKDIR /opt/PhealingServer/code
RUN go clean
RUN go get github.com/rakyll/statik

# RUN go install main
RUN statik -f -src=assets -dest=./resources -include=*.jpg,*.png,*.txt,*.html,*.css,*.js,*.ico,*.json,*.ogg,*.wav,*.woff2,*.pdf
RUN mkdir /opt/PhealingServer/bin
RUN go build -ldflags "-s -w" -o /opt/PhealingServer/bin/PranicServer

# RUN cp /opt/PhealingServer/bin/PranicServer /opt/PhealingServer/dataRoot/PranicServer

### Final image
FROM alpine:latest
# FROM debian:10-slim
LABEL name="PhealingServer"

COPY --from=build-go /opt/PhealingServer/bin/PranicServer /opt/PhealingServer/bin/PranicServer
COPY ./volumes/PhealingServer/dataRoot /opt/PhealingServer/dataRoot
# COPY --from=build-go /opt/PhealingServer/code/config.json /opt/PhealingServer/bin/config.json

# Cleanup source code from image
RUN rm -fr /opt/PhealingServer/code

# WORKDIR /opt/PhealingServer/dataRoot
WORKDIR /opt/PhealingServer

CMD [ "/opt/PhealingServer/bin/PranicServer", "-config=/opt/PhealingServer/dataRoot/config.json" ]
