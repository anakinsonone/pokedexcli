package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddAndGet(t *testing.T) {
	cache := NewCache(time.Minute)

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
	cache := NewCache(time.Minute)

	got, ok := cache.Get("does-not-exist")
	if ok {
		t.Errorf("expected missing key to return ok=false")
	}
	if got != nil {
		t.Errorf("expected missing key to return nil, got %q", got)
	}
}

func TestAddReplacesExistingValue(t *testing.T) {
	cache := NewCache(time.Minute)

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
	cache := NewCache(time.Minute)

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

func TestFreshEntryStaysAvailable(t *testing.T) {
	interval := 50 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("fresh", []byte("still here"))
	// Wait across a tick without exceeding the entry's max age.
	time.Sleep(interval / 2)

	got, ok := cache.Get("fresh")
	if !ok {
		t.Fatal("expected fresh entry to still be available")
	}
	if !bytes.Equal(got, []byte("still here")) {
		t.Errorf("Get(fresh) = %q, want %q", got, "still here")
	}
}

func TestOldEntryIsEventuallyRemoved(t *testing.T) {
	interval := 20 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("old", []byte("expired"))

	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, ok := cache.Get("old"); !ok {
			return // reaped as expected
		}
		if time.Now().After(deadline) {
			t.Fatal("expected old entry to be reaped, but it is still present")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestReapOnlyRemovesExpiredEntries(t *testing.T) {
	interval := 40 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("stale", []byte("old"))
	time.Sleep(interval + 5*time.Millisecond)
	cache.Add("fresh", []byte("new"))

	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, ok := cache.Get("stale"); !ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("expected stale entry to be reaped")
		}
		time.Sleep(5 * time.Millisecond)
	}

	got, ok := cache.Get("fresh")
	if !ok {
		t.Fatal("expected fresh entry to remain available")
	}
	if !bytes.Equal(got, []byte("new")) {
		t.Errorf("Get(fresh) = %q, want %q", got, "new")
	}
}
