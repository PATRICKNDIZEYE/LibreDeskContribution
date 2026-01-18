package main

import (
	"strconv"
	"strings"

	amodels "github.com/abhinavxd/libredesk/internal/auth/models"
	"github.com/abhinavxd/libredesk/internal/envelope"
	"github.com/abhinavxd/libredesk/internal/stringutil"
	"github.com/valyala/fasthttp"
	"github.com/volatiletech/null/v9"
	"github.com/zerodha/fastglue"
)

type organizationReq struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	AdminFirstName string `json:"admin_first_name"`
	AdminLastName  string `json:"admin_last_name"`
	AdminEmail     string `json:"admin_email"`
	AdminPassword  string `json:"admin_password"`
}

func ensureOrgAdmin(r *fastglue.Request) (amodels.User, error) {
	app := r.Context.(*App)
	user := r.RequestCtx.UserValue("user").(amodels.User)
	if strings.EqualFold(user.Email, "System") {
		return user, nil
	}
	orgID := getOrganizationID(r)
	agent, err := app.user.GetAgent(user.ID, "", null.IntFrom(orgID))
	if err != nil {
		return user, sendErrorEnvelope(r, err)
	}
	ok, err := app.authz.Enforce(agent, "organizations", "manage")
	if err != nil {
		return user, r.SendErrorEnvelope(fasthttp.StatusInternalServerError, app.i18n.Ts("globals.messages.errorChecking", "name", "{globals.terms.permission}"), nil, envelope.GeneralError)
	}
	if !ok {
		return user, r.SendErrorEnvelope(fasthttp.StatusForbidden, app.i18n.Ts("globals.messages.denied", "name", "{globals.terms.permission}"), nil, envelope.PermissionError)
	}
	return user, nil
}

func handleGetOrganizations(r *fastglue.Request) error {
	app := r.Context.(*App)
	if _, err := ensureOrgAdmin(r); err != nil {
		return err
	}
	orgs, err := app.organization.GetAll()
	if err != nil {
		return sendErrorEnvelope(r, err)
	}
	return r.SendEnvelope(orgs)
}

func handleCreateOrganization(r *fastglue.Request) error {
	app := r.Context.(*App)
	if _, err := ensureOrgAdmin(r); err != nil {
		return err
	}

	var req organizationReq
	if err := r.Decode(&req, "json"); err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.errorParsing", "name", "{globals.terms.request}"), nil, envelope.InputError)
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(req.Slug)
	if req.Name == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`name`"), nil, envelope.InputError)
	}

	if req.Slug == "" {
		req.Slug = stringutil.SanitizeFilename(req.Name)
	} else {
		req.Slug = stringutil.SanitizeFilename(req.Slug)
	}
	if req.Slug == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`slug`"), nil, envelope.InputError)
	}

	org, err := app.organization.CreateWithDefaults(req.Name, req.Slug)
	if err != nil {
		return sendErrorEnvelope(r, err)
	}

	adminFieldsProvided := req.AdminEmail != "" || req.AdminPassword != "" || req.AdminFirstName != "" || req.AdminLastName != ""
	if adminFieldsProvided {
		if req.AdminEmail == "" || req.AdminPassword == "" || req.AdminFirstName == "" {
			return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.required", "name", "`admin_*`"), nil, envelope.InputError)
		}
		agent, err := app.user.CreateAgent(req.AdminFirstName, req.AdminLastName, req.AdminEmail, []string{"Admin"}, org.ID)
		if err != nil {
			return sendErrorEnvelope(r, err)
		}
		if err := app.user.UpdateAgent(agent.ID, agent.FirstName, agent.LastName, agent.Email.String, []string{"Admin"}, true, agent.AvailabilityStatus, req.AdminPassword, org.ID); err != nil {
			return sendErrorEnvelope(r, err)
		}
	}
	return r.SendEnvelope(org)
}

func handleUpdateOrganization(r *fastglue.Request) error {
	app := r.Context.(*App)
	if _, err := ensureOrgAdmin(r); err != nil {
		return err
	}

	id, err := parseID(r)
	if err != nil {
		return err
	}

	var req organizationReq
	if err := r.Decode(&req, "json"); err != nil {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.errorParsing", "name", "{globals.terms.request}"), nil, envelope.InputError)
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(req.Slug)
	if req.Name == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`name`"), nil, envelope.InputError)
	}
	if req.Slug == "" {
		req.Slug = stringutil.SanitizeFilename(req.Name)
	} else {
		req.Slug = stringutil.SanitizeFilename(req.Slug)
	}
	if req.Slug == "" {
		return r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.empty", "name", "`slug`"), nil, envelope.InputError)
	}

	org, err := app.organization.Update(id, req.Name, req.Slug)
	if err != nil {
		return sendErrorEnvelope(r, err)
	}
	return r.SendEnvelope(org)
}

func parseID(r *fastglue.Request) (int, error) {
	app := r.Context.(*App)
	id, err := strconv.Atoi(r.RequestCtx.UserValue("id").(string))
	if err != nil || id <= 0 {
		return 0, r.SendErrorEnvelope(fasthttp.StatusBadRequest, app.i18n.Ts("globals.messages.invalid", "name", "`id`"), nil, envelope.InputError)
	}
	return id, nil
}
