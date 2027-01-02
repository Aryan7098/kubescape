package attestation

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyFileErrors(t *testing.T) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(private)
	require.NoError(t, err)
	key := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})

	_, err = NewVerifierFromPEM(key)
	assert.ErrorContains(t, err, "found a PRIVATE KEY block")

	_, err = NewSignerFromPEM(append([]byte("\xef\xbb\xbf"), key...))
	assert.NoError(t, err)

	_, err = NewSignerFromPEM([]byte("not a key"))
	assert.ErrorContains(t, err, "no PEM block found")
}
