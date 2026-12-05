// QCA concurrency isolation B regression tests for util.UnmarshalJsonFromReader.
// Unique work item: qca-concurrent-20261205-B-jsonreader (workitemId=69954, dispatchId=27148).
// These tests only add coverage for the reader lifecycle and parsing contract; production code is unchanged.

package util

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

// qcaConcurrentJSONToken is an alias of the anonymous struct accepted by
// UnmarshalJsonFromReader, so tests can reuse the exact production signature.
type qcaConcurrentJSONToken = struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

var (
	errQCAConcurrentJSONRead  = errors.New("qca-concurrent-20261205-B-jsonreader synthetic read failure")
	errQCAConcurrentJSONClose = errors.New("qca-concurrent-20261205-B-jsonreader synthetic close failure")
)

// qcaConcurrentJSONTrackingReader counts Close calls so each case can assert
// that UnmarshalJsonFromReader closes the body exactly once.
type qcaConcurrentJSONTrackingReader struct {
	reader     io.Reader
	closeCalls atomic.Int32
	closeErr   error
}

func (r *qcaConcurrentJSONTrackingReader) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func (r *qcaConcurrentJSONTrackingReader) Close() error {
	r.closeCalls.Add(1)
	return r.closeErr
}

func (r *qcaConcurrentJSONTrackingReader) closeCount() int32 {
	return r.closeCalls.Load()
}

// qcaConcurrentJSONChunkReader returns at most chunk bytes per Read call to
// simulate a valid body that arrives in several pieces.
type qcaConcurrentJSONChunkReader struct {
	data   []byte
	chunk  int
	offset int
}

func (r *qcaConcurrentJSONChunkReader) Read(p []byte) (int, error) {
	if r.offset >= len(r.data) {
		return 0, io.EOF
	}
	n := r.chunk
	if n > len(p) {
		n = len(p)
	}
	if remaining := len(r.data) - r.offset; n > remaining {
		n = remaining
	}
	copy(p, r.data[r.offset:r.offset+n])
	r.offset += n
	return n, nil
}

// qcaConcurrentJSONFailingReader returns the leading bytes together with a
// synthetic error, emulating a body that fails after a partial read.
type qcaConcurrentJSONFailingReader struct {
	data []byte
	err  error
	done bool
}

func (r *qcaConcurrentJSONFailingReader) Read(p []byte) (int, error) {
	if !r.done {
		r.done = true
		n := copy(p, r.data)
		return n, r.err
	}
	return 0, r.err
}

func qcaConcurrentJSONValidBody() string {
	return `{"access_token":"synthetic-access-token-b","refresh_token":"synthetic-refresh-token-b","expires_in":7200,"token_type":"Bearer"}`
}

func qcaConcurrentJSONNewTrackingReader(body string, closeErr error) *qcaConcurrentJSONTrackingReader {
	return &qcaConcurrentJSONTrackingReader{
		reader:   strings.NewReader(body),
		closeErr: closeErr,
	}
}

func TestQCAConcurrentJSONReaderValidComplete(t *testing.T) {
	body := qcaConcurrentJSONNewTrackingReader(qcaConcurrentJSONValidBody(), nil)
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.NoError(t, err)
	require.Equal(t, "synthetic-access-token-b", token.AccessToken)
	require.Equal(t, "synthetic-refresh-token-b", token.RefreshToken)
	require.Equal(t, int64(7200), token.ExpiresIn)
	require.Equal(t, "Bearer", token.TokenType)
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderUnknownFieldsIgnored(t *testing.T) {
	raw := `{"access_token":"synthetic-access-token-b","refresh_token":"synthetic-refresh-token-b","expires_in":900,"token_type":"Bearer","scope":"synthetic-scope","meta":{"region":"synthetic-region"}}`
	body := qcaConcurrentJSONNewTrackingReader(raw, nil)
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.NoError(t, err)
	require.Equal(t, "synthetic-access-token-b", token.AccessToken)
	require.Equal(t, "synthetic-refresh-token-b", token.RefreshToken)
	require.Equal(t, int64(900), token.ExpiresIn)
	require.Equal(t, "Bearer", token.TokenType)
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderChunkedRead(t *testing.T) {
	body := &qcaConcurrentJSONTrackingReader{
		reader: &qcaConcurrentJSONChunkReader{data: []byte(qcaConcurrentJSONValidBody()), chunk: 3},
	}
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.NoError(t, err)
	require.Equal(t, "synthetic-access-token-b", token.AccessToken)
	require.Equal(t, "synthetic-refresh-token-b", token.RefreshToken)
	require.Equal(t, int64(7200), token.ExpiresIn)
	require.Equal(t, "Bearer", token.TokenType)
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderReadErrorAfterPartialBytes(t *testing.T) {
	body := &qcaConcurrentJSONTrackingReader{
		reader: &qcaConcurrentJSONFailingReader{
			data: []byte(`{"access_token":"synthetic-access-token-b"`),
			err:  errQCAConcurrentJSONRead,
		},
	}
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.Error(t, err)
	require.ErrorIs(t, err, errQCAConcurrentJSONRead, "read error must be returned unchanged")
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderEmptyBody(t *testing.T) {
	body := qcaConcurrentJSONNewTrackingReader("", nil)
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.Error(t, err)
	require.Contains(t, err.Error(), "unexpected end of JSON input")
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderMalformedJSON(t *testing.T) {
	body := qcaConcurrentJSONNewTrackingReader(`{"access_token":"synthetic-access-token-b",}`, nil)
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.Error(t, err)
	var syntaxErr *json.SyntaxError
	require.True(t, errors.As(err, &syntaxErr), "malformed JSON must yield a *json.SyntaxError, got %T: %v", err, err)
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderFieldTypeError(t *testing.T) {
	body := qcaConcurrentJSONNewTrackingReader(`{"access_token":"synthetic-access-token-b","expires_in":"not-a-number"}`, nil)
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.Error(t, err)
	var typeErr *json.UnmarshalTypeError
	require.True(t, errors.As(err, &typeErr), "type mismatch must yield a *json.UnmarshalTypeError, got %T: %v", err, err)
	require.Equal(t, "expires_in", typeErr.Field)
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderCloseErrorDoesNotMaskSuccess(t *testing.T) {
	body := qcaConcurrentJSONNewTrackingReader(qcaConcurrentJSONValidBody(), errQCAConcurrentJSONClose)
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.NoError(t, err, "the deferred Close error must not override a successful parse")
	require.Equal(t, "synthetic-access-token-b", token.AccessToken)
	require.Equal(t, "synthetic-refresh-token-b", token.RefreshToken)
	require.Equal(t, int64(7200), token.ExpiresIn)
	require.Equal(t, "Bearer", token.TokenType)
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}

func TestQCAConcurrentJSONReaderCloseErrorDoesNotMaskReadError(t *testing.T) {
	body := &qcaConcurrentJSONTrackingReader{
		reader: &qcaConcurrentJSONFailingReader{
			data: []byte(`{"access_token":"synthetic-access-token-b"`),
			err:  errQCAConcurrentJSONRead,
		},
		closeErr: errQCAConcurrentJSONClose,
	}
	var token qcaConcurrentJSONToken

	err := UnmarshalJsonFromReader(body, &token)

	require.ErrorIs(t, err, errQCAConcurrentJSONRead, "the read error must be preserved")
	require.NotErrorIs(t, err, errQCAConcurrentJSONClose, "the Close error must not replace the read error")
	require.EqualValues(t, 1, body.closeCount(), "body must be closed exactly once")
}
