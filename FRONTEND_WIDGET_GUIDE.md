# Frontend Widget Setup Guide

## Quick Start

### Step 1: Build the Frontend

Since we've added the widget channel support, rebuild the frontend:

```bash
cd frontend
pnpm build
# or
make frontend-build
```

### Step 2: Access the UI

1. Start LibreDesk: `go run ./cmd --config config.toml`
2. Open browser: `http://localhost:9000`
3. Login with your admin account

### Step 3: Create Widget Inbox

1. Navigate to **Admin → Inboxes** (or `/admin/inboxes`)
2. Click **Create New Inbox** (or **+ New**)
3. Select **Widget** channel
4. Fill in the form:
   - **Name**: e.g., "Support Widget"
   - **Webhook Secret**: Click "Generate" to create a secure secret, or enter your own (min 16 characters)
   - **Enabled**: Toggle on/off
   - **CSAT Surveys**: Enable if you want customer satisfaction surveys
5. Click **Save**

### Step 4: Get Your Webhook URL

After creating the inbox, you'll see:
- **Inbox ID** (e.g., `1`)
- **Webhook URL**: `http://localhost:9000/api/v1/widget/webhook/{inbox_id}`

Copy the webhook URL - you'll need it for integration!

### Step 5: Integrate into Your Website

See `WIDGET_SETUP.md` for detailed integration examples (JavaScript, React, etc.)

## UI Components Added

### WidgetInboxForm Component

Location: `frontend/src/features/admin/inbox/WidgetInboxForm.vue`

**Features:**
- Name input
- Webhook secret field with "Generate" button
- Webhook URL display with copy button
- Enabled/CSAT toggles
- Documentation link

### NewInbox.vue Updates

- Added "Widget" channel option
- Integrated WidgetInboxForm component
- Added widget form submission handler

## Translation Keys Needed

Add these to your `frontend/src/i18n/en.json` (or your language file):

```json
{
  "globals": {
    "terms": {
      "widget": "Widget",
      "generate": "Generate",
      "copy": "Copy",
      "viewDocumentation": "View Documentation"
    },
    "messages": {
      "copiedToClipboard": "Copied to clipboard"
    }
  },
  "admin": {
    "inbox": {
      "createWidgetInbox": "Create a widget inbox for website integration",
      "widget": {
        "webhookSecret": "Webhook Secret",
        "webhookSecretDescription": "Secret key for HMAC signature validation. Must be at least 16 characters.",
        "secretMinLength": "Secret must be at least 16 characters",
        "webhookUrlTitle": "Webhook URL",
        "webhookUrlDescription": "Use this URL in your website integration. The inbox ID will be provided after creation.",
        "documentationTitle": "Integration Documentation",
        "documentationDescription": "Learn how to integrate the widget into your website"
      }
    }
  }
}
```

## Testing the UI

1. **Create Widget Inbox:**
   - Go to Admin → Inboxes → Create New
   - Select Widget
   - Fill form and submit
   - Should redirect to inbox list

2. **Edit Widget Inbox:**
   - Click on widget inbox in the list
   - Should show edit form
   - Update settings and save

3. **Verify in Database:**
   ```sql
   SELECT id, name, channel, config FROM inboxes WHERE channel = 'widget';
   ```

## Troubleshooting

### Widget option not showing

- Make sure you rebuilt the frontend: `cd frontend && pnpm build`
- Clear browser cache
- Check browser console for errors

### Form validation errors

- Webhook secret must be at least 16 characters
- Name is required
- Check browser console for validation messages

### Translation keys showing as keys

- Add translation keys to your i18n files (see above)
- Rebuild frontend after adding translations

### Webhook URL incorrect

- The URL uses `window.location.origin` by default
- For production, update the base URL in config
- The inbox ID is shown after creation

## Next Steps

1. ✅ Create widget inbox via UI
2. ✅ Copy webhook URL
3. ✅ Integrate into website (see WIDGET_SETUP.md)
4. ✅ Test webhook endpoint
5. ✅ Send messages and verify in LibreDesk

## Development

To see changes in real-time during development:

```bash
# Terminal 1: Backend
go run ./cmd --config config.toml

# Terminal 2: Frontend Dev Server
cd frontend
pnpm dev
```

Then access frontend at `http://localhost:8000` (with hot reload)

