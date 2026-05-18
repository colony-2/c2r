package cmd

import "testing"

func TestResolveOwnerAndName(t *testing.T) {
	owner, name, err := resolveOwnerAndName("colony-2", "", "c2r")
	if err != nil {
		t.Fatalf("resolveOwnerAndName returned error: %v", err)
	}
	if owner != "colony-2" || name != "c2r" {
		t.Fatalf("owner/name = %q/%q, want colony-2/c2r", owner, name)
	}

	owner, name, err = resolveOwnerAndName("", "", "team/service")
	if err != nil {
		t.Fatalf("resolveOwnerAndName returned error: %v", err)
	}
	if owner != "team" || name != "service" {
		t.Fatalf("owner/name = %q/%q, want team/service", owner, name)
	}
}

func TestParseVisibility(t *testing.T) {
	private, err := parseVisibility("private")
	if err != nil {
		t.Fatalf("parseVisibility returned error: %v", err)
	}
	if !private {
		t.Fatal("private visibility returned false")
	}

	private, err = parseVisibility("public")
	if err != nil {
		t.Fatalf("parseVisibility returned error: %v", err)
	}
	if private {
		t.Fatal("public visibility returned true")
	}

	if _, err = parseVisibility("internal"); err == nil {
		t.Fatal("internal visibility returned nil error")
	}
}
