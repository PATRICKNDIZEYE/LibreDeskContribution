# Running LibreDesk - Step by Step Guide

This guide will help you run LibreDesk with the provided PostgreSQL credentials.

## Current Configuration

The `config.toml` file has been configured with:
- **Database User**: `postgres`
- **Database Password**: `andhani179`
- **Database Name**: `libredesk` (you need to create this)
- **Host**: `localhost`
- **Port**: `5432`

## Prerequisites

Ensure you have:
1. ✅ PostgreSQL running
2. ✅ Redis running (optional but recommended)
3. ✅ Go installed (for running from source)

## Step 1: Create the Database

```bash
# Connect to PostgreSQL (you'll be prompted for password: andhani179)
psql -U postgres

# Create the database
CREATE DATABASE libredesk;

# Verify it was created
\l

# Exit PostgreSQL
\q
```

## Step 2: Generate Encryption Key

Generate a secure encryption key:

```bash
openssl rand -hex 16
```

Copy the output (32 characters) and update `config.toml`:

```toml
[app]
encryption_key = "paste-your-generated-key-here"
```

## Step 3: Install Database Schema

Install the initial database schema:

```bash
go run cmd/main.go --install --yes --config config.toml
```

This will create all necessary tables.

## Step 4: Run Migrations (Multi-Tenancy)

Run the migration to add multi-tenancy support:

```bash
go run cmd/main.go --upgrade --yes --config config.toml
```

This migration will:
- Create `organizations` table
- Add `organization_id` columns to all tenant-scoped tables
- Create a default organization
- Migrate existing data to the default organization
- Add 'widget' channel type

## Step 5: Set System User Password

Set the password for the system user (you'll need this to login):

```bash
go run cmd/main.go --set-system-user-password --config config.toml
```

Enter a secure password when prompted (e.g., `admin123` or something more secure).

## Step 6: Build and Run

### Option A: Run from Source (Development)

```bash
go run cmd/main.go --config config.toml
```

### Option B: Build Binary First (Production)

```bash
# Build the application
go build -o libredesk cmd/main.go

# Run the binary
./libredesk --config config.toml
```

## Step 7: Access the Application

1. Open your web browser
2. Navigate to: `http://localhost:9000`
3. Login with:
   - **Username**: `System`
   - **Password**: The password you set in Step 5

## Verification Checklist

✅ Database created: `psql -U postgres -l | grep libredesk`  
✅ Schema installed: Check logs for "Installation successful"  
✅ Migrations run: Check logs for "Migration v0.10.0 completed"  
✅ Server running: `curl http://localhost:9000` returns HTML  
✅ Can login: Successfully login at `http://localhost:9000`

## Testing Widget Webhook

### 1. Create a Widget Inbox

1. Login to LibreDesk admin panel
2. Navigate to **Settings → Inboxes**
3. Click **Create New Inbox**
4. Select **Channel**: `widget`
5. Fill in:
   - **Name**: "Support Widget"
   - **Webhook Secret**: Generate with `openssl rand -hex 16`
6. Click **Save**
7. **Note the Inbox ID** (you'll see it in the URL or list)

### 2. Test the Webhook

Create a test script `test_widget.sh`:

```bash
#!/bin/bash

# Configuration - UPDATE THESE VALUES
INBOX_ID=1  # Replace with your actual inbox ID from step above
WEBHOOK_SECRET="your-webhook-secret-from-inbox-config"
BASE_URL="http://localhost:9000"

# Test payload
PAYLOAD='{
  "message": "Hello! I need help with my order.",
  "customer": {
    "email": "customer@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }
}'

# Generate HMAC-SHA256 signature
SIGNATURE=$(echo -n "$PAYLOAD" | openssl dgst -sha256 -hmac "$WEBHOOK_SECRET" | sed 's/^.* //')

# Send the webhook request
echo "Sending webhook to: $BASE_URL/api/v1/widget/webhook/$INBOX_ID"
echo "Signature: sha256=$SIGNATURE"
echo ""

curl -X POST "$BASE_URL/api/v1/widget/webhook/$INBOX_ID" \
  -H "Content-Type: application/json" \
  -H "X-Widget-Signature: sha256=$SIGNATURE" \
  -d "$PAYLOAD" \
  -v

echo ""
echo "Done!"
```

Make it executable and run:

```bash
chmod +x test_widget.sh
./test_widget.sh
```

**Expected Response**:
```json
{
  "status": "success",
  "message": "Message received"
}
```

## Troubleshooting

### Problem: "database connection failed"

**Solution**:
```bash
# Check PostgreSQL is running
pg_isready

# Test connection manually
psql -U postgres -d libredesk -c "SELECT 1;"
```

### Problem: "relation does not exist"

**Solution**:
- Run installation: `go run cmd/main.go --install --yes --config config.toml`

### Problem: "migration failed"

**Solution**:
- Ensure you ran `--install` first
- Check database logs: `tail -f /var/log/postgresql/postgresql-*.log`
- Verify migration version: `psql -U postgres -d libredesk -c "SELECT value FROM settings WHERE key = 'migrations';"`

### Problem: Widget webhook returns 401 (Unauthorized)

**Solution**:
- Verify webhook secret matches the inbox configuration exactly
- Check HMAC signature calculation
- Ensure header format: `X-Widget-Signature: sha256=<hex>`

### Problem: Widget webhook returns 400 (Bad Request)

**Solution**:
- Verify inbox ID in URL path is correct
- Check JSON payload format
- Ensure required fields: `message`, `customer.email`, `customer.first_name`

### Problem: Cannot connect to Redis

**Solution**:
- Redis is optional but recommended
- Start Redis: `redis-server` (or `brew services start redis` on macOS)
- Or remove Redis requirement (check if code allows this)

## Next Steps

- ✅ Read `SETUP.md` for detailed configuration options
- ✅ Check `QUICK_START.md` for quick reference
- ✅ Review widget channel documentation
- ✅ Explore multi-tenancy features

## Production Deployment

For production:

1. **Change encryption key** to a secure random value
2. **Enable SSL** for database: `ssl_mode = "require"`
3. **Use HTTPS** with reverse proxy (nginx/traefik)
4. **Set strong passwords** for all users
5. **Enable secure cookies**: Keep `disable_secure_cookies = false`
6. **Configure backups** for PostgreSQL
7. **Set up monitoring** and logging
8. **Use environment variables** instead of config file for sensitive data

## Environment Variables

You can override config values using environment variables:

```bash
export LIBREDESK_DB__USER=postgres
export LIBREDESK_DB__PASSWORD=andhani179
export LIBREDESK_DB__HOST=localhost
export LIBREDESK_DB__PORT=5432
export LIBREDESK_DB__DATABASE=libredesk
export LIBREDESK_APP__ENCRYPTION_KEY="your-encryption-key"

# Then run without --config (or still use it for other settings)
go run cmd/main.go
```

Environment variables use double underscore `__` for nested config keys.

