// Package demio is a Demio API v1 client for Laravel for Go: webinar events and dates,
// registrations and participants.
package demio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ErrAuthentication is a 401: check DEMIO_API_KEY and DEMIO_API_SECRET.
var ErrAuthentication = errors.New("demio: API authentication failed. Check the DEMIO_API_KEY and DEMIO_API_SECRET credentials")

// APIError is a refused call: message (or error), the HTTP status and the whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string { return "demio: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// APIKey is DEMIO_API_KEY, sent as Api-Key.
	APIKey string
	// APISecret is DEMIO_API_SECRET, sent as Api-Secret.
	APISecret string
	// BaseURL is DEMIO_BASE_URL, default https://my.demio.com/api/v1.
	BaseURL string
	// Timeout is DEMIO_TIMEOUT (seconds), default 8.
	Timeout time.Duration
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://my.demio.com/api/v1", Timeout: 8 * time.Second}
}

// Registration registers someone for an event.
type Registration struct {
	EventID, Name, Email string
	// DateID is a specific session; the event's next one when empty.
	DateID string
	RefURL string
}

// Demio is the API client.
type Demio struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Demio {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Demio{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Demio { return &Demio{config: cfg} }

// Register reads DEMIO_*.
func (d *Demio) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("DEMIO_API_KEY", "")
	cfg.APISecret = env.String("DEMIO_API_SECRET", "")
	cfg.BaseURL = env.String("DEMIO_BASE_URL", cfg.BaseURL)
	cfg.Timeout = time.Duration(env.Int("DEMIO_TIMEOUT", 8)) * time.Second
	for _, c := range d.configure {
		c(&cfg)
	}
	d.config = cfg
	app.Services(d)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Demio { return laravel.ServicesOf[*Demio](ctx) }

func (d *Demio) http() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(d.config.BaseURL, "/")).
		Timeout(d.config.Timeout).
		AcceptJSON().
		Header("Api-Key", d.config.APIKey).
		Header("Api-Secret", d.config.APISecret)
}

func send(res *httpclient.Response, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	if res.Status == 401 {
		return nil, ErrAuthentication
	}
	var body any
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("Demio API error (HTTP %d).", res.Status), Body: body}
		obj, _ := body.(map[string]any)
		if m, ok := obj["message"].(string); ok {
			e.Message = m
		} else if m, ok := obj["error"].(string); ok {
			e.Message = m
		}
		return nil, e
	}
	return body, nil
}

func object(body any, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	m, _ := body.(map[string]any)
	return m, nil
}

// list reads an array, or an object keyed "0", "1"... (Demio sends both), in key order.
func list(body any, err error) ([]any, error) {
	if err != nil {
		return nil, err
	}
	switch v := body.(type) {
	case []any:
		return v, nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		slices.SortFunc(keys, func(a, b string) int {
			x, errA := strconv.Atoi(a)
			y, errB := strconv.Atoi(b)
			if errA == nil && errB == nil {
				return x - y
			}
			return strings.Compare(a, b)
		})
		items := make([]any, len(keys))
		for i, k := range keys {
			items[i] = v[k]
		}
		return items, nil
	}
	return nil, nil
}

// Get reads a path.
func (d *Demio) Get(ctx context.Context, path string, query url.Values) (any, error) {
	return send(d.http().Query(query).Get(ctx, path))
}

// Post writes to a path.
func (d *Demio) Post(ctx context.Context, path string, body any) (any, error) {
	return send(d.http().JSON(body).Post(ctx, path))
}

// Ping checks the credentials.
func (d *Demio) Ping(ctx context.Context) (Result, error) { return object(d.Get(ctx, "/ping", nil)) }

// Events lists events, of one type (upcoming, past, automated) when kind isn't empty.
func (d *Demio) Events(ctx context.Context, kind string) ([]any, error) {
	var query url.Values
	if kind != "" {
		query = url.Values{"type": {kind}}
	}
	return list(d.Get(ctx, "/events", query))
}

// Event returns one event.
func (d *Demio) Event(ctx context.Context, eventID string) (Result, error) {
	return object(d.Get(ctx, "/event/"+eventID, nil))
}

// EventDate returns one session of an event.
func (d *Demio) EventDate(ctx context.Context, eventID, dateID string) (Result, error) {
	return object(d.Get(ctx, "/event/"+eventID+"/date/"+dateID, nil))
}

// RegisterFor registers someone for an event; the answer has the join_link.
func (d *Demio) RegisterFor(ctx context.Context, r Registration) (Result, error) {
	body := map[string]string{"id": r.EventID, "name": r.Name, "email": r.Email}
	if r.DateID != "" {
		body["date_id"] = r.DateID
	}
	if r.RefURL != "" {
		body["ref_url"] = r.RefURL
	}
	return object(d.Post(ctx, "/event/register", body))
}

// Participants lists a session's participants.
func (d *Demio) Participants(ctx context.Context, dateID string) ([]any, error) {
	return list(d.Get(ctx, "/date/"+dateID+"/participants", nil))
}
