package worker

import (
	"testing"
	"time"
)

func TestDelegationsIsolateDispatchesAndAllowOneClaim(t *testing.T) {
	store := NewDelegationStore()
	t.Cleanup(func() { store.CancelRun(1) })

	accepted := store.Stage(1, "accepted")
	rejected := store.Stage(1, "rejected")
	store.Discard(1, rejected)
	if _, ok := store.take(1, rejected); ok {
		t.Fatal("rejected dispatch still has authority")
	}
	if _, ok := store.take(2, accepted); ok {
		t.Fatal("different run claimed the delegation")
	}
	if secret, ok := store.take(1, accepted); !ok || secret != "accepted" {
		t.Fatal("accepted dispatch lost or received a different delegation")
	}
	if _, ok := store.take(1, accepted); ok {
		t.Fatal("delegation was claimed twice")
	}
}

func TestDelegationsFailClosedOnCancelOrExpiredClaim(t *testing.T) {
	store := NewDelegationStore()
	first := store.Stage(1, "first")
	second := store.Stage(1, "second")
	store.CancelRun(1)
	for _, id := range []string{first, second} {
		if _, ok := store.take(1, id); ok {
			t.Fatal("canceled run retained authority")
		}
	}

	expired := store.stage(2, "expired", -time.Second)
	if _, ok := store.take(2, expired); ok {
		t.Fatal("expired delegation remained usable")
	}
}
