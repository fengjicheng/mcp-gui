package handle

import "testing"

func TestParseSessionIDAcceptsDocumentedAliases(t *testing.T) {
	tests := []struct {
		name      string
		ref       string
		canonical string
		conn      int
		sess      int
	}{
		{name: "numeric alias", ref: "0:1", canonical: "con[0]/ses[1]", conn: 0, sess: 1},
		{name: "multi digit alias", ref: "12:3", canonical: "con[12]/ses[3]", conn: 12, sess: 3},
		{name: "app prefixed alias", ref: "/app/0:1", canonical: "con[0]/ses[1]", conn: 0, sess: 1},
		{name: "canonical", ref: "con[2]/ses[3]", canonical: "con[2]/ses[3]", conn: 2, sess: 3},
		{name: "app prefixed canonical", ref: "/app/con[2]/ses[3]", canonical: "con[2]/ses[3]", conn: 2, sess: 3},
		{name: "raw session id", ref: "/app/con[4]/ses[5]", canonical: "con[4]/ses[5]", conn: 4, sess: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := parseSessionID(tt.ref)
			if err != nil {
				t.Fatalf("parseSessionID(%q): %v", tt.ref, err)
			}
			if !parsed.MatchByID {
				t.Errorf("MatchByID = false, want true")
			}
			if parsed.ConnectionIndex != tt.conn || parsed.SessionIndex != tt.sess {
				t.Errorf("indexes = %d:%d, want %d:%d", parsed.ConnectionIndex, parsed.SessionIndex, tt.conn, tt.sess)
			}
			if got := canonicalSessionIDInput(tt.ref); got != tt.canonical {
				t.Errorf("canonicalSessionIDInput(%q) = %q, want %q", tt.ref, got, tt.canonical)
			}
		})
	}
}

func TestValidateScannerSessionsAcceptsNumericAlias(t *testing.T) {
	if err := validateScannerSessions([]map[string]interface{}{{"session_id": "0:1"}}); err != nil {
		t.Fatalf("documented alias rejected: %v", err)
	}
}
