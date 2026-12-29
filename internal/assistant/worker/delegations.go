package worker

import (
	"crypto/rand"
	"sync"
	"time"
)

// A queued activity must claim its own delegation within this window. A
// restarted worker has none and requires the user to explicitly resume.
const delegationClaimWindow = 10 * time.Minute

type delegationKey struct {
	runID      int64
	dispatchID string
}

type pendingDelegation struct {
	secret  string
	expires time.Time
	timer   *time.Timer
}

// DelegationStore holds one-time secrets in worker process memory only.
type DelegationStore struct {
	mu     sync.Mutex
	values map[delegationKey]pendingDelegation
}

func NewDelegationStore() *DelegationStore {
	return &DelegationStore{values: make(map[delegationKey]pendingDelegation)}
}

// Stage returns a non-secret ID that binds the credential to this dispatch,
// even when a later workflow reuses the same stable workflow ID.
func (s *DelegationStore) Stage(runID int64, secret string) string {
	return s.stage(runID, secret, delegationClaimWindow)
}

func (s *DelegationStore) stage(runID int64, secret string, ttl time.Duration) string {
	dispatchID := rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[delegationKey{runID, dispatchID}] = pendingDelegation{
		secret: secret, expires: time.Now().Add(ttl),
		timer: time.AfterFunc(ttl, func() { s.Discard(runID, dispatchID) }),
	}
	return dispatchID
}

func (s *DelegationStore) take(runID int64, dispatchID string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.remove(delegationKey{runID, dispatchID})
	if !ok || !time.Now().Before(value.expires) {
		return "", false
	}
	return value.secret, true
}

func (s *DelegationStore) Discard(runID int64, dispatchID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remove(delegationKey{runID, dispatchID})
}

func (s *DelegationStore) CancelRun(runID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key := range s.values {
		if key.runID == runID {
			s.remove(key)
		}
	}
}

func (s *DelegationStore) remove(key delegationKey) (pendingDelegation, bool) {
	value, ok := s.values[key]
	if ok {
		delete(s.values, key)
		value.timer.Stop()
	}
	return value, ok
}
