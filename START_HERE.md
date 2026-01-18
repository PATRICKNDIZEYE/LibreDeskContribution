# 🚀 Start Here - Run LibreDesk

## Current Status ✅

- ✅ Database `libredesk` exists
- ✅ Schema installed
- ✅ Multi-tenancy migration completed

## Run the Application

### Option 1: Quick Run (Development)

```bash
# Just run it directly
go run ./cmd --config config.toml
```

### Option 2: Build Then Run

```bash
# Build the binary
go build -o libredesk ./cmd

# Run it
./libredesk --config config.toml
```

### Option 3: Using Makefile

```bash
make run-backend
```

## First Time Setup (If Needed)

If you haven't set the system user password yet:

```bash
go run ./cmd --set-system-user-password --config config.toml
```

Enter a password when prompted (remember it for login).

## Access the Application

1. **Open browser**: http://localhost:9000
2. **Login with**:
   - Email: `System`
   - Password: (the one you set above)

## What You'll See

- Admin dashboard
- Multi-tenant organization management
- Widget channel support
- All the features with organization isolation

## Quick Commands Reference

```bash
# Run application
go run ./cmd --config config.toml

# Set system password
go run ./cmd --set-system-user-password --config config.toml

# Check if running
curl http://localhost:9000

# Stop: Press Ctrl+C in the terminal
```

## Troubleshooting

**Port already in use?**
```bash
# Check what's using port 9000
lsof -i :9000

# Or change port in config.toml:
# [app.server]
# address = "0.0.0.0:9001"
```

**Can't connect to database?**
```bash
# Test connection
PGPASSWORD=andhani179 psql -U postgres -d libredesk -c "SELECT 1;"
```

**Need to reinstall?**
```bash
# Reinstall schema (WARNING: This will drop all data!)
go run ./cmd --install --yes --config config.toml
go run ./cmd --upgrade --yes --config config.toml
```

## Next Steps After Running

1. Login to admin panel
2. Create a widget inbox
3. Test multi-tenant isolation
4. Create additional organizations
