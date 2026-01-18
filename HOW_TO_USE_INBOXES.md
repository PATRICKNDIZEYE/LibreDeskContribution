# How to View and Use Inboxes - User Guide

## Viewing Your Inboxes

### Step 1: Access the Inbox List

1. **Login** to LibreDesk at `http://localhost:9000`
2. Navigate to **Admin → Inboxes** (or go directly to `/admin/inboxes`)
3. You'll see a list of all your inboxes in a table

### Step 2: View Inbox Details

The inbox list table shows:
- **Name**: The name of the inbox
- **Channel**: Type of inbox (email, widget)
- **Enabled**: Whether the inbox is active (Yes/No)
- **Created At**: When the inbox was created
- **Updated At**: Last update time
- **Actions**: Dropdown menu (⋮) with options

### Step 3: Actions Available

Click the **three dots (⋮)** menu on any inbox row to see:

1. **Edit**: Edit inbox configuration
2. **Toggle**: Enable/disable the inbox
3. **Delete**: Delete the inbox

## Viewing Widget Inbox Details

### For Widget Inboxes:

Currently, widget inboxes use the **Edit** page, but it only shows the email form. To view widget inbox details:

### Option 1: View via API (Current Method)

You can view widget inbox details using the API:

```bash
# Get your session cookie first (login via browser)
# Then use curl:

curl -X GET http://localhost:9000/api/v1/inboxes/{inbox_id} \
  -H "Cookie: your-session-cookie" \
  | jq '.data'
```

### Option 2: Check Database Directly

```sql
-- Connect to database
psql -U postgres -d libredesk

-- View inbox details
SELECT 
  id,
  name,
  channel,
  enabled,
  config->>'webhook_secret' as webhook_secret,
  created_at,
  updated_at
FROM inboxes 
WHERE channel = 'widget'
ORDER BY id DESC;
```

### Option 3: Browser Developer Tools

1. Open browser DevTools (F12)
2. Go to **Network** tab
3. Click the **Edit** button on a widget inbox
4. Look for the API call to `/api/v1/inboxes/{id}`
5. Click on it and view the **Response** tab

## Getting Widget Webhook URL

For widget inboxes, you need the **webhook URL** to integrate it into your website.

The webhook URL format is:
```
http://localhost:9000/api/v1/widget/webhook/{inbox_id}
```

### To Find Your Inbox ID:

1. **Method 1**: Look at the URL when editing:
   - Edit an inbox → URL will be `/admin/inboxes/{id}/edit`
   - The `{id}` number is your inbox ID

2. **Method 2**: Check the API response:
   ```bash
   curl http://localhost:9000/api/v1/inboxes \
     -H "Cookie: your-session-cookie" \
     | jq '.data[] | {id, name, channel}'
   ```

3. **Method 3**: Database query:
   ```sql
   SELECT id, name, channel FROM inboxes WHERE channel = 'widget';
   ```

## Using Widget Inboxes

### 1. Get Webhook Details

Once you have your inbox ID (e.g., `1`), your webhook URL is:
```
http://localhost:9000/api/v1/widget/webhook/1
```

### 2. Get Webhook Secret

The webhook secret is stored in the inbox config. You can get it:

**Via Database:**
```sql
SELECT 
  id,
  name,
  config->>'webhook_secret' as webhook_secret
FROM inboxes 
WHERE id = 1;  -- Replace with your inbox ID
```

**Via API (requires auth):**
```bash
curl http://localhost:9000/api/v1/inboxes/1 \
  -H "Cookie: your-session-cookie" \
  | jq '.data.config.webhook_secret'
```

### 3. Integrate into Your Website

Use the webhook URL and secret to send messages from your website. See `WIDGET_SETUP.md` for detailed integration examples.

## Managing Inboxes

### Enable/Disable an Inbox

1. Go to **Admin → Inboxes**
2. Click the **⋮** menu on the inbox
3. Click **Toggle**
4. The inbox status will switch between enabled/disabled

### Edit Inbox Configuration

1. Go to **Admin → Inboxes**
2. Click the **⋮** menu on the inbox
3. Click **Edit**
4. Update the configuration
5. Click **Save**

**Note**: Currently, the edit form only supports email inboxes. Widget inbox editing via UI is coming soon.

### Delete an Inbox

1. Go to **Admin → Inboxes**
2. Click the **⋮** menu on the inbox
3. Click **Delete**
4. Confirm deletion

⚠️ **Warning**: Deleting an inbox will also delete all associated conversations and messages!

## Viewing Conversations from Widget Inbox

Once messages are sent via widget webhook:

1. Go to **Inboxes** in the sidebar (not Admin → Inboxes)
2. You'll see conversations from all inboxes
3. Filter by inbox if needed
4. Click on a conversation to view details
5. Reply to the customer

## Quick Reference

### Widget Inbox Webhook URL
```
http://localhost:9000/api/v1/widget/webhook/{inbox_id}
```

### Widget Inbox Info Endpoint
```
GET /api/v1/inboxes/{id}
```

### List All Inboxes
```
GET /api/v1/inboxes
```

### Test Widget Webhook
```bash
# Use the test script
./test_widget.sh {inbox_id} {webhook_secret}
```

## Troubleshooting

### Can't see inbox in the list
- Make sure you're logged in as an admin user
- Check that the inbox belongs to your organization
- Verify inbox is not deleted (`deleted_at IS NULL`)

### Edit button doesn't work for widget
- Widget inbox editing UI is not yet implemented
- Use API or database to view/edit widget inboxes for now
- See `WIDGET_SETUP.md` for API examples

### Can't find inbox ID
- Check the browser URL when on the edit page
- Use browser DevTools Network tab
- Query the database directly
- Check API response when listing inboxes

### Webhook not working
- Verify inbox is **enabled**
- Check webhook secret matches exactly
- Verify HMAC signature is correct
- Check server logs for errors
- See `WIDGET_SETUP.md` troubleshooting section

## Next Steps

1. ✅ View inbox list at `/admin/inboxes`
2. ✅ Get inbox ID from URL or API
3. ✅ Get webhook secret from config
4. ✅ Use webhook URL for integration
5. ✅ Test webhook with `test_widget.sh`
6. ✅ View conversations in main Inboxes view
7. ✅ Reply to customers from conversations

For detailed widget integration examples, see `WIDGET_SETUP.md`

