# Projects Transaction

project simpel untuk melakukan transaction pengiriman uang dan monitoring keuangan secara realtime.

# Techology

- Go
- Postgres
- RabbitMQ
- Docker

# Architecture

![Architecture](./architecture.png)

# topology rabbit mq

![topology](./topology.png)

# database schema

![database schema](./database_schema.png)

# Feature

- graceful shutdown
- retry mechanism
- sse realtime
- logging & request tracking by uuid
- async processing
- acid database
- panic recovery
- idempotency checking by reference_id
- timeout db
- timeout api

# Cara Menjalankan

1.  pastikan anda sudah menginstall
    - Go version penggunaan saat ini 1.25.4
    - postgres
    - rabbitmq
    - docker or podman include compose (optional)
2.  jika anda menggunakan docker anda bisa menjalankan perintah pastikan file docker-compose.yaml sudah sesuai dengan kebutuhan anda

    ```bash
    docker compose up -d --build
    ```

3.  setting config.yaml sesaui dengan kebutuhan anda, secara default sudah saya set.

4.  pada path file internal/client/postgres/changelog/transactions.sql anda bisa menjalankannya terlebih dahulu, anda juga bisa melakukan setting manual terlebih dahulu seperti buffered_shared and max connections pada config postgres
    sebagai contoh data accounts memiliki default balance 500000

5.  kemudian jika anda biasa menggunakan make anda bisa menjalankan perintah
    - untuk menjalankan api

    ```bash
    make run-api
    ```

    - untuk menjalankan worker

    ```bash
    make run-worker
    ```

6.  anda bisa melakukan testing menggunakan api dokumentasi postman file nvx-transactions.postman_collection.json
    terdapan 3 api akses
    `    POST http://localhost:8081/transactions
GET http://localhost:8081/transactions/stream
GET http://localhost:8081/accounts`
    pastikan anda telah men set env variable global postman sebelu melakuakn hit api
