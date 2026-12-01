package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// TestConvertDirectory checks the generated CSV, including per-file IDs,
// filters, SKU preservation, and four-place rounding.
func TestConvertDirectory(t *testing.T) {
	dir := t.TempDir()
	const header = "Sales channel,Product variant SKU,Quantity ordered,Net sales\n"
	writeFixture(t, dir, "00.csv", "")
	writeFixture(t, dir, "21.csv", header+"Faire: Sell Wholesale,excluded,1,2\nOnline Store,0123,32,1\nShop,0042,1,0\n")
	writeFixture(t, dir, "BJP.csv", header)
	writeFixture(t, dir, "OTHER.csv", header+"Online Store,excluded,0,5\n")
	writeFixture(t, dir, "bsc.csv", header+"Online Store,negative-sales,2,-4\nFaire: Sell Wholesale,\" SKU, 1 \",3,14.86\n")
	writeFixture(t, dir, "oat.CSV", "\xef\xbb\xbf\"Product title\",SKU,Items sold,N. Revenue,Orders\r\nCard,0095,10,37.51,2\r\nReturn,excluded,-1,-3.99,0\r\n")
	writeFixture(t, dir, "reail_sales.csv", "previous import\n")
	writeFixture(t, dir, "notes.txt", "not a CSV")
	if err := os.Mkdir(filepath.Join(dir, "archive.csv"), 0o755); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2027, time.January, 1, 0, 15, 0, 0, time.FixedZone("UTC+1", 3600))
	path, err := convertDirectory(dir, now)
	if err != nil {
		t.Fatalf("convertDirectory(%q, %s): expected success, got %v", dir, now, err)
	}
	if want := filepath.Join(dir, "reail_sales.csv"); path != want {
		t.Fatalf("convertDirectory(%q, %s): output path %q, want %q", dir, now, path, want)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "1,20261231,0123,32,0.0313,21\n" +
		"1,20261231,0042,1,0.0000,21\n" +
		"2,20261231,\" SKU, 1 \",3,4.9533,BSC\n" +
		"3,20261231,0095,10,3.7510,OAT\n"
	if string(got) != want {
		t.Errorf("output for %q at %s:\ngot:\n%s\nwant:\n%s", dir, now, got, want)
	}
}

// TestConvertDirectoryFailures checks that a malformed input is reported and
// does not overwrite a previous result or leave a temporary file behind.
func TestConvertDirectoryFailures(t *testing.T) {
	dir := t.TempDir()
	const previous = "previous import\n"
	writeFixture(t, dir, "reail_sales.csv", previous)
	writeFixture(t, dir, "BSC.csv", "Channel,SKU,Quantity,Sales\nShop,123,1,5\nShop,234,invalid,5\n")
	now := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	path, err := convertDirectory(dir, now)
	var numErr *strconv.NumError
	if path != "" || !errors.As(err, &numErr) || numErr.Num != "invalid" || !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("convertDirectory(%q, %s): got (%q, %v), want empty path and quantity syntax error for %q", dir, now, path, err, "invalid")
	}
	output := filepath.Join(dir, "reail_sales.csv")
	if got, err := os.ReadFile(output); err != nil || string(got) != previous {
		t.Errorf("read %q after failed conversion: got (%q, %v), want (%q, nil)", output, got, err, previous)
	}
	if files, err := filepath.Glob(filepath.Join(dir, "*.tmp")); err != nil || len(files) != 0 {
		t.Errorf("temporary output in %q after failed conversion: got (%v, %v), want no files and no error", dir, files, err)
	}
}

// writeFixture writes the given contents to a named test input in dir.
func writeFixture(t *testing.T, dir, name, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}
