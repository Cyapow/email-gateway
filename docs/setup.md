# Setup Prerequisites

To run the Central Email Gateway, you will need the following infrastructure and tools.

## Infrastructure
- **PostgreSQL**: Stores email metadata, audit logs, and service configurations.
- **Redis**: Used by Asynq for background job queueing and retries.
- **S3-compatible Object Storage**: (Optional but recommended) For long-term archival of email content. Supported: AWS S3, Minio, DigitalOcean Spaces, etc.

## Software Requirements
- **Go 1.26+**: Required to compile and run the gateway and worker services.
- **Node.js 22+**: Required for the Next.js dashboard.
- **Docker & Docker Compose**: (Optional) Recommended for running dependencies like Postgres and Redis easily.

## Environment Variables
The application is configured via environment variables. Ensure these are set in your environment or a `.env` file.

### Backend (Gateway & Worker)
- `DB_HOST`: PostgreSQL host (default: `localhost`)
- `DB_PORT`: PostgreSQL port (default: `5432`)
- `DB_USER`: PostgreSQL user (default: `postgres`)
- `DB_PASSWORD`: PostgreSQL password
- `DB_NAME`: PostgreSQL database name (default: `email_gateway`)
- `REDIS_ADDR`: Redis address (default: `localhost:6379`)
- `SMTP_ADDR`: Address for the inbound SMTP server (default: `:2525`)
- `API_ADDR`: Address for the REST API (default: `:8080`)
- `S3_BUCKET_NAME`: Name of your S3 bucket
- `AWS_REGION`: AWS region for S3
- `ALERT_WEBHOOK_URL`: Slack or Discord webhook URL for delivery failure alerts

### Dashboard (Next.js)
- `NEXT_PUBLIC_API_URL`: URL of the Gateway API (default: `http://localhost:8080`)
