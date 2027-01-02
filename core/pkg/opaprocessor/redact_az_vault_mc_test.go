package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_AzVaultMc(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"az login -u me@x.com -p " + fake, "az login -u me@x.com -p XXXXXX"},
		{"vault login " + fake, "vault login XXXXXX"},
		{"mc alias set s3 http://h:9000 minio " + fake, "mc alias set s3 http://h:9000 minio XXXXXX"},
		{"vault login -method=oidc", "vault login -method=oidc"},
		{"mc ls s3/b", "mc ls s3/b"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}
