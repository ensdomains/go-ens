// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package main

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Only a missing artifact is absent; an artifact that cannot be read is an
// error, so a failed read cannot drop a contract from generation or fall
// back to an older deployment.
func TestExistsOnlyTreatsMissingAsAbsent(t *testing.T) {
	root := t.TempDir()
	deployments := filepath.Join(root, "deployments")
	addresses := filepath.Join(root, "docs", "addresses")
	for _, dir := range []string{filepath.Join(deployments, "net"), addresses} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	doc := "| Contract | Address |\n| --- | --- |\n| Listed | [0x0000000000000000000000000000000000000001](x) |\n"
	if err := os.WriteFile(filepath.Join(addresses, "net.md"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deployments, "net", "Present.json"), []byte(`{"abi":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// A directory where the artifact should be: reading it fails, but not
	// because it is missing.
	if err := os.MkdirAll(filepath.Join(deployments, "net-adhoc", "Unreadable.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := newSource(deployments, "")

	if ok, err := s.exists("net", "Present"); err != nil || !ok {
		t.Fatalf("Present: got %v, %v; want true, nil", ok, err)
	}
	if ok, err := s.exists("net", "Missing"); err != nil || ok {
		t.Fatalf("Missing: got %v, %v; want false, nil", ok, err)
	}
	if _, err := s.exists("net", "Unreadable"); err == nil {
		t.Fatal("Unreadable: got nil error")
	}
}

// An ad-hoc artifact at another address than the document lists is reported
// as a mismatch, not hidden by the main namespace lacking the artifact.
func TestCurrentArtifactKeepsAddressMismatch(t *testing.T) {
	root := t.TempDir()
	deployments := filepath.Join(root, "deployments")
	addresses := filepath.Join(root, "docs", "addresses")
	for _, dir := range []string{filepath.Join(deployments, "net-adhoc"), addresses} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	doc := "| Contract | Address |\n| --- | --- |\n| Listed | [0x0000000000000000000000000000000000000001](x) |\n"
	if err := os.WriteFile(filepath.Join(addresses, "net.md"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	other := `{"address":"0x0000000000000000000000000000000000000002","abi":[]}`
	if err := os.WriteFile(filepath.Join(deployments, "net-adhoc", "Listed.json"), []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	s := newSource(deployments, "")

	_, err := s.currentArtifact("net", "Listed")
	if err == nil || errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "document says") {
		t.Fatalf("got %v, want the address mismatch", err)
	}
}

func TestFetchReportsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	s := newSource("", "")

	if _, err := s.fetch(srv.URL + "/missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("404: got %v, want fs.ErrNotExist", err)
	}
	if _, err := s.fetch(srv.URL + "/down"); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("503: got %v, want an error other than fs.ErrNotExist", err)
	}
}
