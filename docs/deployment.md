# Production Deployment

For production, it is recommended to run the services using a process manager like `systemd` or inside Docker containers.

## 1. Using Docker Compose
A `docker-compose.yml` file can orchestrate all components.

```yaml
services:
  gateway:
    build: .
    command: /app/gateway
    env_file: .env
    ports:
      - "25:2525"
      - "8080:8080"
    depends_on:
      - db
      - redis

  worker:
    build: .
    command: /app/worker
    env_file: .env
    depends_on:
      - db
      - redis

  db:
    image: postgres:15
    volumes:
      - postgres_data:/var/lib/postgresql/data
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}

  redis:
    image: redis:7
```

## 2. TLS and Security
In production, you MUST use TLS for SMTP. 

### Let's Encrypt with Certbot:
```bash
certbot certonly --standalone -d gateway.example.com
export SMTP_TLS_CERT=/etc/letsencrypt/live/gateway.example.com/fullchain.pem
export SMTP_TLS_KEY=/etc/letsencrypt/live/gateway.example.com/privkey.pem
```

## 3. Monitoring and Maintenance
- **Audit Logs**: Regularly check the dashboard for failed emails.
- **Queue Health**: Monitor Redis memory usage and Asynq dashboard (if enabled).
- **Archiving**: The retention worker automatically moves emails to S3 after 12 months. Ensure S3 credentials have `PutObject` permissions.
- **Alerts**: Configure `ALERT_WEBHOOK_URL` to receive immediate notifications on critical failures.
