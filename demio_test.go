package demio_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-demio"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{demio.New()}}, laraveltest.Env(map[string]string{
		"DEMIO_API_KEY":    "key",
		"DEMIO_API_SECRET": "secret",
	}))
	return client, httpclienttest.New(client)
}

func TestCallsTheAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("my.demio.com/api/v1/events*", httpclienttest.JSON(map[string]any{"0": map[string]any{"id": 1}, "1": map[string]any{"id": 2}}))
	fake.Respond("*", httpclienttest.JSON(map[string]any{"join_link": "https://my.demio.com/join/x"}))
	ctx := client.Context()
	d := demio.From(ctx)
	events, err := d.Events(ctx, "upcoming")
	if err != nil || len(events) != 2 || events[1].(map[string]any)["id"] != float64(2) {
		t.Fatalf("events = %v %v", events, err)
	}
	if _, err := d.RegisterFor(ctx, demio.Registration{EventID: "42", Name: "Ann", Email: "ann@acme.com", DateID: "7"}); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if sent[0].URL != "https://my.demio.com/api/v1/events?type=upcoming" ||
		sent[0].Header.Get("Api-Key") != "key" || sent[0].Header.Get("Api-Secret") != "secret" {
		t.Errorf("events = %s %v", sent[0].URL, sent[0].Header)
	}
	var body, want any
	_ = json.Unmarshal(sent[1].Body, &body)
	_ = json.Unmarshal([]byte(`{"id":"42","name":"Ann","email":"ann@acme.com","date_id":"7"}`), &want)
	if !reflect.DeepEqual(body, want) {
		t.Errorf("register = %s", sent[1].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*/ping", httpclienttest.Text("").WithStatus(401))
	fake.Respond("*", httpclienttest.JSON(map[string]any{"message": "Event not found"}).WithStatus(404))
	ctx := client.Context()
	d := demio.From(ctx)
	if _, err := d.Ping(ctx); !errors.Is(err, demio.ErrAuthentication) {
		t.Errorf("ping = %v", err)
	}
	var apiErr *demio.APIError
	if _, err := d.Event(ctx, "nope"); !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != "Event not found" {
		t.Errorf("event = %v", err)
	}
}
