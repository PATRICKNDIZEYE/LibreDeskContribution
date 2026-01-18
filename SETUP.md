# LibreDesk Setup and Installation Guide

This guide will help you set up and run LibreDesk with multi-tenancy support and widget channel integration.

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Redis 6 or higher
- Node.js 18+ and pnpm (for frontend development, optional)

## Quick Start

### 1. Database Setup

First, ensure PostgreSQL is running and create a database:

```bash
# Connect to PostgreSQL
psql -U postgres

# Create database
CREATE DATABASE libredesk;

# Exit psql
\q
```

### 2. Configuration

Copy the sample configuration file:

```bash
cp config.sample.toml config.toml
```

Edit `config.toml` and update the database credentials:

```toml
[db]
host = "localhost"
port = 5432
user = "postgres"
password = "andhani179"  # Update with your password
database = "libredesk"
ssl_mode = "disable"
max_open = 30
max_idle = 30
max_lifetime = "300s"
```

Also configure Redis:

```toml
[redis]
address = "localhost:6379"
user = ""
password = ""
db = 0
```

**Important**: Generate an encryption key for sensitive data (inbox configurations, etc.):

```bash
openssl rand -hex 16
```

Update the encryption key in `config.toml`:

```toml
[app]
encryption_key = "your-generated-32-character-hex-string"
```

### 3. Install Database Schema

Run the database installation:

```bash
go run cmd/main.go --install --yes --config config.toml
```

This will:
- Create all database tables
- Create default organizations table
- Insert default data (roles, statuses, priorities, etc.)

### 4. Run Database Migrations

After installation, run migrations to apply multi-tenancy changes:

```bash
go run cmd/main.go --upgrade --yes --config config.toml
```

This will:
- Create the `organizations` table
- Add `organization_id` columns to all tenant-scoped tables
- Create a default organization
- Migrate all existing data to the default organization
- Add the 'widget' channel type to the channels enum

### 5. Build the Application

Build the application:

```bash
go build -o libredesk cmd/main.go
```

Or use Make:

```bash
make build
```

### 6. Run the Application

Start the server:

```bash
./libredesk --config config.toml
```

Or:

```bash
make run
```

The application will start on `http://localhost:9000` (or the port specified in your config).

### 7. Set System User Password

Set the password for the system user (first-time setup):

```bash
./libredesk --set-system-user-password --config config.toml
```

You'll be prompted to enter a password.

### 8. Access the Application

- Open your browser and navigate to `http://localhost:9000`
- Log in with the system user credentials you just set

## Docker Setup (Alternative)

If you prefer using Docker:

1. Update `docker-compose.yml` with your database credentials or use environment variables:

```bash
export POSTGRES_USER=postgres
export POSTGRES_PASSWORD=andhani179
export POSTGRES_DB=libredesk
```

2. Build and run:

```bash
docker-compose up -d
```

The application will automatically:
- Install the database schema
- Run migrations
- Start the server

## Features

### Multi-Tenancy

LibreDesk now supports multiple organizations:

- Each organization has isolated data (users, conversations, inboxes, etc.)
- Users belong to an organization (except system user)
- All queries are filtered by `organization_id` for data isolation
- Default organization is created during migration

### Widget Channel

A new widget channel allows customer websites to send support messages via webhooks:

#### Setting Up a Widget Inbox

1. Create a new inbox in the LibreDesk admin panel
2. Select "widget" as the channel type
3. Configure:
   - **Webhook Secret**: A secret token used for HMAC signature validation
   - **Webhook URL** (optional): For two-way communication
   - **Allowed Origins** (optional): CORS origins for widget script

#### Widget Webhook Endpoint

The widget webhook endpoint is available at:

```
POST /api/v1/widget/webhook/{inbox_id}
```

**Authentication**: Uses HMAC-SHA256 signature validation via `X-Widget-Signature` header.

**Request Format**:

```json
{
  "message": "Customer message text",
  "customer": {
    "email": "customer@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "custom_attributes": {}
  },
  "metadata": {},
  "attachments": []
}
```

**Signature Validation**:

The webhook validates requests using HMAC-SHA256:
- Compute: `HMAC-SHA256(body, webhook_secret)`
- Header format: `X-Widget-Signature: sha256=<hex_encoded_hash>`

**Example cURL Request**:

```bash
#!/bin/bash

INBOX_ID=1
WEBHOOK_SECRET="your-webhook-secret"
MESSAGE='{"message":"Hello","customer":{"email":"test@example.com","first_name":"Test"}}'
SIGNATURE=$(echo -n "$MESSAGE" | openssl dgst -sha256 -hmac "$WEBHOOK_SECRET" | sed 's/^.* //')

curl -X POST http://localhost:9000/api/v1/widget/webhook/$INBOX_ID \
  -H "Content-Type: application/json" \
  -H "X-Widget-Signature: sha256=$SIGNATURE" \
  -d "$MESSAGE"
```

## Configuration Reference

### Database Configuration

```toml
[db]
host = "localhost"           # Database host
port = 5432                  # Database port
user = "postgres"            # Database user
password = "password"        # Database password
database = "libredesk"       # Database name
ssl_mode = "disable"         # SSL mode: disable, require, verify-ca, verify-full
max_open = 30                # Maximum open connections
max_idle = 30                # Maximum idle connections
max_lifetime = "300s"        # Connection lifetime
```

### Redis Configuration

```toml
[redis]
address = "localhost:6379"   # Redis address
user = ""                    # Redis username (optional)
password = ""                # Redis password (optional)
db = 0                       # Redis database number
```

### Server Configuration

```toml
[app.server]
address = "0.0.0.0:9000"     # Server address
read_timeout = "5s"          # Request read timeout
write_timeout = "5s"         # Request write timeout
max_body_size = 104857600    # Max request body size (100MB)
```

## Command Line Options

- `--install`: Install database schema
- `--upgrade`: Run database migrations
- `--set-system-user-password`: Set system user password
- `--config <path>`: Path to configuration file
- `--yes`: Skip confirmation prompts
- `--idempotent-install`: Make install idempotent (safe to run multiple times)

## Troubleshooting

### Database Connection Issues

- Verify PostgreSQL is running: `pg_isready`
- Check credentials in `config.toml`
- Ensure database exists: `psql -U postgres -l`
- Check PostgreSQL logs for errors

### Migration Issues

- Ensure you've run `--install` before `--upgrade`
- Check database logs for migration errors
- Verify all previous migrations completed successfully
- Check `settings` table for migration version: `SELECT value FROM settings WHERE key = 'migrations';`

### Widget Webhook Issues

- Verify inbox ID in the URL path
- Check webhook secret matches between inbox config and request
- Ensure HMAC signature is correctly computed
- Check application logs for detailed error messages
- Verify inbox channel is set to "widget"

## Development

### Building

```bash
# Build binary
make build

# Build with version info
make build-version
```

### Running Tests

```bash
go test ./...
```

### Frontend Development

```bash
cd frontend
pnpm install
pnpm dev
```

## Architecture

### Multi-Tenancy Model

- **Shared Database**: All organizations share the same database
- **Logical Separation**: Data is isolated by `organization_id` foreign keys
- **Default Organization**: Created automatically during migration
- **System User**: Organization-agnostic (can access all organizations for administration)

### Widget Channel Architecture

- **Webhook-Based**: Messages are received via HTTP POST requests
- **HMAC Authentication**: All requests are validated using HMAC-SHA256 signatures
- **Message Flow**: Webhook → Inbox → Conversation Manager → Agent UI
- **Contact Creation**: Contacts are automatically created/updated from webhook payload

## Security Considerations

1. **Encryption Key**: Keep your encryption key secure and never commit it to version control
2. **Database Credentials**: Use environment variables or secure config management in production
3. **Widget Webhook Secret**: Use strong, random secrets for widget inboxes
4. **SSL/TLS**: Enable SSL for database connections in production
5. **HTTPS**: Always use HTTPS in production for the webhook endpoints

## Support

For issues, questions, or contributions, please refer to the main README.md or project documentation.

