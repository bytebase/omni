package driver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/driver"
)

var staticSigV4Credentials = credentials.NewStaticCredentialsProvider("AKIAEXAMPLE", "secret-key", "session-token")

type trackingBody struct {
	io.Reader
	closed bool
}

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}

func TestOpenSignsWithSigV4(t *testing.T) {
	var authorization string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	d, err := Open(context.Background(), driver.Config{
		Host: server.URL,
		TLS:  func(string) (*tls.Config, error) { return &tls.Config{RootCAs: roots}, nil },
	}, Options{OpenSearch: true, SigV4: &SigV4{Region: "us-west-2", Credentials: staticSigV4Credentials}})
	require.NoError(t, err)
	defer d.Close()
	require.NoError(t, d.Ping(context.Background()))
	require.True(t, strings.HasPrefix(authorization, "AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE/"), authorization)
	require.Contains(t, authorization, "/us-west-2/es/aws4_request")

	for _, tc := range []struct {
		name  string
		opts  Options
		error string
	}{
		{"no region", Options{SigV4: &SigV4{Credentials: staticSigV4Credentials}}, "region is required for AWS IAM authentication"},
		{"no credentials", Options{SigV4: &SigV4{Region: "us-west-2"}}, "AWS credentials provider is not configured"},
		{"a transport too", Options{SigV4: &SigV4{Region: "us-west-2", Credentials: staticSigV4Credentials}, Transport: http.DefaultTransport}, "Options.Transport and Options.SigV4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Open(context.Background(), driver.Config{Host: "search.example.com"}, tc.opts)
			require.ErrorContains(t, err, tc.error)
		})
	}

	_, err = Open(context.Background(), driver.Config{Host: "http://search.example.com"}, Options{SigV4: &SigV4{Region: "us-west-2", Credentials: staticSigV4Credentials}})
	require.ErrorContains(t, err, "but TLS is required")
}

func TestSignedTransport(t *testing.T) {
	t.Run("a request without a body signs the empty payload and leaves the caller's request alone", func(t *testing.T) {
		var sent *http.Request
		transport, err := newSignedTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
			sent = req
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}), SigV4{Region: "us-west-2", Credentials: staticSigV4Credentials})
		require.NoError(t, err)

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://search.us-west-2.es.amazonaws.com/_cluster/health", nil)
		require.NoError(t, err)
		req.Header.Set("Accept", "application/json")
		resp, err := transport.RoundTrip(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.NotSame(t, req, sent)
		require.Equal(t, emptyPayloadSHA256, sent.Header.Get("X-Amz-Content-Sha256"))
		require.Equal(t, "session-token", sent.Header.Get("X-Amz-Security-Token"))
		_, err = time.Parse("20060102T150405Z", sent.Header.Get("X-Amz-Date"))
		require.NoError(t, err)
		for _, header := range []string{"Authorization", "X-Amz-Date", "X-Amz-Content-Sha256", "X-Amz-Security-Token"} {
			require.Empty(t, req.Header.Get(header), header)
		}
		require.Equal(t, "application/json", req.Header.Get("Accept"))
	})

	t.Run("a body is signed by its hash and still sent", func(t *testing.T) {
		const payload = `{"query":{"match_all":{}}}`
		sum := sha256.Sum256([]byte(payload))
		wantHash := hex.EncodeToString(sum[:])
		var sent *http.Request
		var sentBody []byte
		transport, err := newSignedTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
			sent = req
			var readErr error
			sentBody, readErr = io.ReadAll(req.Body)
			require.NoError(t, readErr)
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}), SigV4{Region: "eu-central-1", Credentials: staticSigV4Credentials})
		require.NoError(t, err)

		body := &trackingBody{Reader: strings.NewReader(payload)}
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://search.eu-central-1.es.amazonaws.com/books/_search", body)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		resp, err := transport.RoundTrip(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.True(t, body.closed)
		require.Equal(t, payload, string(sentBody))
		require.Equal(t, wantHash, sent.Header.Get("X-Amz-Content-Sha256"))

		// The same request signed at the same moment carries the same signature.
		signedAt, err := time.Parse("20060102T150405Z", sent.Header.Get("X-Amz-Date"))
		require.NoError(t, err)
		expected, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://search.eu-central-1.es.amazonaws.com/books/_search", bytes.NewReader([]byte(payload)))
		require.NoError(t, err)
		expected.Header.Set("Content-Type", "application/json")
		expected.Header.Set("X-Amz-Content-Sha256", wantHash)
		creds, err := staticSigV4Credentials.Retrieve(context.Background())
		require.NoError(t, err)
		require.NoError(t, v4.NewSigner().SignHTTP(context.Background(), creds, expected, wantHash, "es", "eu-central-1", signedAt))
		require.Equal(t, expected.Header.Get("Authorization"), sent.Header.Get("Authorization"))
	})

	t.Run("credentials that cannot be read fail the request and close its body", func(t *testing.T) {
		sent := false
		transport, err := newSignedTransport(roundTripFunc(func(*http.Request) (*http.Response, error) {
			sent = true
			return nil, nil
		}), SigV4{Region: "us-east-1", Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{}, errors.New("sts unavailable")
		})})
		require.NoError(t, err)

		body := &trackingBody{Reader: strings.NewReader("{}")}
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://search.us-east-1.es.amazonaws.com/_search", body)
		require.NoError(t, err)
		resp, err := transport.RoundTrip(req) //nolint:bodyclose // no response is answered
		require.Nil(t, resp)
		require.EqualError(t, err, "sts unavailable")
		require.False(t, sent)
		require.True(t, body.closed)
	})
}
