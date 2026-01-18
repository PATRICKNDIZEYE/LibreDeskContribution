# LibreDesk Documentation Index

This document provides an overview of all available documentation for LibreDesk setup and usage.

## 📚 Documentation Files

### Getting Started

1. **README_SETUP.md** - Quick overview and getting started guide
2. **QUICK_START.md** - Quick reference guide with essential commands
3. **RUNNING.md** - Detailed step-by-step guide for running LibreDesk
4. **SETUP.md** - Comprehensive setup and configuration documentation

## 🚀 Quick Start

For the fastest setup:

1. Read **README_SETUP.md** for overview
2. Follow **RUNNING.md** for detailed steps
3. Reference **QUICK_START.md** for quick commands

## 📖 Detailed Documentation

### Setup and Installation

- **SETUP.md** - Complete setup guide including:
  - Prerequisites
  - Configuration reference
  - Database setup
  - Multi-tenancy setup
  - Widget channel setup
  - Troubleshooting

### Running the Application

- **RUNNING.md** - Step-by-step guide covering:
  - Database creation
  - Configuration
  - Installation
  - Migrations
  - Running the server
  - Widget webhook testing

### Quick Reference

- **QUICK_START.md** - Quick command reference and verification steps

## 🔧 Configuration

### Current Configuration

The `config.toml` file is pre-configured with:

```toml
[db]
host = "localhost"
port = 5432
user = "postgres"
password = "andhani179"  # ⚠️ Change in production
database = "libredesk"
```

### Important Configuration Steps

1. **Generate Encryption Key**:
   ```bash
   openssl rand -hex 16
   ```
   Update `config.toml` with the generated key.

2. **Create Database**:
   ```bash
   psql -U postgres
   CREATE DATABASE libredesk;
   ```

3. **Install Schema**:
   ```bash
   go run cmd/main.go --install --yes --config config.toml
   ```

4. **Run Migrations**:
   ```bash
   go run cmd/main.go --upgrade --yes --config config.toml
   ```

## 🆕 New Features

### Multi-Tenancy

LibreDesk now supports multiple organizations with complete data isolation:

- **Organizations Table**: Stores organization information
- **Organization ID**: All tenant-scoped data includes `organization_id`
- **Default Organization**: Created automatically during migration
- **Data Isolation**: All queries filter by `organization_id`

**Tables with Organization ID**:
- users, teams, roles, inboxes
- conversations, messages
- tags, templates, macros
- SLA policies, business hours
- webhooks, views, automations
- custom attributes, media, activity logs
- And more...

### Widget Channel

New channel type for customer website integration:

- **Channel Type**: `widget`
- **Webhook Endpoint**: `POST /api/v1/widget/webhook/{inbox_id}`
- **Authentication**: HMAC-SHA256 signature validation
- **Payload Format**: JSON with customer and message data

**Configuration Fields**:
- `webhook_secret`: Secret for HMAC validation
- `webhook_url`: Optional callback URL
- `allowed_origins`: Optional CORS origins

## 🧪 Testing

### Widget Webhook Test Script

Use the included test script:

```bash
./test_widget.sh <inbox_id> <webhook_secret>
```

Example:
```bash
./test_widget.sh 1 my-secret-key-12345
```

### Manual Testing

See **RUNNING.md** for detailed testing instructions including:
- Creating widget inboxes
- Generating HMAC signatures
- Sending test requests
- Verifying responses

## 🔍 Troubleshooting

All documentation files include troubleshooting sections. Common issues:

1. **Database Connection**:
   - Check PostgreSQL is running: `pg_isready`
   - Verify credentials in `config.toml`
   - Ensure database exists

2. **Migration Issues**:
   - Run `--install` before `--upgrade`
   - Check migration version in database
   - Review database logs

3. **Widget Webhook**:
   - Verify webhook secret matches
   - Check HMAC signature calculation
   - Ensure correct inbox ID and channel type

## 📝 Migration Notes

### v0.10.0 Migration

The migration adds:

1. **Organizations Table**:
   ```sql
   CREATE TABLE organizations (
     id SERIAL PRIMARY KEY,
     name TEXT NOT NULL,
     slug TEXT NOT NULL UNIQUE,
     settings JSONB DEFAULT '{}',
     created_at TIMESTAMPTZ DEFAULT NOW(),
     updated_at TIMESTAMPTZ DEFAULT NOW()
   );
   ```

2. **Organization ID Columns**: Added to all tenant-scoped tables

3. **Default Organization**: Created during migration

4. **Widget Channel**: Added to `channels` enum type

### Migration Process

1. Creates organizations table
2. Creates default organization
3. Adds `organization_id` columns (nullable initially)
4. Updates all existing rows with default organization ID
5. Sets columns to NOT NULL
6. Adds foreign key constraints
7. Creates indexes
8. Updates unique constraints to include organization_id

## 🔐 Security Considerations

1. **Encryption Key**: Must be 32 characters, generate with `openssl rand -hex 16`
2. **Database Password**: Use strong passwords in production
3. **Widget Secret**: Generate strong secrets for webhook authentication
4. **HTTPS**: Always use HTTPS in production
5. **SSL Mode**: Enable SSL for database connections in production

## 📞 Support

For issues or questions:

1. Check the troubleshooting sections in documentation
2. Review application logs
3. Check database logs
4. Verify configuration matches documentation

## 📋 Checklist

Before running LibreDesk:

- [ ] PostgreSQL installed and running
- [ ] Redis installed and running (optional)
- [ ] Database `libredesk` created
- [ ] `config.toml` configured with correct credentials
- [ ] Encryption key generated and set
- [ ] Database schema installed (`--install`)
- [ ] Migrations run (`--upgrade`)
- [ ] System user password set (`--set-system-user-password`)
- [ ] Application builds successfully
- [ ] Application starts without errors
- [ ] Can access `http://localhost:9000`
- [ ] Can login with system user

## 🎯 Next Steps

After setup:

1. **Login** to the admin panel
2. **Create Organizations** (multi-tenancy)
3. **Create Users** and assign to organizations
4. **Create Inboxes** including widget inboxes
5. **Configure Widget Channel** with webhook secrets
6. **Test Widget Webhook** using test script
7. **Explore Features**: Automation, SLA, Macros, etc.

## 📖 Additional Resources

- Main README.md - Project overview and features
- CONTRIBUTING.md - Contribution guidelines
- ROADMAP.md - Planned features
- Schema.sql - Database schema reference

---

**Last Updated**: After multi-tenancy and widget channel implementation

