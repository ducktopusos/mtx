package notify

import "testing"

func TestStripMarkupBareSubteamResolved(t *testing.T) {
	got := StripMarkupWithUserGroups(
		"dear <!subteam^S0TESTGRP01> hello",
		nil,
		map[string]string{"S0TESTGRP01": "platform-team"},
	)
	if got != "dear @platform-team hello" {
		t.Errorf("StripMarkupWithUserGroups = %q; want %q", got, "dear @platform-team hello")
	}
}

func TestStripMarkupBareSubteamUnresolved(t *testing.T) {
	got := StripMarkupWithUserGroups("dear <!subteam^S0MISSING> hello", nil, nil)
	if got != "dear @group hello" {
		t.Errorf("StripMarkupWithUserGroups = %q; want %q", got, "dear @group hello")
	}
}

func TestStripMarkupSubteamLabelWithoutAt(t *testing.T) {
	got := StripMarkupWithUserGroups("dear <!subteam^S123|eng> hello", nil, nil)
	if got != "dear @eng hello" {
		t.Errorf("StripMarkupWithUserGroups = %q; want %q", got, "dear @eng hello")
	}
}
