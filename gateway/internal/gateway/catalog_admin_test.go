package gateway_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"ai-foundation/gateway/internal/catalog"
	"ai-foundation/gateway/internal/config"
)

// catalogView is the part of GET /admin/v1/catalog the tests read.
type catalogView struct {
	Revision      int64
	Mode          string
	Writable      bool
	EncryptedKeys bool `json:"encrypted_keys"`
	Providers     []struct {
		Name, Type, BaseURL, Policy, Cooldown string
		Accounts                              []struct {
			Name    string
			KeyForm string `json:"key_form"`
			KeyRef  string `json:"key_ref"`
			KeyHint string `json:"key_hint"`
			APIKey  string `json:"api_key"`
		}
	}
	Models []struct {
		Name    string
		Formats []string
		Targets []struct{ Provider, Upstream string }
	}
}

// cat sends one catalog request with the master key; rev < 0 sends no If-Match.
func (e *env) cat(method, path string, rev int64, body string) (int, string) {
	e.t.Helper()
	var hdr []string
	if rev >= 0 {
		hdr = []string{"If-Match", `"` + strconv.FormatInt(rev, 10) + `"`}
	}
	return e.do(e.admin.URL, method, "/admin/v1"+path, masterKey, body, hdr...)
}

func (e *env) catalogView() catalogView {
	e.t.Helper()
	code, out := e.cat("GET", "/catalog", -1, "")
	if code != 200 {
		e.t.Fatalf("get catalog: %d %s", code, out)
	}
	var v catalogView
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		e.t.Fatal(err)
	}
	return v
}

func mustCode(t *testing.T, what string, want, code int, out string) {
	t.Helper()
	if code != want {
		t.Fatalf("%s: want %d, got %d %s", what, want, code, out)
	}
}

func withSecretKey(c *config.Config) {
	c.Catalog.SecretKeys = []string{base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))}
}

// The admin API adds, replaces and deletes providers, accounts and models; each write
// commits one revision and this node serves it at once (spec-0006 section 8).
func TestCatalogAdminWrites(t *testing.T) {
	t.Parallel()
	e := newEnv(t, withSecretKey)
	v := e.catalogView()
	if v.Revision != 1 || v.Mode != "database" || !v.Writable || !v.EncryptedKeys || len(v.Providers) != 1 {
		t.Fatalf("seeded view: %+v", v)
	}
	if a := v.Providers[0].Accounts[0]; a.KeyForm != catalog.KeyReference || a.KeyRef != "env:AIF_TEST_UPSTREAM_KEY" {
		t.Fatalf("seeded account: %+v", a)
	}

	// A provider with a typed key (stored encrypted) and a reference.
	code, out := e.cat("POST", "/providers", 1, `{"name":"second","base_url":"`+e.upURL+`/v1","cooldown":"1m",
		"accounts":[{"name":"a","api_key":"upstream-secret"},{"name":"b","key_ref":"env:AIF_TEST_UPSTREAM_KEY"}]}`)
	mustCode(t, "add provider", 201, code, out)
	if strings.Contains(out, "upstream-secret") || strings.Contains(out, "api_key") {
		t.Fatalf("the answer shows a key: %s", out)
	}
	v = e.catalogView()
	p := v.Providers[1]
	if v.Revision != 2 || p.Type != config.TypeOpenAI || p.Policy != config.PolicyPriority || p.Cooldown != "1m0s" {
		t.Fatalf("defaults not stored: %+v", p)
	}
	if a := p.Accounts[0]; a.KeyForm != catalog.KeyEncrypted || a.KeyHint != "cret" || a.KeyRef != "" {
		t.Fatalf("typed key: %+v", a)
	}

	// A model on it; formats and upstream get their defaults.
	code, out = e.cat("POST", "/models", 2, `{"name":"two","targets":[{"provider":"second"}]}`)
	mustCode(t, "add model", 201, code, out)
	v = e.catalogView()
	m := v.Models[len(v.Models)-1]
	if m.Name != "two" || m.Targets[0].Upstream != "two" || len(m.Formats) != 1 || m.Formats[0] != "openai" {
		t.Fatalf("model defaults: %+v", m)
	}
	if e.app.Catalog.Revision() != 3 {
		t.Fatalf("node serves revision %d, want 3", e.app.Catalog.Revision())
	}
	secret, _ := e.createKey(`{}`)
	if code, out := e.do(e.gw.URL, "POST", "/v1/chat/completions", secret, `{"model":"two","messages":[]}`); code != 200 {
		t.Fatalf("new model: %d %s", code, out)
	}
	// The fake upstream fails the test on any other key, so the decrypted key was sent.

	// Replace the provider: settings change, accounts keep their keys, order changes.
	code, out = e.cat("PUT", "/providers/second", 3, `{"base_url":"`+e.upURL+`/v1","policy":"round_robin","account_order":["b","a"]}`)
	mustCode(t, "replace provider", 200, code, out)
	v = e.catalogView()
	p = v.Providers[1]
	if p.Policy != "round_robin" || p.Cooldown != "30s" || p.Accounts[0].Name != "b" || p.Accounts[1].KeyForm != catalog.KeyEncrypted {
		t.Fatalf("replaced provider: %+v", p)
	}

	// Replace an account without a key: the key stays. Then set a reference.
	code, out = e.cat("PUT", "/providers/second/accounts/a", 4, `{"weight":3}`)
	mustCode(t, "replace account", 200, code, out)
	if a := e.catalogView().Providers[1].Accounts[1]; a.KeyForm != catalog.KeyEncrypted {
		t.Fatalf("key not kept: %+v", a)
	}
	code, out = e.cat("PUT", "/providers/second/accounts/a", 5, `{"key_ref":"env:AIF_TEST_UPSTREAM_KEY"}`)
	mustCode(t, "set reference", 200, code, out)
	if a := e.catalogView().Providers[1].Accounts[1]; a.KeyForm != catalog.KeyReference {
		t.Fatalf("reference not set: %+v", a)
	}

	// Add and delete an account.
	code, out = e.cat("POST", "/providers/second/accounts", 6, `{"name":"c","key_ref":"env:AIF_TEST_UPSTREAM_KEY"}`)
	mustCode(t, "add account", 201, code, out)
	code, out = e.cat("DELETE", "/providers/second/accounts/c", 7, "")
	mustCode(t, "delete account", 200, code, out)

	// A provider in use cannot go; the model first, then the provider.
	code, out = e.cat("DELETE", "/providers/second", 8, "")
	mustCode(t, "delete provider in use", 400, code, out)
	code, out = e.cat("PUT", "/models/two", 8, `{"targets":[{"provider":"fake","upstream":"vendor/two"}]}`)
	mustCode(t, "replace model", 200, code, out)
	code, out = e.cat("DELETE", "/providers/second", 9, "")
	mustCode(t, "delete provider", 200, code, out)
	code, out = e.cat("DELETE", "/models/two", 10, "")
	mustCode(t, "delete model", 200, code, out)

	// The history names who did what; never a key.
	code, out = e.cat("GET", "/catalog/changes?limit=20", -1, "")
	mustCode(t, "changes", 200, code, out)
	for _, want := range []string{"added provider second", "changed account second/a (key reference env:AIF_TEST_UPSTREAM_KEY)", "deleted model two", `"actor":"master_key"`} {
		if !strings.Contains(out, want) {
			t.Errorf("history has no %q: %s", want, out)
		}
	}
	if strings.Contains(out, "upstream-secret") {
		t.Fatalf("history shows a key: %s", out)
	}
	if e.app.Catalog.Revision() != 11 {
		t.Fatalf("node serves revision %d, want 11", e.app.Catalog.Revision())
	}
}

// Writes are refused before they commit when they are stale, unsafe or invalid.
func TestCatalogAdminRefusals(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	fake := `{"name":"x","base_url":"` + e.upURL + `/v1","accounts":[{"name":"a"}]}`
	cases := []struct {
		what         string
		method, path string
		rev          int64
		body         string
		code         int
		errCode      string
	}{
		{"no If-Match", "POST", "/providers", -1, fake, 428, "revision_required"},
		{"stale", "POST", "/providers", 0, fake, 412, "stale_revision"},
		{"exists", "POST", "/providers", 1, `{"name":"fake","base_url":"http://x","accounts":[{"name":"a"}]}`, 409, "already_exists"},
		{"no account", "POST", "/providers", 1, `{"name":"x","base_url":"http://x"}`, 400, "invalid_catalog"},
		{"key value as reference", "POST", "/providers", 1, `{"name":"x","base_url":"http://x","accounts":[{"name":"a","key_ref":"sk-123"}]}`, 400, "invalid_catalog"},
		{"typed key without secret_keys", "POST", "/providers", 1, `{"name":"x","base_url":"http://x","accounts":[{"name":"a","api_key":"sk-123456789"}]}`, 400, "no_secret_key"},
		{"key that does not resolve", "POST", "/providers", 1, `{"name":"x","base_url":"http://x","accounts":[{"name":"a","key_ref":"env:AIF_TEST_NOT_SET"}]}`, 400, "invalid_catalog"},
		{"both key forms", "PUT", "/providers/fake/accounts/default", 1, `{"key_ref":"","api_key":"sk"}`, 400, "invalid_catalog"},
		{"rename", "PUT", "/models/small", 1, `{"name":"big","targets":[{"provider":"fake"}]}`, 400, "invalid_catalog"},
		{"accounts in a replace", "PUT", "/providers/fake", 1, `{"base_url":"http://x","accounts":[{"name":"a"}]}`, 400, "invalid_catalog"},
		{"bad order", "PUT", "/providers/fake", 1, `{"base_url":"http://x","account_order":["default","default"]}`, 400, "invalid_catalog"},
		{"bad cooldown", "PUT", "/providers/fake", 1, `{"base_url":"http://x","cooldown":"soon"}`, 400, "invalid_catalog"},
		{"unknown field", "PUT", "/providers/fake", 1, `{"base_url":"http://x","colour":"red"}`, 400, "invalid_json"},
		{"last account", "DELETE", "/providers/fake/accounts/default", 1, "", 400, "invalid_catalog"},
		{"unknown provider", "DELETE", "/providers/nope", 1, "", 404, "not_found"},
		{"unknown model", "PUT", "/models/nope", 1, `{"targets":[{"provider":"fake"}]}`, 404, "not_found"},
		{"target on unknown provider", "POST", "/models", 1, `{"name":"m","targets":[{"provider":"nope"}]}`, 400, "invalid_catalog"},
	}
	for _, c := range cases {
		code, out := e.cat(c.method, c.path, c.rev, c.body)
		if code != c.code || !strings.Contains(out, `"code":"`+c.errCode+`"`) {
			t.Errorf("%s: want %d %s, got %d %s", c.what, c.code, c.errCode, code, out)
		}
		if strings.Contains(out, "sk-123") {
			t.Errorf("%s: the answer shows a key value: %s", c.what, out)
		}
	}
	if v := e.catalogView(); v.Revision != 1 {
		t.Fatalf("a refused write committed: revision %d", v.Revision)
	}
}

// File mode shows the catalog but refuses writes (spec-0006 section 3).
func TestCatalogAdminFileMode(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config) { c.Catalog.Mode = config.CatalogFile })
	v := e.catalogView()
	if v.Mode != "file" || v.Writable {
		t.Fatalf("file mode view: %+v", v)
	}
	code, out := e.cat("DELETE", "/models/small", v.Revision, "")
	mustCode(t, "write in file mode", http.StatusConflict, code, out)
	if !strings.Contains(out, "catalog_managed_by_file") {
		t.Fatalf("error: %s", out)
	}
}

// A write on one node reaches the others (catalog_changed).
func TestCatalogAdminWriteReachesPeer(t *testing.T) {
	t.Parallel()
	a := newEnv(t)
	b := a.peer()
	code, out := a.cat("POST", "/models", 1, `{"name":"from-api","targets":[{"provider":"fake","upstream":"vendor/x"}]}`)
	mustCode(t, "add model", 201, code, out)
	eventually(t, "the peer on revision 2", func() bool { return b.app.Catalog.Revision() == 2 })
}

// Validate checks a catalog file without saving it and without this node's environment.
func TestCatalogAdminValidate(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ok := "providers:\n  - { name: p, base_url: http://x/v1, api_key: ${SOME_KEY} }\nmodels:\n  - { name: m, provider: p }\n"
	code, out := e.cat("POST", "/catalog/validate", -1, ok)
	mustCode(t, "valid", 200, code, out)
	if !strings.Contains(out, `"summary":"1 providers, 1 models"`) {
		t.Fatalf("summary: %s", out)
	}
	bad := "providers:\n  - { name: \"${AIF_TEST_UPSTREAM_KEY}/x\", base_url: http://x }\n"
	code, out = e.cat("POST", "/catalog/validate", -1, bad)
	mustCode(t, "invalid", 400, code, out)
	if strings.Contains(out, "upstream-secret") {
		t.Fatalf("validate used this node's environment: %s", out)
	}
	code, out = e.cat("POST", "/catalog/validate", -1, `{"providers":[{"name":"p","base_url":"http://x","api_key":"sk-value"}]}`)
	mustCode(t, "key value", 400, code, out)
	if e.catalogView().Revision != 1 {
		t.Fatal("validate wrote the catalog")
	}
}
