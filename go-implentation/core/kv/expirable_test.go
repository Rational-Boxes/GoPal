package kv

import (
	"context"
	"testing"
	"time"
)

func TestMemoryExpirableStore(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(1000, 0)
	s := NewMemoryExpirableStore("c")
	s.Now = func() time.Time { return now }
	if err := s.SetWithExpire(ctx, "a", "x", 10); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.SetWithExpireIfNotExists(ctx, "a", "y", 10); ok {
		t.Fatal("set an existing key")
	}
	if v, _ := s.Get(ctx, "a"); v != "x" {
		t.Fatalf("got %v", v)
	}
	now = now.Add(10 * time.Second)
	if v, _ := s.Get(ctx, "a"); v != nil {
		t.Fatalf("expired item read as %v", v)
	}
	if ok, _ := s.SetWithExpireIfNotExists(ctx, "a", "y", 10); !ok {
		t.Fatal("could not set an expired key")
	}
	_ = s.Set(ctx, "a", "z")
	now = now.Add(time.Hour)
	if v, _ := s.Get(ctx, "a"); v != "z" {
		t.Fatalf("set() item expired: %v", v)
	}
}
