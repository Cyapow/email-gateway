# Central Email Gateway

A high-performance, secure, and unified email relay and gateway written in Go. This service acts as a central hub for multiple applications (Laravel, PHP, Node.js, etc.) to send emails through various external providers while maintaining a full audit trail, centralized management, and robust security.

## 🚀 Key Features

- **Secure SMTP Inbound**: Mandatory SASL PLAIN authentication with TLS/STARTTLS support.
- **Modern REST API**: Flexible JSON-based API for modern application integration.
- **Service-Based Attribution**: Track every email back to a specific application or site via unique credentials.
- **IP Access Control**: Restrict email sending to specific server IPs or CIDR ranges per service.
- **Multi-Provider Support**: Dispatch emails via Mailgun, SendGrid, MailerSend, or custom SMTP relays.
- **Intelligent Queueing**: Redis-backed asynchronous processing with automatic retries and dead-letter handling.
- **Unified Audit Log**: Full visibility into every email sent, including delivery status and provider details.
- **Data Lifecycle Management**: Automatic migration of 12-month-old email content to S3-compatible storage.
- **Dashboard with 2FA**: Secure Next.js monitoring dashboard with TOTP, Passkeys, and OAuth support (Google, GitHub, Microsoft).
- **Proactive Alerting**: Instant notifications via Slack, Discord, or fallback email on repeated delivery failures.

## 🛠 Tech Stack

- **Backend**: Go 1.26+, Gin (API), go-smtp (SMTP Server)
- **Frontend**: Next.js 16+, TypeScript, Tailwind CSS
- **Storage**: PostgreSQL (Metadata/Audit), Redis (Queue), S3 (Long-term Archival)
- **Security**: JWT, Argon2/Bcrypt, WebAuthn (Passkeys), TOTP

## 🏗 Architecture

```mermaid
graph TD
    A[Apps / Sites] -- SMTP / REST --> B[Email Gateway]
    B --> C[(Postgres Audit Store)]
    B --> D[Redis Queue]
    D --> E[Dispatcher Worker]
    E --> F[Mailgun / SendGrid / etc.]
    E -- On Success/Fail --> C
    E -- On Alert Threshold --> G[Slack/Discord Alerts]
    H[Retention Worker] -- 12 Months Old --> C
    H --> I[(S3 Archival)]
    J[Next.js Dashboard] -- Manage / Auth --> B
```

## 🚦 Quick Start

### 1. Prerequisites
Ensure you have the following installed:
- Go 1.26+
- Node.js 20+
- PostgreSQL & Redis
- (Optional) S3-compatible storage

### 2. Configuration
Set the following environment variables before running the services:
```env
# Database & Redis
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=yourpass
DB_NAME=email_gateway
REDIS_ADDR=localhost:6379

# SMTP Server
SMTP_ADDR=:2525
SMTP_TLS_CERT=path/to/cert.pem
SMTP_TLS_KEY=path/to/key.pem

# Auth & Security
JWT_SECRET=your-secure-secret
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=change-me

# OAuth (Optional)
GOOGLE_CLIENT_ID=...
GITHUB_CLIENT_ID=...
```

### 3. Run the Services
```bash
# Start the Gateway (API + SMTP)
go run cmd/gateway/main.go

# Start the Background Worker
go run cmd/worker/main.go

# Start the Dashboard
cd dashboard && npm run dev
```

## 📖 Documentation
Detailed guides are available in the `docs/` directory:
- [**Setup Prerequisites**](docs/setup.md)
- [**Local Development**](docs/local-development.md)
- [**Production Deployment**](docs/deployment.md)
- [**Testing Guide**](docs/testing.md)

## 🔒 Security
Every email sent through the gateway must be authenticated.
- **SMTP**: Use the username and password generated in the Dashboard "Services" section.
- **API**: Include a `Bearer <JWT_TOKEN>` in the `Authorization` header.

## 📄 License
MIT
