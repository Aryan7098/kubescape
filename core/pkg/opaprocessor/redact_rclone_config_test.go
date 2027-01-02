package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_RcloneConfig(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"rclone config create r s3 secret_access_key " + fake, "rclone config create r s3 secret_access_key XXXXXX"},
		{"rclone config create r sftp user me pass " + fake, "rclone config create r sftp user me pass XXXXXX"},
		{"rclone copy a r:b", "rclone copy a r:b"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}

func TestRedactArg_RcloneConfigReview(t *testing.T) {
	for _, in := range []string{
		"rclone config create r b2 account a key " + fake,
		"rclone config create r azureblob sas_url " + fake,
		"rclone config create r sftp key_pem " + fake,
	} {
		assert.NotContains(t, redactArg(in), fake, in)
	}
}
