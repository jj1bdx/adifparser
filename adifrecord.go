package adifparser

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
)

// Public interface for ADIFRecords
type ADIFRecord interface {
	// Print as ADIF String
	ToString() string
	// Fingerprint for duplication detection
	Fingerprint() string
	// Setters and getters
	GetValue(string) (string, error)
	SetValue(string, string)
	// Get all of the present field names
	GetFields() []string
	// Delete a field
	DeleteField(string) (bool, error)
}

// Internal implementation for ADIFRecord
type baseADIFRecord struct {
	values map[string]string
}

// Errors
var ErrNoSuchField = errors.New("no such field")

// Create a new ADIFRecord from scratch
func NewADIFRecord() *baseADIFRecord {
	record := &baseADIFRecord{}
	record.values = make(map[string]string)
	return record
}

func serializeField(name string, value string) string {
	return fmt.Sprintf("<%s:%d>%s", name, len(value), value)
}

// Print an ADIFRecord as a string
func (r *baseADIFRecord) ToString() string {
	var record bytes.Buffer
	for _, n := range adifFieldOrder {
		if v, ok := r.values[n]; ok {
			record.WriteString(serializeField(n, v))
		}
	}
	// Handle custom fields
	// Pick up custom field names as keys first
	custom_keys := make([]string, 0, len(r.values))
	for n := range r.values {
		if !isStandardADIFField(n) {
			custom_keys = append(custom_keys, n)
		}
	}
	// Sort the custom keys
	sort.Strings(custom_keys)
	// Print the custom fields with sorted keys
	for _, k := range custom_keys {
		record.WriteString(serializeField(k, r.values[k]))
	}
	return record.String()
}

// Get fingerprint of ADIFRecord.
// The hash input includes field-name framing and a NUL separator so two
// distinct field maps cannot serialize to the same byte string (avoids
// collisions when values legally contain the previous '|' delimiter or
// when a missing field is indistinguishable from an empty one). Values
// are ASCII-uppercased before hashing so callsigns, bands, and modes
// from loggers using different case conventions still dedupe.
func (r *baseADIFRecord) Fingerprint() string {
	fpfields := []string{
		"call", "station_callsign", "band",
		"freq", "mode", "qso_date", "time_on",
		"time_off"}
	h := sha256.New()
	for _, f := range fpfields {
		if v, ok := r.values[f]; ok {
			h.Write([]byte(f))
			h.Write([]byte{'='})
			h.Write(bStrictToUpper([]byte(v)))
			h.Write([]byte{0})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Get a value
func (r *baseADIFRecord) GetValue(name string) (string, error) {
	name = string(bStrictToLower([]byte(name)))
	if v, ok := r.values[name]; ok {
		return v, nil
	}
	return "", ErrNoSuchField
}

// Set a value
func (r *baseADIFRecord) SetValue(name string, value string) {
	r.values[string(bStrictToLower([]byte(name)))] = value
}

// Get all of the present field names
func (r *baseADIFRecord) GetFields() []string {
	keys := make([]string, len(r.values))
	i := 0
	for k := range r.values {
		keys[i] = k
		i++
	}
	return keys
}

// Delete a field (from the internal map)
func (r *baseADIFRecord) DeleteField(name string) (bool, error) {
	name = string(bStrictToLower([]byte(name)))
	if _, ok := r.values[name]; ok {
		delete(r.values, name)
		return true, nil
	}
	return false, ErrNoSuchField
}
