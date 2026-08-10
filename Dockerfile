FROM alpine:latest
RUN apk add --no-cache curl
CMD ["sh", "-c", "while true; do echo -e 'HTTP/1.1 200 OK\n\nHello World dari Jenkins, Harbor, dan Argo CD!' | nc -l -p 80; done"]
