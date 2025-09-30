FROM  golang:1.25

COPY . /go/src/github.com/d1agnoze/oteldriver
RUN mkdir -p  /run/docker/plugins
RUN cd /go/src/github.com/d1agnoze/oteldriver && go build --ldflags '-extldflags "-static"' -o /usr/bin/otel-log-driver
