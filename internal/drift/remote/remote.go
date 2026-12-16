// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package remote keeps the spec APIM answered at the operator's last write in a status field.
// Drift detection compares it with APIM instead of the previous version of the resource, so values APIM
// rewrites on save are not taken for changes made in APIM.
package remote

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	// Version prefixes the payload. It changes when the encoding changes: a payload of another version is not read.
	Version = "v1"
	// MaxEncodedSize is the largest payload kept in a status. Over it, nothing is kept.
	MaxEncodedSize = 256 * 1024
	// StoredStateHeader is set by APIM on a write's answer that holds the object as stored, read back like a GET.
	StoredStateHeader = "X-Gravitee-Stored-State"
)

// StoredState returns answer when header says it holds the stored state, nil otherwise. An APIM without that header
// answers the request back: kept, it would not hold APIM's rewrites, and every value APIM rewrote would read as drift.
func StoredState(header http.Header, answer []byte) []byte {
	if header.Get(StoredStateHeader) != "true" {
		return nil
	}
	return answer
}

// Encode returns the payload to store for an answer of APIM, kept as received: decoded like a fresh answer, it
// compares with what APIM holds now exactly as that answer would.
func Encode(answer []byte) (string, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return "", err
	}
	if _, err = zw.Write(answer); err != nil {
		return "", err
	}
	if err = zw.Close(); err != nil {
		return "", err
	}
	return Version + ":" + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// Decode reads a payload Encode returned into an SDK type.
func Decode(payload string, into any) error {
	encoded, ok := strings.CutPrefix(payload, Version+":")
	if !ok {
		return fmt.Errorf("unable to decode the stored payload: not of version %s", Version)
	}
	compressed, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return fmt.Errorf("unable to decode the stored payload: %w", err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return fmt.Errorf("unable to decompress the stored payload: %w", err)
	}
	defer zr.Close()
	raw, err := io.ReadAll(zr)
	if err != nil {
		return fmt.Errorf("unable to decompress the stored payload: %w", err)
	}
	if err = json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("unable to read the stored payload: %w", err)
	}
	return nil
}

// IsCurrentVersion tells whether a stored payload comes from this version of Encode.
func IsCurrentVersion(payload string) bool {
	return strings.HasPrefix(payload, Version+":")
}
