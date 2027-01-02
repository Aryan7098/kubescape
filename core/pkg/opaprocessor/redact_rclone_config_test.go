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
