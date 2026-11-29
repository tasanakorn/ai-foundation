package catalog

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"ai-foundation/gateway/internal/config"
	"ai-foundation/gateway/internal/store"
)

// Edits of one catalog object for the admin API (spec-0006 section 8.2). Each returns
// a change for Manager.Write; the whole catalog is normalized, validated and built
// after it.

// ErrExists means an object with that name is already in the catalog.
var ErrExists = errors.New("already exists")

// Key forms shown for an account (the key itself is never shown).
const (
	KeyNone      = "none"
	KeyReference = "reference"
	KeyEncrypted = "encrypted"
)

// View is the stored catalog as the admin API shows it: no key values, durations as text.
type View struct {
	Revision      int64                `json:"revision"`
	Mode          string               `json:"mode"`
	Writable      bool                 `json:"writable"`       // database mode: the admin API may change it
	EncryptedKeys bool                 `json:"encrypted_keys"` // catalog.secret_keys is set: typed keys can be stored
	Passthrough   bool                 `json:"passthrough"`
	UpdatedAt     time.Time            `json:"updated_at"`
	UpdatedBy     string               `json:"updated_by"`
	Providers     []ProviderView       `json:"providers"`
	Models        []store.CatalogModel `json:"models"`
}

type ProviderView struct {
	Name         string            `json:"name"`
	Type         string            `json:"type"`
	BaseURL      string            `json:"base_url"`
	Headers      map[string]string `json:"headers"`
	WorkspaceID  string            `json:"workspace_id"`
	OpenAIFormat string            `json:"openai_format"`
	PromptCache  string            `json:"prompt_cache"`
	Policy       string            `json:"policy"`
	Sticky       string            `json:"sticky"`
	MaxAttempts  int               `json:"max_attempts"`
	Cooldown     string            `json:"cooldown"`
	Accounts     []AccountView     `json:"accounts"`
}

type AccountView struct {
	Name        string            `json:"name"`
	KeyForm     string            `json:"key_form"`           // none, reference or encrypted
	KeyRef      string            `json:"key_ref"`            // env:NAME or file:/path; "" otherwise
	KeyHint     string            `json:"key_hint,omitempty"` // encrypted: last 4 characters, when the key is long enough
	Weight      *int              `json:"weight,omitempty"`
	BaseURL     string            `json:"base_url"`
	Headers     map[string]string `json:"headers"`
	WorkspaceID string            `json:"workspace_id"`
	Credit      *store.Credit     `json:"credit,omitempty"`
}

// NewView turns a stored catalog into its API form.
func NewView(c *store.Catalog, mode string, encryptedKeys bool) View {
	v := View{Revision: c.Revision, Mode: mode, Writable: mode != config.CatalogFile, EncryptedKeys: encryptedKeys,
		Passthrough: c.Passthrough, UpdatedAt: c.UpdatedAt, UpdatedBy: c.UpdatedBy,
		Providers: []ProviderView{}, Models: c.Models}
	if v.Models == nil {
		v.Models = []store.CatalogModel{}
	}
	for _, p := range c.Providers {
		pv := ProviderView{Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, Headers: orEmpty(p.Headers), WorkspaceID: p.WorkspaceID,
			OpenAIFormat: p.OpenAIFormat, PromptCache: p.PromptCache, Policy: p.Policy, Sticky: p.Sticky,
			MaxAttempts: p.MaxAttempts, Cooldown: p.Cooldown.String(), Accounts: []AccountView{}}
		for _, a := range p.Accounts {
			av := AccountView{Name: a.Name, KeyForm: KeyNone, KeyRef: a.KeyRef, Weight: a.Weight, BaseURL: a.BaseURL,
				Headers: orEmpty(a.Headers), WorkspaceID: a.WorkspaceID, Credit: a.Credit}
			switch {
			case a.KeyCipher != nil:
				av.KeyForm, av.KeyHint = KeyEncrypted, a.KeyHint
			case a.KeyRef != "":
				av.KeyForm = KeyReference
			}
			pv.Accounts = append(pv.Accounts, av)
		}
		v.Providers = append(v.Providers, pv)
	}
	return v
}

// ProviderInput is a provider in an admin API write. Accounts are given only when the
// provider is created; AccountOrder only when it is replaced.
type ProviderInput struct {
	Name         string            `json:"name"`
	Type         string            `json:"type"`
	BaseURL      string            `json:"base_url"`
	Headers      map[string]string `json:"headers"`
	WorkspaceID  string            `json:"workspace_id"`
	OpenAIFormat string            `json:"openai_format"`
	PromptCache  string            `json:"prompt_cache"`
	Policy       string            `json:"policy"`
	Sticky       string            `json:"sticky"`
	MaxAttempts  int               `json:"max_attempts"`
	Cooldown     string            `json:"cooldown"` // Go duration; "" = default
	Accounts     []AccountInput    `json:"accounts,omitempty"`
	AccountOrder []string          `json:"account_order,omitempty"`
}

// AccountInput is an account in an admin API write. The key is KeyRef (a reference,
// "" for no key) or APIKey (a value, stored encrypted). On a replace, neither keeps
// the current key.
type AccountInput struct {
	Name        string            `json:"name"`
	KeyRef      *string           `json:"key_ref,omitempty"`
	APIKey      *string           `json:"api_key,omitempty"`
	Weight      *int              `json:"weight,omitempty"`
	BaseURL     string            `json:"base_url"`
	Headers     map[string]string `json:"headers"`
	WorkspaceID string            `json:"workspace_id"`
	Credit      *store.Credit     `json:"credit,omitempty"`
}

func invalidf(format string, a ...any) error { return &InvalidError{fmt.Errorf(format, a...)} }

func (in ProviderInput) provider() (store.CatalogProvider, error) {
	var cooldown time.Duration
	if in.Cooldown != "" {
		d, err := time.ParseDuration(in.Cooldown)
		if err != nil || d < 0 {
			return store.CatalogProvider{}, invalidf("provider %q: cooldown %q is not a duration such as 30s", in.Name, in.Cooldown)
		}
		cooldown = d
	}
	return store.CatalogProvider{Name: in.Name, Type: in.Type, BaseURL: in.BaseURL, Headers: copyMap(in.Headers),
		WorkspaceID: in.WorkspaceID, OpenAIFormat: in.OpenAIFormat, PromptCache: in.PromptCache,
		Policy: in.Policy, Sticky: in.Sticky, MaxAttempts: in.MaxAttempts, Cooldown: cooldown}, nil
}

// account makes the stored account from in. cur is the account it replaces (nil when new).
func (in AccountInput) account(provider string, cur *store.CatalogAccount, kr *Keyring) (store.CatalogAccount, error) {
	a := store.CatalogAccount{Name: in.Name, Weight: in.Weight, BaseURL: in.BaseURL, Headers: copyMap(in.Headers),
		WorkspaceID: in.WorkspaceID, Credit: in.Credit}
	if len(a.Headers) == 0 {
		a.Headers = nil
	}
	switch {
	case in.KeyRef != nil && in.APIKey != nil:
		return a, invalidf("provider %q account %q: send key_ref or api_key, not both", provider, in.Name)
	case in.APIKey != nil:
		if !kr.Enabled() {
			return a, ErrNoSecretKey
		}
		if err := kr.SetKey(&a, *in.APIKey); err != nil {
			return a, invalidf("provider %q account %q: %v", provider, in.Name, err)
		}
	case in.KeyRef != nil:
		a.KeyRef = *in.KeyRef
	case cur != nil: // keep the current key
		a.KeyRef, a.KeyCipher, a.KeyID, a.KeyHint = cur.KeyRef, cur.KeyCipher, cur.KeyID, cur.KeyHint
	}
	return a, nil
}

func findProvider(c *store.Catalog, name string) (int, error) {
	for i := range c.Providers {
		if c.Providers[i].Name == name {
			return i, nil
		}
	}
	return -1, fmt.Errorf("provider %q: %w", name, store.ErrNotFound)
}

func accountIndex(p *store.CatalogProvider, name string) (int, error) {
	for i := range p.Accounts {
		if p.Accounts[i].Name == name {
			return i, nil
		}
	}
	return -1, fmt.Errorf("provider %q account %q: %w", p.Name, name, store.ErrNotFound)
}

func findModel(c *store.Catalog, name string) (int, error) {
	for i := range c.Models {
		if c.Models[i].Name == name {
			return i, nil
		}
	}
	return -1, fmt.Errorf("model %q: %w", name, store.ErrNotFound)
}

// samePath checks that a name in a replace body matches the path: there is no rename.
func samePath(kind, path string, body *string) error {
	if *body == "" {
		*body = path
	}
	if *body != path {
		return invalidf("%s %q: the name in the body (%q) differs from the path; to rename, delete and add again", kind, path, *body)
	}
	return nil
}

// AddProvider adds a provider with its accounts, after the others.
func AddProvider(in ProviderInput, kr *Keyring) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		if in.Name == "" {
			return invalidf("provider without name")
		}
		if _, err := findProvider(c, in.Name); err == nil {
			return fmt.Errorf("provider %q: %w", in.Name, ErrExists)
		}
		if len(in.AccountOrder) > 0 {
			return invalidf("provider %q: account_order is only for a replace", in.Name)
		}
		p, err := in.provider()
		if err != nil {
			return err
		}
		p.Accounts = []store.CatalogAccount{}
		for _, ai := range in.Accounts {
			a, err := ai.account(in.Name, nil, kr)
			if err != nil {
				return err
			}
			p.Accounts = append(p.Accounts, a)
		}
		c.Providers = append(c.Providers, p)
		return nil
	}
}

// ReplaceProvider replaces a provider's settings and keeps its accounts, in the
// order of in.AccountOrder when it is given.
func ReplaceProvider(name string, in ProviderInput) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findProvider(c, name)
		if err != nil {
			return err
		}
		if err := samePath("provider", name, &in.Name); err != nil {
			return err
		}
		if len(in.Accounts) > 0 {
			return invalidf("provider %q: accounts change through /providers/%s/accounts", name, name)
		}
		p, err := in.provider()
		if err != nil {
			return err
		}
		p.Accounts = c.Providers[i].Accounts
		if len(in.AccountOrder) > 0 {
			if p.Accounts, err = reorder(c.Providers[i], in.AccountOrder); err != nil {
				return err
			}
		}
		c.Providers[i] = p
		return nil
	}
}

func reorder(p store.CatalogProvider, order []string) ([]store.CatalogAccount, error) {
	if len(order) != len(p.Accounts) {
		return nil, invalidf("provider %q: account_order must name each of its %d accounts once", p.Name, len(p.Accounts))
	}
	out := make([]store.CatalogAccount, 0, len(order))
	for k, name := range order {
		j, err := accountIndex(&p, name)
		if err != nil || slices.Contains(order[:k], name) {
			return nil, invalidf("provider %q: account_order must name each of its %d accounts once", p.Name, len(p.Accounts))
		}
		out = append(out, p.Accounts[j])
	}
	return out, nil
}

// DeleteProvider removes a provider. Validation refuses it while a model uses it.
func DeleteProvider(name string) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findProvider(c, name)
		if err != nil {
			return err
		}
		c.Providers = slices.Delete(c.Providers, i, i+1)
		return nil
	}
}

// AddAccount adds an account after the provider's others.
func AddAccount(provider string, in AccountInput, kr *Keyring) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findProvider(c, provider)
		if err != nil {
			return err
		}
		p := &c.Providers[i]
		if in.Name == "" {
			return invalidf("provider %q: account without name", provider)
		}
		if _, err := accountIndex(p, in.Name); err == nil {
			return fmt.Errorf("provider %q account %q: %w", provider, in.Name, ErrExists)
		}
		a, err := in.account(provider, nil, kr)
		if err != nil {
			return err
		}
		p.Accounts = append(p.Accounts, a)
		return nil
	}
}

// ReplaceAccount replaces an account in its place. Without key_ref or api_key it keeps its key.
func ReplaceAccount(provider, account string, in AccountInput, kr *Keyring) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findProvider(c, provider)
		if err != nil {
			return err
		}
		p := &c.Providers[i]
		j, err := accountIndex(p, account)
		if err != nil {
			return err
		}
		if err := samePath("account", account, &in.Name); err != nil {
			return err
		}
		a, err := in.account(provider, &p.Accounts[j], kr)
		if err != nil {
			return err
		}
		p.Accounts[j] = a
		return nil
	}
}

// DeleteAccount removes an account. Validation refuses removing the last one.
func DeleteAccount(provider, account string) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findProvider(c, provider)
		if err != nil {
			return err
		}
		p := &c.Providers[i]
		j, err := accountIndex(p, account)
		if err != nil {
			return err
		}
		p.Accounts = slices.Delete(p.Accounts, j, j+1)
		return nil
	}
}

// AddModel adds a model after the others.
func AddModel(in store.CatalogModel) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		if in.Name == "" {
			return invalidf("model without name")
		}
		if _, err := findModel(c, in.Name); err == nil {
			return fmt.Errorf("model %q: %w", in.Name, ErrExists)
		}
		c.Models = append(c.Models, cleanModel(in))
		return nil
	}
}

// ReplaceModel replaces a model and its targets in its place.
func ReplaceModel(name string, in store.CatalogModel) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findModel(c, name)
		if err != nil {
			return err
		}
		if err := samePath("model", name, &in.Name); err != nil {
			return err
		}
		c.Models[i] = cleanModel(in)
		return nil
	}
}

// DeleteModel removes a model.
func DeleteModel(name string) func(*store.Catalog) error {
	return func(c *store.Catalog) error {
		i, err := findModel(c, name)
		if err != nil {
			return err
		}
		c.Models = slices.Delete(c.Models, i, i+1)
		return nil
	}
}

func cleanModel(m store.CatalogModel) store.CatalogModel {
	if m.Formats == nil {
		m.Formats = []string{}
	}
	targets := make([]store.CatalogTarget, 0, len(m.Targets))
	for _, t := range m.Targets {
		if t.Formats == nil {
			t.Formats = []string{}
		}
		targets = append(targets, t)
	}
	m.Targets = targets
	return m
}

// Normalize writes the defaults into c (type, base URL, policies, cooldown, credit
// cycle, target upstream and formats), as the file seed stores them (spec-0006 D49).
func Normalize(c *store.Catalog) {
	providers := make([]config.Provider, len(c.Providers))
	for i, p := range c.Providers {
		cp := config.Provider{Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, Policy: p.Policy, Sticky: p.Sticky, Cooldown: p.Cooldown}
		for _, a := range p.Accounts {
			ca := config.Account{Name: a.Name, BaseURL: a.BaseURL}
			if a.Credit != nil {
				ca.Credit = &config.Credit{Type: a.Credit.Type, USD: a.Credit.USD, CycleDay: a.Credit.CycleDay, Timezone: a.Credit.Timezone}
			}
			cp.Accounts = append(cp.Accounts, ca)
		}
		providers[i] = cp
	}
	models := make([]config.Model, len(c.Models))
	for i, m := range c.Models {
		cm := config.Model{Name: m.Name, Formats: append([]string(nil), m.Formats...), Policy: m.Policy, Sticky: m.Sticky}
		for _, t := range m.Targets {
			cm.Targets = append(cm.Targets, config.Target{Provider: t.Provider, Upstream: t.Upstream, Formats: append([]string(nil), t.Formats...)})
		}
		models[i] = cm
	}
	config.NormalizeCatalog(providers, models)
	for i := range c.Providers {
		p, cp := &c.Providers[i], providers[i]
		p.Type, p.BaseURL, p.Policy, p.Sticky, p.Cooldown = cp.Type, cp.BaseURL, cp.Policy, cp.Sticky, cp.Cooldown
		if p.Headers == nil {
			p.Headers = map[string]string{}
		}
		if len(p.Accounts) == 0 {
			continue // NormalizeCatalog added a default account; validation refuses the provider
		}
		for j := range p.Accounts {
			a, ca := &p.Accounts[j], cp.Accounts[j]
			a.BaseURL = ca.BaseURL
			if ca.Credit != nil {
				a.Credit = &store.Credit{Type: ca.Credit.Type, USD: ca.Credit.USD, CycleDay: ca.Credit.CycleDay, Timezone: ca.Credit.Timezone}
			}
		}
	}
	for i := range c.Models {
		m, cm := &c.Models[i], models[i]
		m.Formats, m.Policy, m.Sticky = orEmptyList(cm.Formats), cm.Policy, cm.Sticky
		if len(m.Targets) == 0 {
			continue // NormalizeCatalog made a short-form target; validation refuses the model
		}
		for j := range m.Targets {
			m.Targets[j].Upstream, m.Targets[j].Formats = cm.Targets[j].Upstream, orEmptyList(cm.Targets[j].Formats)
		}
	}
}

func orEmpty(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

func orEmptyList(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
