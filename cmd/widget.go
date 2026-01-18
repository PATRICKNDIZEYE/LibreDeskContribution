package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/envelope"
	imodels "github.com/abhinavxd/libredesk/internal/inbox/models"
	umodels "github.com/abhinavxd/libredesk/internal/user/models"
	"github.com/valyala/fasthttp"
	"github.com/volatiletech/null/v9"
	"github.com/zerodha/fastglue"
)

// WidgetWebhookPayload represents the payload sent from widget
type WidgetWebhookPayload struct {
	Message  string                 `json:"message"`
	Customer WidgetCustomerInfo     `json:"customer"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// WidgetCustomerInfo represents customer information from widget
type WidgetCustomerInfo struct {
	Email            string                 `json:"email"`
	FirstName        string                 `json:"first_name"`
	LastName         string                 `json:"last_name,omitempty"`
	CustomAttributes map[string]interface{} `json:"custom_attributes,omitempty"`
}

// handleWidgetWebhook handles incoming webhook requests from widget
func handleWidgetWebhook(r *fastglue.Request) error {
	var (
		app = r.Context.(*App)
	)

	// Extract inbox_id from URL path
	inboxIDStr := r.RequestCtx.UserValue("id").(string)
	inboxID, err := strconv.Atoi(inboxIDStr)
	if err != nil || inboxID <= 0 {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.invalid", "name", "`inbox_id`"), nil, envelope.InputError)
	}

	// Get inbox from database
	inboxRecord, err := app.inbox.GetDBRecord(inboxID)
	if err != nil {
		return sendErrorEnvelope(r, err)
	}

	// Verify it's a widget channel
	if inboxRecord.Channel != "widget" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.invalid", "name", "`channel`"), nil, envelope.InputError)
	}

	// Parse widget config
	var widgetConfig imodels.WidgetConfig
	if err := json.Unmarshal(inboxRecord.Config, &widgetConfig); err != nil {
		app.lo.Error("error parsing widget config", "inbox_id", inboxID, "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, app.i18n.Ts("globals.messages.errorParsing", "name", "{globals.terms.config}"), nil, envelope.GeneralError)
	}

	// Handle GET (History retrieval)
	if r.RequestCtx.IsGet() {
		contactIDStr := string(r.RequestCtx.QueryArgs().Peek("contact_id"))
		if contactIDStr == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Missing contact_id query param", nil, envelope.InputError)
		}
		contactID, err := strconv.Atoi(contactIDStr)
		if err != nil {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, "Invalid contact_id", nil, envelope.InputError)
		}

		messages, err := app.conversation.GetMessagesByContactChannelID(contactID, inboxID)
		if err != nil {
			return sendErrorEnvelope(r, err)
		}

		return r.SendEnvelope(map[string]interface{}{
			"messages": messages,
		})
	}

	// Read request body
	body := r.RequestCtx.PostBody()
	if len(body) == 0 {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "{globals.terms.request}"), nil, envelope.InputError)
	}

	// Validate HMAC signature
	signatureHeader := string(r.RequestCtx.Request.Header.Peek("X-Widget-Signature"))
	if signatureHeader == "" {
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Missing X-Widget-Signature header", nil, envelope.PermissionError)
	}

	// Compute HMAC
	hmacHash := hmac.New(sha256.New, []byte(widgetConfig.WebhookSecret))
	hmacHash.Write(body)
	computedSignature := "sha256=" + hex.EncodeToString(hmacHash.Sum(nil))

	// Validate signature (use constant time comparison)
	if !hmac.Equal([]byte(signatureHeader), []byte(computedSignature)) {
		app.lo.Error("invalid widget webhook signature", "inbox_id", inboxID)
		return r.SendErrorEnvelope(fasthttp.StatusUnauthorized, "Invalid signature", nil, envelope.PermissionError)
	}

	// Parse payload
	var payload WidgetWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.errorParsing", "name", "{globals.terms.request}"), err.Error(), envelope.InputError)
	}

	// Validate required fields
	if payload.Message == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`message`"), nil, envelope.InputError)
	}
	if payload.Customer.Email == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`customer.email`"), nil, envelope.InputError)
	}
	if payload.Customer.FirstName == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`customer.first_name`"), nil, envelope.InputError)
	}

	// Convert custom attributes to JSON
	customAttributesJSON, err := json.Marshal(payload.Customer.CustomAttributes)
	if err != nil {
		customAttributesJSON = []byte("{}")
	}

	// Create contact user synchronously to return the identifier
	contact := umodels.User{
		Email:            null.StringFrom(payload.Customer.Email),
		FirstName:        payload.Customer.FirstName,
		LastName:         payload.Customer.LastName,
		Type:             "contact",
		CustomAttributes: customAttributesJSON,
		OrganizationID:   null.IntFrom(inboxRecord.OrganizationID),
		InboxID:          inboxID,
		SourceChannelID:  null.StringFrom("widget"),
	}

	if err := app.user.CreateContact(&contact); err != nil {
		app.lo.Error("error creating/matching contact", "error", err)
		return r.SendErrorEnvelope(fasthttp.StatusInternalServerError, "Error identifying contact", nil, envelope.GeneralError)
	}

	// Create message
	message := models.Message{
		Content:     payload.Message,
		TextContent: payload.Message,
		ContentType: models.ContentTypeText,
		Type:        models.MessageIncoming,
		Status:      models.MessageStatusReceived,
		SenderType:  models.SenderTypeContact,
		Meta:        []byte("{}"),
	}

	// Add metadata to message meta if provided
	if len(payload.Metadata) > 0 {
		metadataJSON, err := json.Marshal(payload.Metadata)
		if err == nil {
			message.Meta = metadataJSON
		}
	}

	// Create incoming message
	incomingMessage := models.IncomingMessage{
		Message: message,
		Contact: contact,
		InboxID: inboxID,
	}

	// Enqueue incoming message
	if err := app.conversation.EnqueueIncoming(incomingMessage); err != nil {
		app.lo.Error("error enqueuing widget message", "inbox_id", inboxID, "error", err)
	}

	return r.SendEnvelope(map[string]interface{}{
		"status":     "success",
		"message":    "Message received",
		"contact_id": contact.ContactChannelID,
	})
}
