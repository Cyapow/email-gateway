# Local Development Guide

Follow these steps to get the project running on your local machine for development and testing.

## 1. Run Dependencies
The easiest way to start PostgreSQL and Redis is using Docker:

```bash
docker run --name gateway-db -e POSTGRES_PASSWORD=password -p 5432:5432 -d postgres
docker run --name gateway-redis -p 6379:6379 -d redis
```

## 2. Compile and Run the Backend
You need to run both the `gateway` (handles SMTP/API) and the `worker` (handles dispatching).

### Start the Gateway:
```bash
export DB_PASSWORD=password
go run cmd/gateway/main.go
```

### Start the Worker:
```bash
export DB_PASSWORD=password
go run cmd/worker/main.go
```

## 3. Run the Dashboard
Navigate to the dashboard directory, install dependencies, and start the development server.

```bash
cd dashboard
npm install
npm run dev
```
The dashboard will be available at `http://localhost:3000`.

## 4. Testing SMTP with Authentication
You can use tools like `swaks` or a simple Go/Python script to test the authenticated SMTP relay.

### Generating TLS Certificates for Local Testing:
To test STARTTLS or SSL/TLS locally, generate a self-signed certificate:

```bash
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes
export SMTP_TLS_CERT=cert.pem
export SMTP_TLS_KEY=key.pem
```

### Testing with `swaks`:
First, create a Service in the dashboard to get a username/password.

```bash
swaks --to user@example.com --from system@gateway.local \
      --server localhost --port 2525 \
      --auth PLAIN --auth-user YOUR_USERNAME --auth-password YOUR_PASSWORD \
      --tlsc
```

## 5. Directory Structure
- `cmd/`: Entry points for gateway and worker.
- `internal/`: Private application code.
  - `api/`: REST API handlers.
  - `smtp/`: SMTP server implementation.
  - `models/`: Database models.
  - `queue/`: Redis queue and worker logic.
  - `storage/`: Database and S3 integration.
- `dashboard/`: Next.js frontend application.
