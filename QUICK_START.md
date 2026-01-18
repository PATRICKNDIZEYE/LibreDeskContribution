# Quick Start Guide - LibreDesk with Multi-Tenancy

## Prerequisites Check

Before starting, ensure you have:
- PostgreSQL running (check with: `pg_isready`)
- Redis running (check with: `redis-cli ping`)
- Go installed (check with: `go version`)

## Step-by-Step Setup

### 1. Database Preparation

```bash
# Create database
psql -U postgres -c "CREATE DATABASE libredesk;"
```

### 2. Configuration

The `config.toml` file has been pre-configured with:
- Database user: `postgres`
- Database password: `andhani179`
- Database name: `libredesk`
- Host: `localhost`

**Important**: Update the encryption key in `config.toml`:

```bash
# Generate a secure encryption key
openssl rand -hex 16

# Copy the output and update in config.toml:
# encryption_key = "paste-generated-key-here"
```

### 3. Install Database Schema

```bash
go run cmd/main.go --install --yes --config config.toml
```

### 4. Run Migrations (Multi-Tenancy Setup)

```bash
go run cmd/main.go --upgrade --yes --config config.toml
```

This migration will:
- ✅ Create `organizations` table
- ✅ Add `organization_id` to all tables
- ✅ Create default organization
- ✅ Migrate existing data
- ✅ Add 'widget' channel type

### 5. Set System User Password

```bash
go run cmd/main.go --set-system-user-password --config config.toml
```

Enter a secure password when prompted.

### 6. Build and Run

```bash
# Build
go build -o libredesk cmd/main.go

# Run
./libredesk --config config.toml
```

### 7. Access Application

Open browser: `http://localhost:9000`

Login with system user credentials.

## Testing Widget Webhook

### Create Widget Inbox

1. Login to LibreDesk admin panel
2. Go to Inboxes → Create New
3. Select "widget" as channel type
4. Configure:
   - Name: "Support Widget"
   - Webhook Secret: Generate with `openssl rand -hex 16`
   - Save the inbox ID (you'll need it for webhook URL)

### Test Webhook

```bash
#!/bin/bash

# Configuration
INBOX_ID=1  # Replace with your inbox ID
WEBHOOK_SECRET="your-webhook-secret-here"
BASE_URL="http://localhost:9000"

# Test payload
PAYLOAD='{
  "message": "Hello from widget!",
  "customer": {
    "email": "customer@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }
}'

# Generate HMAC signature
SIGNATURE=$(echo -n "$PAYLOAD" | openssl dgst -sha256 -hmac "$WEBHOOK_SECRET" | sed 's/^.* //')

# Send webhook
curl -X POST "$BASE_URL/api/v1/widget/webhook/$INBOX_ID" \
  -H "Content-Type: application/json" \
  -H "X-Widget-Signature: sha256=$SIGNATURE" \
  -d "$PAYLOAD"
```

Expected response:
```json
{
  "status": "success",
  "message": "Message received"
}
```

## Verify Installation

### Check Database Schema

```bash
psql -U postgres -d libredesk -c "\dt"  # List all tables
psql -U postgres -d libredesk -c "SELECT * FROM organizations;"  # Check organizations
psql -U postgres -d libredesk -c "SELECT id, name, channel FROM inboxes;"  # Check inboxes
```

### Check Migrations

```bash
psql -U postgres -d libredesk -c "SELECT value FROM settings WHERE key = 'migrations';"
```

Should show: `["v0.10.0"]` or higher.

### Check Widget Channel

```bash
psql -U postgres -d libredesk -c "SELECT unnest(enum_range(NULL::channels));"
```

Should include: `email` and `widget`.

## Common Issues

### "relation does not exist"
- Run `--install` first: `go run cmd/main.go --install --yes --config config.toml`

### "database connection failed"
- Check PostgreSQL is running: `pg_isready`
- Verify credentials in `config.toml`
- Check database exists: `psql -U postgres -l | grep libredesk`

### "migration failed"
- Ensure `--install` completed successfully
- Check database logs
- Verify no manual schema changes were made

### Widget webhook returns 401
- Verify webhook secret matches inbox configuration
- Check HMAC signature is correctly computed
- Ensure `X-Widget-Signature` header format: `sha256=<hex>`

### Widget webhook returns 400
- Verify inbox ID in URL is correct
- Check payload format matches expected JSON structure
- Ensure `message` and `customer.email` fields are present

## Next Steps

- Read `SETUP.md` for detailed configuration options
- Review widget channel documentation for integration details
- Check `README.md` for additional features and usage

## Getting Help

- Check application logs for detailed error messages
- Review database logs for SQL errors
- Verify all prerequisites are installed and running
- Ensure configuration file syntax is correct (TOML format)

