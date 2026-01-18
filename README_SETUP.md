# LibreDesk - Setup and Running Guide

## Quick Start

This guide will help you set up and run LibreDesk with your PostgreSQL database.

### Current Configuration

The `config.toml` file is configured with:
- **PostgreSQL User**: `postgres`
- **PostgreSQL Password**: `andhani179`
- **Database Name**: `libredesk` (create this first)
- **Host**: `localhost`
- **Port**: `5432`

## Step-by-Step Setup

### 1. Create Database

```bash
# Connect to PostgreSQL
psql -U postgres

# Enter password when prompted: andhani179

# Create database
CREATE DATABASE libredesk;

# Exit
\q
```

### 2. Generate Encryption Key

```bash
openssl rand -hex 16
```

Copy the 32-character output and update `config.toml`:

```toml
[app]
encryption_key = "paste-your-generated-key-here"
```

### 3. Install Database Schema

```bash
go run cmd/main.go --install --yes --config config.toml
```

### 4. Run Migrations (Multi-Tenancy)

```bash
go run cmd/main.go --upgrade --yes --config config.toml
```

### 5. Set System User Password

```bash
go run cmd/main.go --set-system-user-password --config config.toml
```

Enter a password when prompted (remember this for login).

### 6. Run Application

```bash
# Build
go build -o libredesk cmd/main.go

# Run
./libredesk --config config.toml
```

Or run directly:

```bash
go run cmd/main.go --config config.toml
```

### 7. Access Application

- Open browser: `http://localhost:9000`
- Username: `System`
- Password: The password you set in step 5

## Documentation Files

- **RUNNING.md** - Detailed step-by-step running guide
- **QUICK_START.md** - Quick reference guide
- **SETUP.md** - Comprehensive setup and configuration guide

## Features Implemented

### ✅ Multi-Tenancy
- Organizations table created
- All data isolated by organization_id
- Default organization created automatically
- Users belong to organizations

### ✅ Widget Channel
- New "widget" channel type added
- Webhook endpoint: `POST /api/v1/widget/webhook/{inbox_id}`
- HMAC-SHA256 signature authentication
- Automatic contact creation from webhook payload

## Testing Widget Webhook

1. Create a widget inbox in the admin panel
2. Get the inbox ID and webhook secret
3. Use the test script in `RUNNING.md` to send a test message

## Troubleshooting

See `RUNNING.md` for detailed troubleshooting steps.

Common issues:
- Database connection: Check PostgreSQL is running (`pg_isready`)
- Migration errors: Ensure `--install` ran successfully first
- Widget webhook 401: Verify webhook secret matches

## Next Steps

1. Read `RUNNING.md` for detailed instructions
2. Check `SETUP.md` for configuration options
3. Review widget channel documentation
4. Explore multi-tenancy features in the admin panel

