package rs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"

	"github.com/ipsusila/ese"
	"github.com/ipsusila/pola"
)

var _ ese.Script = (*remoteScript)(nil)

// remoteScript load script through http/https
type remoteScript struct {
	ctx         context.Context
	method      string
	uri         string
	hdr         http.Header
	username    string
	password    string
	reqBody     io.Reader
	successCode int
}

// option specify options for NewRemoteScript
type option func(rs *remoteScript)

// NewRemoteScript create remote script for given uri and options
func NewRemoteScript(uri string, opts ...option) ese.Script {
	rs := remoteScript{
		uri:         uri,
		successCode: http.StatusOK,
		method:      http.MethodGet,
		ctx:         context.Background(),
		hdr:         make(http.Header),
		reqBody:     nil,
	}
	for _, op := range opts {
		op(&rs)
	}

	return &rs
}

// WithContext for given script
func WithContext(ctx context.Context) option {
	return func(rs *remoteScript) {
		rs.ctx = ctx
	}
}

// WithMethod define method to be used for accessing script
// Default is "GET"
func WithMethod(method string) option {
	return func(rs *remoteScript) {
		rs.method = method
	}
}

// WithResponseSuccessCode give
func WithResponseSuccessCode(code int) option {
	return func(rs *remoteScript) {
		rs.successCode = code
	}
}

// WithBasicAuth set user/password for authenticatio
func WithBasicAuth(username, password string) option {
	return func(rs *remoteScript) {
		rs.username = username
		rs.password = password
	}
}

// WithHttpHeader set new header for the HTTP request
func WithHttpHeader(key, value string) option {
	return func(rs *remoteScript) {
		rs.hdr.Set(key, value)
	}
}

// WithRequestBodyReader specify where to read data for the request
func WithRequestBodyReader(r io.Reader) option {
	return func(rs *remoteScript) {
		rs.reqBody = r
	}
}

// WithRequestBody specify data for this request
func WithRequestBody(data []byte) option {
	return func(rs *remoteScript) {
		rs.reqBody = bytes.NewReader(data)
	}
}

func (r *remoteScript) Source() (string, error) {
	method := r.method
	if method == "" {
		method = http.MethodGet
	}
	ctx := r.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	// create request
	req, err := http.NewRequestWithContext(ctx, method, r.uri, r.reqBody)
	if err != nil {
		return "", err
	}
	// setup header for this request
	for key := range r.hdr {
		req.Header.Set(key, r.hdr.Get(key))
	}
	// setup basic auth if specified
	if r.username != "" {
		req.SetBasicAuth(r.username, r.password)
	}

	// perform reqest
	cli := http.Client{}
	resp, err := cli.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNoContent:
		return "", fmt.Errorf("not exist/got empty response %w", ese.ErrEmptyScript)
	case r.successCode:
		src, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		return ese.ByteScript(src).Source()
	default:
		msg, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		} else if len(msg) == 0 {
			return "", fmt.Errorf("unexpected response code %d, %w", resp.StatusCode, ese.ErrEmptyScript)
		}
		return "", errors.New(string(msg))
	}
}
func (r *remoteScript) Name() string {
	return r.uri
}
func (r *remoteScript) Location() (fs.FS, error) {
	return pola.CurrentDirFS()
}
