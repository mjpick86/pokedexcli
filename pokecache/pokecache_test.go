package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cache := NewCache(time.Hour)
	cache.Add("first", []byte("original"))
	cache.Add("second", []byte("other"))
	cache.Add("first", []byte("updated"))

	for _, tc := range []struct {
		key   string
		want  string
		found bool
	}{
		{key: "first", want: "updated", found: true},
		{key: "second", want: "other", found: true},
		{key: "missing", found: false},
	} {
			got, ok := cache.Get(tc.key)
			if ok != tc.found || string(got) != tc.want {
				t.Fatalf("Get(%q) = %q, %v; want %q, %v", tc.key, got, ok, tc.want, tc.found)
			}
			if !ok && got != nil {
				t.Fatal("missing key should return nil")
			}
	}
}

func TestReaping(t *testing.T) {
	interval := 500*time.Millisecond
	cache := NewCache(interval)
	cache.Add("fresh", []byte("still here"))
	cache.Add("old", []byte("gone"))

	time.Sleep(interval/2)
	got, ok := cache.Get("fresh")
	if !ok || string(got) != "still here" {
		t.Fatalf("new entry 'fresh' expired")
	}

	time.Sleep(interval*3/2)
	got, ok = cache.Get("old")
	if ok {
		t.Fatalf("old entry 'old' not reaped")
	}
}
