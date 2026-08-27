package provider

import (
	"errors"
	"testing"
)

type fakeProvider struct{}

func (fakeProvider) ID() string   { return "fake" }
func (fakeProvider) Type() string { return "fake" }

func TestFactoryRegistryGet(t *testing.T) {
	registry := NewFactoryRegistry(map[string]Factory{
		"fake": func() (Provider, error) { return fakeProvider{}, nil },
	})

	got, err := registry.Get("fake")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID() != "fake" {
		t.Fatalf("Get().ID() = %q", got.ID())
	}
}

func TestFactoryRegistryGetMissingProvider(t *testing.T) {
	registry := NewFactoryRegistry(nil)
	if _, err := registry.Get("missing"); err == nil {
		t.Fatal("Get() error = nil")
	}
}

func TestFactoryRegistryWrapsFactoryError(t *testing.T) {
	want := errors.New("credential missing")
	registry := NewFactoryRegistry(map[string]Factory{
		"fake": func() (Provider, error) { return nil, want },
	})

	_, err := registry.Get("fake")
	if !errors.Is(err, want) {
		t.Fatalf("Get() error = %v, want wrapped %v", err, want)
	}
}
