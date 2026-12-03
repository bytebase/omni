package driver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"

	"github.com/bytebase/omni/driver"
)

// openSearchService is the service name a managed OpenSearch domain's
// signature names.
const openSearchService = "es"

// emptyPayloadSHA256 is the SHA-256 of an empty body.
const emptyPayloadSHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// signedTransport signs each request with AWS Signature Version 4, which a
// managed OpenSearch domain requires in place of a basic-auth login, before the
// transport under it sends it.
type signedTransport struct {
	base   http.RoundTripper
	signer *v4.Signer
	region string
	keys   func(context.Context) (driver.AccessKey, error)
}

func newSignedTransport(base http.RoundTripper, region string, keys func(context.Context) (driver.AccessKey, error)) (*signedTransport, error) {
	if region == "" {
		return nil, errors.New("region is required for AWS IAM authentication")
	}
	return &signedTransport{base: base, signer: v4.NewSigner(), region: region, keys: keys}, nil
}

// RoundTrip signs a clone of req, leaving the caller's request unchanged.
func (t *signedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	key, err := t.keys(ctx)
	if err != nil {
		closeBody(req.Body)
		return nil, err
	}
	creds := aws.Credentials{AccessKeyID: key.ID, SecretAccessKey: key.Secret, SessionToken: key.SessionToken}
	signed := req.Clone(ctx)
	payloadHash := emptyPayloadSHA256
	if req.Body != nil && req.Body != http.NoBody {
		body, readErr := io.ReadAll(req.Body)
		closeErr := req.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if closeErr != nil {
			return nil, closeErr
		}
		sum := sha256.Sum256(body)
		payloadHash = hex.EncodeToString(sum[:])
		signed.Body = io.NopCloser(bytes.NewReader(body))
		signed.ContentLength = int64(len(body))
	}
	signed.Header.Set("X-Amz-Content-Sha256", payloadHash)
	if err := t.signer.SignHTTP(ctx, creds, signed, payloadHash, openSearchService, t.region, time.Now().UTC()); err != nil {
		return nil, err
	}
	return t.base.RoundTrip(signed)
}

func closeBody(body io.ReadCloser) {
	if body != nil {
		_ = body.Close()
	}
}
