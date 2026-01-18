# Widget Channel Setup Guide

## Overview

The widget channel allows customers to send messages directly from your website via webhooks. This guide will walk you through setting up a widget inbox in LibreDesk.

## Prerequisites

- ✅ LibreDesk application running
- ✅ Admin access to LibreDesk
- ✅ Access to your website where you want to embed the widget

## Step 1: Create Widget Inbox via API (Current Method)

Since the frontend UI for widgets is not yet implemented, you'll need to create it via API or database directly.

### Option A: Using API (Recommended)

1. **Login to LibreDesk** and get your session cookie or API key

2. **Create the widget inbox** using curl:

```bash
# First, login and get session (or use API key)
curl -X POST http://localhost:9000/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "your-admin@example.com",
    "password": "your-password"
  }' \
  -c cookies.txt

# Then create widget inbox
curl -X POST http://localhost:9000/api/v1/inboxes \
  -H "Content-Type: application/json" \
  -b cookies.txt \
  -d '{
    "name": "Support Widget",
    "channel": "widget",
    "enabled": true,
    "config": {
      "webhook_secret": "your-secret-key-here"
    }
  }'
```

### Option B: Using Database Directly

```sql
-- Generate a secure webhook secret first (use: openssl rand -hex 16)
-- Then insert the inbox
INSERT INTO inboxes (organization_id, name, channel, enabled, config)
SELECT 
  id,
  'Support Widget',
  'widget',
  true,
  '{"webhook_secret": "your-generated-secret-here"}'::jsonb
FROM organizations 
WHERE slug = 'default'
RETURNING id;
```

**Save the inbox ID** - you'll need it for the webhook URL!

## Step 2: Get Your Webhook URL

Once you have the inbox ID (let's say it's `1`), your webhook URL will be:

```
http://localhost:9000/api/v1/widget/webhook/1
```

For production, replace `localhost:9000` with your actual domain.

## Step 3: Generate Webhook Secret

Generate a secure secret key:

```bash
openssl rand -hex 16
```

Save this secret - you'll need it both in the inbox config AND in your website code.

## Step 4: Test the Webhook

Use the provided test script:

```bash
# Edit test_widget.sh with your inbox ID and secret
INBOX_ID=1  # Your inbox ID from step 1
WEBHOOK_SECRET="your-secret-from-step-3"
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

## Step 5: Integrate into Your Website

### JavaScript Example

```html
<!DOCTYPE html>
<html>
<head>
  <title>Widget Integration Example</title>
</head>
<body>
  <button onclick="sendWidgetMessage()">Send Message</button>

  <script>
    const WIDGET_CONFIG = {
      inboxId: 1,  // Your inbox ID
      webhookUrl: 'http://localhost:9000/api/v1/widget/webhook/1',
      webhookSecret: 'your-secret-key-here'
    };

    async function sendWidgetMessage() {
      const payload = {
        message: 'Hello from my website!',
        customer: {
          email: 'customer@example.com',
          first_name: 'John',
          last_name: 'Doe'
        }
      };

      // Generate HMAC signature
      const signature = await generateHMAC(JSON.stringify(payload), WIDGET_CONFIG.webhookSecret);

      // Send to webhook
      try {
        const response = await fetch(WIDGET_CONFIG.webhookUrl, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'X-Widget-Signature': `sha256=${signature}`
          },
          body: JSON.stringify(payload)
        });

        const result = await response.json();
        console.log('Message sent:', result);
        alert('Message sent successfully!');
      } catch (error) {
        console.error('Error sending message:', error);
        alert('Error sending message');
      }
    }

    // Generate HMAC-SHA256 signature
    async function generateHMAC(message, secret) {
      const encoder = new TextEncoder();
      const keyData = encoder.encode(secret);
      const messageData = encoder.encode(message);

      const cryptoKey = await crypto.subtle.importKey(
        'raw',
        keyData,
        { name: 'HMAC', hash: 'SHA-256' },
        false,
        ['sign']
      );

      const signature = await crypto.subtle.sign('HMAC', cryptoKey, messageData);
      return Array.from(new Uint8Array(signature))
        .map(b => b.toString(16).padStart(2, '0'))
        .join('');
    }
  </script>
</body>
</html>
```

### React Example

```jsx
import React, { useState } from 'react';
import crypto from 'crypto';

const WidgetForm = () => {
  const [message, setMessage] = useState('');
  const [email, setEmail] = useState('');
  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');

  const WIDGET_CONFIG = {
    inboxId: 1,
    webhookUrl: 'http://localhost:9000/api/v1/widget/webhook/1',
    webhookSecret: 'your-secret-key-here'
  };

  const generateHMAC = (message, secret) => {
    return crypto
      .createHmac('sha256', secret)
      .update(message)
      .digest('hex');
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    const payload = {
      message,
      customer: {
        email,
        first_name: firstName,
        last_name: lastName
      }
    };

    const signature = generateHMAC(JSON.stringify(payload), WIDGET_CONFIG.webhookSecret);

    try {
      const response = await fetch(WIDGET_CONFIG.webhookUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Widget-Signature': `sha256=${signature}`
        },
        body: JSON.stringify(payload)
      });

      const result = await response.json();
      console.log('Message sent:', result);
      alert('Message sent successfully!');
    } catch (error) {
      console.error('Error:', error);
      alert('Error sending message');
    }
  };

  return (
    <form onSubmit={handleSubmit}>
      <input
        type="email"
        placeholder="Email"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        required
      />
      <input
        type="text"
        placeholder="First Name"
        value={firstName}
        onChange={(e) => setFirstName(e.target.value)}
        required
      />
      <input
        type="text"
        placeholder="Last Name"
        value={lastName}
        onChange={(e) => setLastName(e.target.value)}
        required
      />
      <textarea
        placeholder="Message"
        value={message}
        onChange={(e) => setMessage(e.target.value)}
        required
      />
      <button type="submit">Send Message</button>
    </form>
  );
};

export default WidgetForm;
```

## Step 6: Webhook Payload Format

The webhook expects this JSON structure:

```json
{
  "message": "Customer message text here",
  "customer": {
    "email": "customer@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }
}
```

**Required fields:**
- `message` (string): The customer's message
- `customer.email` (string): Customer email address
- `customer.first_name` (string): Customer first name
- `customer.last_name` (string): Customer last name

## Step 7: Security - HMAC Signature

All webhook requests MUST include an `X-Widget-Signature` header with format:

```
X-Widget-Signature: sha256=<hex-encoded-hmac-sha256-signature>
```

**How to generate:**
1. Create the JSON payload string (exactly as you'll send it)
2. Compute HMAC-SHA256 using the webhook secret
3. Hex-encode the result
4. Add prefix `sha256=`

**Example (bash):**
```bash
PAYLOAD='{"message":"test","customer":{"email":"test@example.com","first_name":"John","last_name":"Doe"}}'
SECRET="your-secret-key"
SIGNATURE=$(echo -n "$PAYLOAD" | openssl dgst -sha256 -hmac "$SECRET" | sed 's/^.* //')
HEADER="X-Widget-Signature: sha256=$SIGNATURE"
```

## Step 8: View Messages in LibreDesk

Once messages are sent via webhook:

1. Login to LibreDesk at `http://localhost:9000`
2. Go to **Inboxes** → Find your widget inbox
3. Messages will appear as conversations
4. Assign agents and respond as normal

## Troubleshooting

### 401 Unauthorized
- Check that `X-Widget-Signature` header is present
- Verify the signature is correctly computed
- Ensure webhook secret matches the inbox config

### 400 Bad Request
- Verify JSON payload format is correct
- Ensure all required fields are present
- Check that inbox ID in URL is correct

### 404 Not Found
- Verify inbox ID in webhook URL
- Ensure inbox exists and is enabled
- Check that channel is set to 'widget'

### Messages not appearing
- Check inbox is enabled
- Verify webhook URL is correct
- Check LibreDesk logs for errors
- Ensure signature validation passed

## Next Steps

1. ✅ Create widget inbox
2. ✅ Test webhook endpoint
3. ✅ Integrate into your website
4. ✅ Monitor conversations in LibreDesk
5. ⏳ Frontend UI for widget setup (coming soon)

## Future: Frontend UI

The frontend UI for creating widget inboxes is currently being implemented. Once ready, you'll be able to:

1. Go to **Admin → Inboxes → Create New**
2. Select **Widget** channel
3. Configure webhook secret
4. Copy webhook URL
5. All in the UI!

For now, use the API method described above.

