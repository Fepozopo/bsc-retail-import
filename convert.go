// Retail Sales Import combines retail sales exports into a headerless import CSV.
package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	outputName       = "reail_sales.csv"
	wholesaleChannel = "Faire: Sell Wholesale"
	unitPricePlaces  = 4
	utf8BOM          = "\xef\xbb\xbf"
)

// convertDirectory writes the directory's sales exports in filename order, using
// the last day of the month before now as the order date. It returns the output
// path on success and leaves any previous output untouched if conversion fails.
func convertDirectory(dir string, now time.Time) (string, error) {
	files, err := os.ReadDir(dir) // ReadDir returns entries sorted by filename.
	if err != nil {
		return "", err
	}

	// Finish parsing and writing before replacing an existing import file.
	temp, err := os.CreateTemp(dir, ".retail-sales-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()

	writer := csv.NewWriter(temp)
	// Use the local year and month, but calculate the date without DST shifts.
	orderDate := time.Date(now.Year(), now.Month(), 0, 0, 0, 0, 0, time.UTC).Format("20060102")
	id := 1
	for _, file := range files {
		name := file.Name()
		if !file.Type().IsRegular() || !strings.EqualFold(filepath.Ext(name), ".csv") || strings.EqualFold(name, outputName) {
			continue
		}
		wrote, err := convertFile(filepath.Join(dir, name), strconv.Itoa(id), orderDate, writer)
		if err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		if wrote {
			id++
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}
	output := filepath.Join(dir, outputName)
	if err := os.Rename(temp.Name(), output); err != nil {
		return "", err
	}
	return output, nil
}

// convertFile writes eligible rows from path using the supplied file ID and
// order date. It reports whether the file contributed any rows to writer.
func convertFile(path, id, orderDate string, writer *csv.Writer) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	input := bufio.NewReader(file)
	// OAT exports can put a BOM before the first quoted header field.
	if prefix, _ := input.Peek(len(utf8BOM)); string(prefix) == utf8BOM {
		input.Discard(len(utf8BOM))
	}
	reader := csv.NewReader(input)
	header, err := reader.Read()
	if err == io.EOF {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Both header layouts store SKU, quantity, and sales in columns B–D.
	if len(header) < 4 {
		return false, fmt.Errorf("need at least 4 columns, found %d", len(header))
	}
	name := filepath.Base(path)
	source := strings.ToUpper(strings.TrimSuffix(name, filepath.Ext(name)))

	wrote := false
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return wrote, nil
		}
		if err != nil {
			return false, err
		}
		if source == "21" && row[0] == wholesaleChannel {
			continue
		}

		quantity := strings.TrimSpace(row[2])
		units, err := strconv.ParseInt(quantity, 10, 64)
		if err != nil {
			line, _ := reader.FieldPos(2)
			return false, fmt.Errorf("line %d, quantity: %w", line, err)
		}
		if units <= 0 {
			continue
		}
		// Keep the calculation exact until rounding the final per-unit price.
		sales, ok := new(big.Rat).SetString(strings.TrimSpace(row[3]))
		if !ok {
			line, _ := reader.FieldPos(3)
			return false, fmt.Errorf("line %d, invalid net sales %q", line, row[3])
		}
		if sales.Sign() < 0 {
			continue
		}
		price := sales.Quo(sales, big.NewRat(units, 1)).FloatString(unitPricePlaces)
		if err := writer.Write([]string{id, orderDate, row[1], quantity, price, source}); err != nil {
			return false, err
		}
		wrote = true
	}
}
