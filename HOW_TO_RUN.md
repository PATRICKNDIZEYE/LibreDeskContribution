# How to Run LibreDesk - Quick Guide

## Prerequisites Check ✅

- ✅ PostgreSQL is running (confirmed)
- ⚠️ Database `libredesk` needs to be created
- ⚠️ Redis (optional but recommended)

## Quick Start (5 Steps)

### Step 1: Create the Database

```bash
# Create the database
psql -U postgres -c "CREATE DATABASE libredesk;"

# Verify it was created
psql -U postgres -l | grep libredesk
```

### Step 2: Verify Encryption Key

Your `config.toml` already has an encryption key set. If you want to generate a new one:

```bash
openssl rand -hex 16
# Then update config.toml [app] encryption_key = "your-key-here"
```

### Step 3: Install Database Schema

```bash
go run ./cmd --install --yes --config config.toml
```

This creates all the database tables.

### Step 4: Run Migration (Multi-Tenancy)

```bash
go run ./cmd --upgrade --yes --config config.toml
```

This adds:
- Organizations table
- organization_id columns
- Default organization
- Widget channel support

### Step 5: Set System User Password & Run

```bash
# Set password for the System user (you'll need this to login)
go run ./cmd --set-system-user-password --config config.toml

# Run the application
go run ./cmd --config config.toml
```

**Or build and run:**

```bash
# Build
go build -o libredesk ./cmd

# Run
./libredesk --config config.toml
```

## Access the Application

1. Open browser: **http://localhost:9000**
2. Login with:
   - **Email**: `System`
   - **Password**: The password you set in Step 5

## Alternative: Using Makefile

If you prefer using Make:

```bash
# Install dependencies (first time only)
make install-deps

# Run backend (development mode)
make run-backend
```

## Alternative: Using Docker Compose

If you want to use Docker:

```bash
# Update docker-compose.yml with your config
# Then run:
docker-compose up -d
```

## Verify Everything Works

```bash
# Check database tables exist
psql -U postgres -d libredesk -c "\dt" | head -20

# Check organizations table
psql -U postgres -d libredesk -c "SELECT * FROM organizations;"

# Check server is running
curl http://localhost:9000
```

## Troubleshooting

### "database does not exist"
→ Run Step 1 to create the database

### "relation does not exist"
→ Run Step 3 to install schema

### "connection refused"
→ Check PostgreSQL is running: `pg_isready`

### "migration failed"
→ Make sure you ran `--install` first (Step 3)

## Next Steps After Running

1. ✅ Login to the admin panel
2. ✅ Create a widget inbox (Settings → Inboxes → Create)
3. ✅ Test the widget webhook (see `test_widget.sh`)
4. ✅ Create additional organizations
5. ✅ Test multi-tenant isolation

## Need More Help?

- See `RUNNING.md` for detailed instructions
- See `QUICK_START.md` for quick reference
- See `SETUP.md` for configuration options

