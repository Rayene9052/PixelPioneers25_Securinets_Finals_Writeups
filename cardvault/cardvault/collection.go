package main

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type orderedFields struct {
	columns []string
	values  []any
}

func extractRawOrderedFields(raw []byte) (orderedFields, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	token, err := dec.Token()
	if err != nil {
		return orderedFields{}, err
	}
	if token != json.Delim('{') {
		return orderedFields{}, fmt.Errorf("expected object")
	}

	var fields orderedFields
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return orderedFields{}, err
		}
		key, ok := keyToken.(string)
		if !ok {
			return orderedFields{}, fmt.Errorf("expected object key")
		}
		var value any
		if err := dec.Decode(&value); err != nil {
			return orderedFields{}, err
		}
		fields.columns = append(fields.columns, key)
		fields.values = append(fields.values, value)
	}
	if _, err := dec.Token(); err != nil {
		return orderedFields{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return orderedFields{}, fmt.Errorf("unexpected data after object")
		}
		return orderedFields{}, err
	}
	return fields, nil
}

func buildInsertArgs(fields orderedFields, listingID, username string) ([]string, []any) {
	columns := make([]string, 0, len(fields.columns)+2)
	values := make([]any, 0, len(fields.values)+2)
	for i, column := range fields.columns {
		if !asciiEqualFold(column, "is_preview") {
			continue
		}
		value := fields.values[i]
		if preview, ok := value.(bool); ok {
			if preview {
				value = 1
			} else {
				value = 0
			}
		}
		columns = append(columns, column) // preserve casing and order
		values = append(values, value)
	}
	columns = append(columns, "listing_id", "username")
	values = append(values, listingID, username)
	return columns, values
}

func unicodeFoldAlias(value, expected string) bool {
	return !asciiEqualFold(value, expected) && strings.EqualFold(value, expected)
}

var requestFieldNames = []string{"listing_id", "is_preview"}

func hasUnicodeFoldAlias(fields orderedFields, names []string) bool {
	for _, column := range fields.columns {
		for _, name := range names {
			if unicodeFoldAlias(column, name) {
				return true
			}
		}
	}
	return false
}

func validListingField(fields orderedFields, expected string) bool {
	count := 0
	for i, column := range fields.columns {
		if !asciiEqualFold(column, "listing_id") {
			continue
		}
		count++
		value, ok := fields.values[i].(string)
		if !ok || value != expected {
			return false
		}
	}
	return count == 1
}

func asciiEqualFold(value, expected string) bool {
	if len(value) != len(expected) {
		return false
	}
	for i := 0; i < len(value); i++ {
		b := value[i]
		if b >= 0x80 {
			return false // reject non-ASCII
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if b != expected[i] {
			return false
		}
	}
	return true
}

const badRequestMsg = "bad request"

func writeBadRequest(w http.ResponseWriter) {
	http.Error(w, badRequestMsg, http.StatusBadRequest)
}

func (a *app) addCollection(w http.ResponseWriter, r *http.Request, username string) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	fields, err := extractRawOrderedFields(raw)
	if err != nil {
		writeBadRequest(w)
		return
	}
	if hasUnicodeFoldAlias(fields, requestFieldNames) {
		writeBadRequest(w)
		return
	}

	var request struct {
		ListingID string `json:"listing_id"`
		IsPreview bool   `json:"is_preview"`
	}
	if err := json.Unmarshal(raw, &request); err != nil {
		writeBadRequest(w)
		return
	}
	listing, ok := catalogByID[request.ListingID]
	if !ok {
		http.Error(w, "unknown listing", http.StatusNotFound)
		return
	}
	if !validListingField(fields, request.ListingID) {
		writeBadRequest(w)
		return
	}

	tx, err := a.db.Begin()
	if err != nil {
		http.Error(w, "could not begin purchase", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	if !request.IsPreview {
		var bankroll int
		if err := tx.QueryRow(`SELECT bankroll FROM users WHERE username=?`, username).Scan(&bankroll); err != nil {
			http.Error(w, "user not found", http.StatusInternalServerError)
			return
		}
		if listing.Price > bankroll {
			http.Error(w, "insufficient funds", http.StatusPaymentRequired)
			return
		}
		if _, err := tx.Exec(`UPDATE users SET bankroll = bankroll - ? WHERE username=?`, listing.Price, username); err != nil {
			http.Error(w, "could not charge bankroll", http.StatusInternalServerError)
			return
		}
	}

	columns, values := buildInsertArgs(fields, listing.ID, username)
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(values)), ",")
	query := fmt.Sprintf("INSERT INTO collection (%s) VALUES (%s)", strings.Join(columns, ","), placeholders)
	if _, err := tx.Exec(query, values...); err != nil {
		http.Error(w, "could not add collection item", http.StatusBadRequest)
		return
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "could not save collection item", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"status": "added", "listing_id": listing.ID})
}

type collectionItem struct {
	ID        int64  `json:"id"`
	ListingID string `json:"listing_id"`
	Name      string `json:"name"`
	IsPreview bool   `json:"is_preview"`
}

func (a *app) getCollection(w http.ResponseWriter, _ *http.Request, username string) {
	rows, err := a.db.Query(`SELECT id, listing_id, is_preview FROM collection WHERE username=? ORDER BY id`, username)
	if err != nil {
		http.Error(w, "could not read collection", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := make([]collectionItem, 0)
	for rows.Next() {
		var item collectionItem
		var preview sql.NullInt64
		if err := rows.Scan(&item.ID, &item.ListingID, &preview); err != nil {
			http.Error(w, "could not read collection", http.StatusInternalServerError)
			return
		}
		listing, ok := catalogByID[item.ListingID]
		if !ok {
			http.Error(w, "collection contains an unknown listing", http.StatusInternalServerError)
			return
		}
		item.Name = listing.Name
		item.IsPreview = preview.Valid && preview.Int64 != 0
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "could not read collection", http.StatusInternalServerError)
		return
	}
	writeJSON(w, items)
}

func (a *app) exportCollection(w http.ResponseWriter, _ *http.Request, username string) {
	rows, err := a.db.Query(`SELECT id, listing_id, is_preview FROM collection WHERE username=? ORDER BY id`, username)
	if err != nil {
		http.Error(w, "could not read collection", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type exportRow struct {
		id        int64
		listingID string
		preview   bool
	}
	items := make([]exportRow, 0)
	counts := make(map[string]int)
	for rows.Next() {
		var item exportRow
		var preview sql.NullInt64
		if err := rows.Scan(&item.id, &item.listingID, &preview); err != nil {
			http.Error(w, "could not read collection", http.StatusInternalServerError)
			return
		}
		item.preview = preview.Valid && preview.Int64 != 0
		if _, ok := catalogByID[item.listingID]; !ok {
			http.Error(w, "collection contains an unknown listing", http.StatusInternalServerError)
			return
		}
		items = append(items, item)
		counts[item.listingID]++
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "could not read collection", http.StatusInternalServerError)
		return
	}

	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	for _, item := range items {
		filename := "full.txt"
		if item.preview {
			filename = "preview.txt"
		}
		content, err := os.ReadFile(filepath.Join(a.assetRoot, item.listingID, filename))
		if err != nil {
			http.Error(w, "card asset unavailable", http.StatusInternalServerError)
			return
		}
		entryName := item.listingID + ".txt"
		if counts[item.listingID] > 1 {
			entryName = fmt.Sprintf("%s-%d.txt", item.listingID, item.id)
		}
		entry, err := archive.Create(entryName)
		if err != nil {
			http.Error(w, "could not build export", http.StatusInternalServerError)
			return
		}
		if _, err := entry.Write(content); err != nil {
			http.Error(w, "could not build export", http.StatusInternalServerError)
			return
		}
	}
	if err := archive.Close(); err != nil {
		http.Error(w, "could not build export", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="collection.zip"`)
	_, _ = w.Write(output.Bytes())
}
