package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_PipedPasswords(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"echo me:" + fake + " | chpasswd", "echo XXXXXX | chpasswd"},
		{"echo " + fake + " | sudo -S ls", "echo XXXXXX | sudo -S ls"},
		{"echo " + fake + " | docker login -u me --password-stdin", "echo XXXXXX | docker login -u me --password-stdin"},
		{"smbpasswd -s me <<< " + fake, "smbpasswd -s me <<< XXXXXX"},
		{"echo \"$PASSWORD\" | docker login -u me --password-stdin", "echo \"$PASSWORD\" | docker login -u me --password-stdin"},
		{"echo hello | grep h", "echo hello | grep h"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}
