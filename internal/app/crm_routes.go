package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/fastygo/server/pkg/domain"

	"github.com/fastygo/core/panel"
)

// CRM workflow routes. The actions come from the fastygo/crm module and run through
// CoreService.ExecuteAction; core stays domain-neutral.

// CRMActions are the CRM module actions exposed over REST, keyed by URL name.
var CRMActions = map[string]string{
	"stage-transition": "crm.stage.transition",
	"stale-scan":       "crm.stale.scan",
	"timeline":         "crm.timeline.list",
	"intake-promote":   "crm.intake.promote",
}

func registerCRMRoutes(rt *Runtime) {
	for name, action := range CRMActions {
		action := action
		rt.Panel.HandleAPI("crm", "POST /api/modules/crm/{dataset}/"+name, func(w http.ResponseWriter, r *http.Request, s panel.Session) {
			rt.handleCRMAction(w, r, s, action)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (rt *Runtime) handleCRMAction(w http.ResponseWriter, r *http.Request, s panel.Session, action string) {
	ctx := r.Context()
	ds := r.PathValue("dataset")
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "bad_request", "message": "Could not read the request."}})
		return
	}
	if len(body) == 0 {
		body = []byte("{}")
	}
	if !json.Valid(body) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "bad_request", "message": "Body must be JSON."}})
		return
	}
	out, err := rt.Svc.ExecuteAction(ctx, rt.Panel.Principal(ctx, s), ds, action, body)
	if err != nil {
		status, code := http.StatusInternalServerError, "internal"
		switch {
		case errors.Is(err, domain.ErrForbidden):
			status, code = http.StatusForbidden, "forbidden"
		case errors.Is(err, domain.ErrNotFound):
			status, code = http.StatusNotFound, "not_found"
		case errors.Is(err, domain.ErrValidation):
			status, code = http.StatusUnprocessableEntity, "validation"
		}
		writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": err.Error()}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"action": action, "result": out})
}
