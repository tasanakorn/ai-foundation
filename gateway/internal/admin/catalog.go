package admin

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"ai-foundation/gateway/internal/catalog"
	"ai-foundation/gateway/internal/httpx"
	"ai-foundation/gateway/internal/store"
)

// Catalog management (spec-0006 section 8). The reads show the stored catalog; GET
// /models and /providers show what this node serves.

func (h *Handler) catalogRoutes(api, self func(string, http.HandlerFunc)) {
	if h.catalogs == nil {
		return
	}
	api("GET /admin/v1/catalog", h.getCatalog)
	api("GET /admin/v1/catalog/changes", h.listCatalogChanges)
	self("POST /admin/v1/catalog/validate", h.validateCatalog) // changes nothing: any role

	api("POST /admin/v1/providers", h.write(http.StatusCreated, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		var in catalog.ProviderInput
		if !decode(w, r, &in) {
			return nil, false
		}
		return &writeOp{"added provider " + in.Name, catalog.AddProvider(in, h.catalogs.Keyring())}, true
	}))
	api("PUT /admin/v1/providers/{name}", h.write(http.StatusOK, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		var in catalog.ProviderInput
		if !decode(w, r, &in) {
			return nil, false
		}
		name := r.PathValue("name")
		return &writeOp{"changed provider " + name, catalog.ReplaceProvider(name, in)}, true
	}))
	api("DELETE /admin/v1/providers/{name}", h.write(http.StatusOK, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		name := r.PathValue("name")
		return &writeOp{"deleted provider " + name, catalog.DeleteProvider(name)}, true
	}))

	api("POST /admin/v1/providers/{name}/accounts", h.write(http.StatusCreated, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		var in catalog.AccountInput
		if !decode(w, r, &in) {
			return nil, false
		}
		name := r.PathValue("name")
		return &writeOp{"added account " + name + "/" + in.Name + keyNote(in), catalog.AddAccount(name, in, h.catalogs.Keyring())}, true
	}))
	api("PUT /admin/v1/providers/{name}/accounts/{account}", h.write(http.StatusOK, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		var in catalog.AccountInput
		if !decode(w, r, &in) {
			return nil, false
		}
		name, account := r.PathValue("name"), r.PathValue("account")
		return &writeOp{"changed account " + name + "/" + account + keyNote(in), catalog.ReplaceAccount(name, account, in, h.catalogs.Keyring())}, true
	}))
	api("DELETE /admin/v1/providers/{name}/accounts/{account}", h.write(http.StatusOK, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		name, account := r.PathValue("name"), r.PathValue("account")
		return &writeOp{"deleted account " + name + "/" + account, catalog.DeleteAccount(name, account)}, true
	}))

	api("POST /admin/v1/models", h.write(http.StatusCreated, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		var in store.CatalogModel
		if !decode(w, r, &in) {
			return nil, false
		}
		return &writeOp{"added model " + in.Name, catalog.AddModel(in)}, true
	}))
	api("PUT /admin/v1/models/{name}", h.write(http.StatusOK, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		var in store.CatalogModel
		if !decode(w, r, &in) {
			return nil, false
		}
		name := r.PathValue("name")
		return &writeOp{"changed model " + name, catalog.ReplaceModel(name, in)}, true
	}))
	api("DELETE /admin/v1/models/{name}", h.write(http.StatusOK, func(w http.ResponseWriter, r *http.Request) (*writeOp, bool) {
		name := r.PathValue("name")
		return &writeOp{"deleted model " + name, catalog.DeleteModel(name)}, true
	}))
}

// keyNote says in the change history that a key was set, never the key itself.
func keyNote(in catalog.AccountInput) string {
	switch {
	case in.APIKey != nil:
		return " (new encrypted key)"
	case in.KeyRef != nil:
		return " (key reference " + *in.KeyRef + ")"
	}
	return ""
}

// writeOp is one catalog write: a summary for the change history, and the change.
type writeOp struct {
	summary string
	change  func(*store.Catalog) error
}

// write runs one catalog write: If-Match first (spec-0006 section 8.3), then the body
// (parse writes its own 400), then Manager.Write. The answer is the whole catalog.
func (h *Handler) write(status int, parse func(http.ResponseWriter, *http.Request) (*writeOp, bool)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rev, ok := ifMatch(w, r)
		if !ok {
			return
		}
		op, ok := parse(w, r)
		if !ok {
			return
		}
		c, err := h.catalogs.Write(r.Context(), rev, actor(r), op.summary, op.change)
		if err != nil {
			h.catalogFail(w, err)
			return
		}
		h.writeView(w, status, c)
	}
}

// ifMatch reads the revision a write is based on. Quotes and a weak prefix are allowed.
func ifMatch(w http.ResponseWriter, r *http.Request) (int64, bool) {
	v := strings.TrimSpace(r.Header.Get("If-Match"))
	if v == "" {
		httpx.WriteError(w, http.StatusPreconditionRequired, "invalid_request_error", "revision_required",
			"send If-Match with the catalog revision the change is based on (GET /admin/v1/catalog)")
		return 0, false
	}
	v = strings.Trim(strings.TrimPrefix(v, "W/"), `"`)
	rev, err := strconv.ParseInt(v, 10, 64)
	if err != nil || rev < 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request_error", "invalid_revision", "If-Match must be a catalog revision number")
		return 0, false
	}
	return rev, true
}

func (h *Handler) catalogFail(w http.ResponseWriter, err error) {
	var ie *catalog.InvalidError
	switch {
	case errors.Is(err, catalog.ErrFileMode):
		httpx.WriteError(w, http.StatusConflict, "invalid_request_error", "catalog_managed_by_file", err.Error())
	case errors.Is(err, store.ErrStale):
		httpx.WriteError(w, http.StatusPreconditionFailed, "invalid_request_error", "stale_revision",
			"the catalog changed since you read it ("+err.Error()+"); read it again and retry")
	case errors.Is(err, store.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "invalid_request_error", "not_found", err.Error())
	case errors.Is(err, catalog.ErrExists):
		httpx.WriteError(w, http.StatusConflict, "invalid_request_error", "already_exists", err.Error())
	case errors.Is(err, catalog.ErrNoSecretKey):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request_error", "no_secret_key",
			"typed keys are stored encrypted and need catalog.secret_keys (AIF_CATALOG_SECRET_KEY); send a key reference instead")
	case errors.As(err, &ie):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request_error", "invalid_catalog", err.Error())
	default:
		h.fail(w, err)
	}
}

func (h *Handler) writeView(w http.ResponseWriter, status int, c *store.Catalog) {
	w.Header().Set("ETag", `"`+strconv.FormatInt(c.Revision, 10)+`"`)
	httpx.WriteJSON(w, status, catalog.NewView(c, h.catalogs.Mode(), h.catalogs.Keyring().Enabled()))
}

func (h *Handler) getCatalog(w http.ResponseWriter, r *http.Request) {
	c, err := h.st.GetCatalog(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	h.writeView(w, http.StatusOK, c)
}

func (h *Handler) listCatalogChanges(w http.ResponseWriter, r *http.Request) {
	out, err := h.st.ListCatalogChanges(r.Context(), atoi(r.URL.Query().Get("limit")))
	if err != nil {
		h.fail(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": out})
}

// validateCatalog checks a whole catalog in the config file format without saving it
// (spec-0006 section 8.5). This node's environment is not used, so no variable value
// can show up in the answer.
func (h *Handler) validateCatalog(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request_error", "invalid_body", err.Error())
		return
	}
	c, err := catalog.ParseCheck(raw)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request_error", "invalid_catalog", err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"valid": true, "summary": catalog.Describe(c),
		"providers": len(c.Providers), "models": len(c.Models)})
}
