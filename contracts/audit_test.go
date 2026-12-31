// SPDX-License-Identifier: Apache-2.0

package contracts

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAuditEventJSONShapeAndMetadataOnly(t *testing.T) {
	at := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	event := AuditEvent{
		EventID: "11111111-1111-5111-8111-111111111111", OccurredAt: at,
		Event: "skill_load_allowed", Outcome: "allowed", Reason: "allowed",
		Kind: "skill", TargetKind: "release", TargetID: "rel-1",
		SkillID: "dev.skill", Version: "v1", Digest: "sha256:" + strings.Repeat("a", 64),
		Scope: "scope-alpha", SessionID: "session-1", TurnID: "turn-1",
		Actor: "service:agent", ContentLength: 42, Round: 2,
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var decoded AuditEvent
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.EventID != event.EventID || !decoded.OccurredAt.Equal(at) || decoded.Event != event.Event {
		t.Fatalf("round trip = %+v want %+v", decoded, event)
	}
	typ := reflect.TypeOf(AuditEvent{})
	allowedFields := map[string]bool{
		"EventID": true, "OccurredAt": true, "Event": true, "Outcome": true,
		"Reason": true, "Kind": true, "TargetKind": true, "TargetID": true,
		"SkillID": true, "Version": true, "Digest": true, "Scope": true,
		"SessionID": true, "TurnID": true, "Actor": true, "Caller": true, "ContentLength": true,
		"Round": true, "FindingRules": true,
	}
	for i := 0; i < typ.NumField(); i++ {
		if !allowedFields[typ.Field(i).Name] {
			t.Fatalf("AuditEvent has unexpected field %q outside the flat metadata allowlist", typ.Field(i).Name)
		}
	}
	if len(allowedFields) != typ.NumField() {
		t.Fatalf("AuditEvent field count=%d allowlist=%d", typ.NumField(), len(allowedFields))
	}
	if strings.Contains(string(encoded), "system_prompt") {
		t.Fatalf("audit event JSON contains prompt body marker: %s", encoded)
	}
}

func TestAuditSinkIsPlainInterface(t *testing.T) {
	var sink AuditSink
	if sink != nil {
		t.Fatal("zero AuditSink must be nil")
	}
	typ := reflect.TypeOf((*AuditSink)(nil)).Elem()
	if typ.Kind() != reflect.Interface || typ.NumMethod() != 1 || typ.Method(0).Name != "Emit" {
		t.Fatalf("AuditSink shape = %v, want single Emit method interface", typ)
	}
}
