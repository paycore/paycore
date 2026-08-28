// Package ids mints the public identifiers used across the platform.
//
// Identifiers are prefixed and lexicographically sortable (ULID), so a log
// line or a provider reference tells you what kind of object it points at and
// roughly when it was created.
package ids

import (
	"crypto/rand"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// Prefix marks the object type an identifier belongs to.
type Prefix string

const (
	Customer      Prefix = "cus"
	Plan          Prefix = "plan"
	Subscription  Prefix = "sub"
	Payment       Prefix = "pay"
	Attempt       Prefix = "att"
	Refund        Prefix = "ref"
	Event         Prefix = "evt"
	ProviderEvent Prefix = "pev"
	Request       Prefix = "req"
	Correlation   Prefix = "cor"
	Job           Prefix = "job"
)

// New returns a new identifier such as "pay_01J8Z9C4KQ4T6R0Q7E8H1M2N3P".
func New(p Prefix) string {
	return string(p) + "_" + ulid.MustNew(ulid.Timestamp(time.Now().UTC()), rand.Reader).String()
}

// HasPrefix reports whether id belongs to the given object type.
func HasPrefix(id string, p Prefix) bool {
	return strings.HasPrefix(id, string(p)+"_")
}

// SplitPrefix returns the prefix and the ULID portion of an identifier.
func SplitPrefix(id string) (prefix string, rest string, ok bool) {
	prefix, rest, ok = strings.Cut(id, "_")
	return prefix, rest, ok && prefix != "" && rest != ""
}
