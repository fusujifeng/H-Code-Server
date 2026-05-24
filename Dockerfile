FROM alpine:3.21

RUN mkdir -p /app/data
WORKDIR /app

COPY hcode-server-linux .
RUN chmod +x hcode-server-linux
COPY config.yaml .

EXPOSE 8080

CMD ["./hcode-server-linux"]
