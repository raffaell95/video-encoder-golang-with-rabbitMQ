# Video Encoder - Golang + RabbitMQ

Serviço de codificação de vídeos utilizando **Golang**, **FFmpeg** e **RabbitMQ**, com processamento assíncrono baseado em filas e armazenamento em **MinIO (S3 compatible)**.

---

## Sobre o projeto

Este projeto implementa um **pipeline de processamento de vídeo assíncrono**, onde arquivos são enviados para processamento via fila.

### Como funciona:

1. Um producer envia um job para o RabbitMQ
2. O worker (Go) consome a mensagem
3. O vídeo é processado com FFmpeg
4. O arquivo final é enviado para o MinIO
5. O status do job é atualizado

---

## Tecnologias utilizadas

- Go (Golang)  
- FFmpeg  
- RabbitMQ  
- Docker / Docker Compose  
- MinIO (S3 compatible storage)  

---

## Pré-requisitos

Antes de começar, você precisa ter instalado:

- Docker  
- Docker Compose  
- Go (opcional, caso rode fora do container)  

---

## Configuração do projeto

### Variaveis de ambiente
Crie o arquivo `.env`, Na raiz do projeto:  

DB_TYPE="postgres"  
DSN="dbname=encoder sslmode=disable user=SEU_USUARIO password=SUA_SENHA host=localhost"  
DB_TYPE_TEST="sqlite3"  
DSN_TEST=":memory:"  
ENV="dev"  
DEBUG=true  
AUTO_MIGRATE_DB=true  
localStoragePath="/tmp"  
inputBucketName="videos"  
outputBucketName="videos-upload"  
CONCURRENCY_UPLOAD=50  
CONCURRENCY_WORKERS=2  
RABBITMQ_DEFAULT_USER=rabbitmq  
RABBITMQ_DEFAULT_PASS=rabbitmq  
RABBITMQ_DEFAULT_HOST=localhost  
RABBITMQ_DEFAULT_PORT=5672  
RABBITMQ_DEFAULT_VHOST=/  
RABBITMQ_CONSUMER_NAME=app-name  
RABBITMQ_CONSUMER_QUEUE_NAME=videos  
RABBITMQ_NOTIFICATION_EX=amq.direct  
RABBITMQ_NOTIFICATION_ROUTING_KEY=jobs  
RABBITMQ_DLX=dlx  
MINIO_ENDPOINT=localhost:9000  
MINIO_ACCESS_KEY=SEU_USUARIO  
MINIO_SECRET_KEY=SUA_SENHA  
MINIO_USE_SSL=false  

---

### Como executar

```
cd video-encoder-golang-with-rabbitMQ
docker compose up -d 
```
Caso queira rodar sem docker:
```
cd video-encoder-golang-with-rabbitMQ
go run framework/cmd/server/server.go
```



