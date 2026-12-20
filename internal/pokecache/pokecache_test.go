package pokecache

import (
	"bytes"
	"testing"
)

func TestAddAndGet(t *testing.T) {
	cache := NewCache()

	val := []byte("hello")
	cache.Add("greeting", val)

	got, ok := cache.Get("greeting")
	if !ok {
		t.Fatalf("expected key %q to exist", "greeting")
	}
	if !bytes.Equal(got, val) {
		t.Errorf("Get(%q) = %q, want %q", "greeting", got, val)
	}
}

func TestGetMissingKey(t *testing.T) {
	cache := NewCache()

	got, ok := cache.Get("does-not-exist")
	if ok {
		t.Errorf("expected missing key to return ok=false")
	}
	if got != nil {
		t.Errorf("expected missing key to return nil, got %q", got)
	}
}

func TestAddReplacesExistingValue(t *testing.T) {
	cache := NewCache()

	cache.Add("key", []byte("old"))
	cache.Add("key", []byte("new"))

	got, ok := cache.Get("key")
	if !ok {
		t.Fatalf("expected key %q to exist", "key")
	}
	if !bytes.Equal(got, []byte("new")) {
		t.Errorf("Get(%q) = %q, want %q", "key", got, "new")
	}
}

func TestDistinctKeysDoNotOverwriteEachOther(t *testing.T) {
	cache := NewCache()

	cache.Add("one", []byte("1"))
	cache.Add("two", []byte("2"))
	cache.Add("three", []byte("3"))

	want := map[string][]byte{
		"one":   []byte("1"),
		"two":   []byte("2"),
		"three": []byte("3"),
	}
	for key, expected := range want {
		got, ok := cache.Get(key)
		if !ok {
			t.Errorf("expected key %q to exist", key)
			continue
		}
		if !bytes.Equal(got, expected) {
			t.Errorf("Get(%q) = %q, want %q", key, got, expected)
		}
	}
}
