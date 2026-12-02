package security

import "encoding/json"

type Secret struct{ value string }

func NewSecret(value string) Secret { return Secret{value: value} }

func (s Secret) Configured() bool { return s.value != "" }

func (s Secret) Reveal() string { return s.value }

func (s Secret) String() string {
	if !s.Configured() {
		return "<not configured>"
	}
	return "***redacted***"
}

func (s Secret) GoString() string { return s.String() }

func (s Secret) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }
