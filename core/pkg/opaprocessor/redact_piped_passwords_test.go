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

func TestRedactArg_PipedPasswordsReview(t *testing.T) {
	for _, in := range []string{
		"echo \"a\\\"" + fake + "\" | chpasswd",
		"(echo " + fake + "; echo " + fake + ") | smbpasswd -s -a me",
		"{ echo " + fake + "; echo " + fake + "; } | smbpasswd -s me",
		"echo root:" + fake + " | /usr/sbin/chpasswd",
		"echo root:" + fake + " | sudo /usr/sbin/chpasswd",
		"(echo " + fake + ") | chpasswd; echo 'open -u me,other" + fake + " ftp://host' | lftp",
		"bash -c 'smbpasswd -s me <<< " + fake + "'",
		"echo " + fake + " | sudo -u root -S ls",
		"sudo -u root -S ls <<< " + fake,
		"smbpasswd -s me <<< \"$PASSWORD\"" + fake,
		"smbpasswd -s me <<< \"prefix\"" + fake,
	} {
		assert.NotContains(t, redactArg(in), fake, in)
	}
}
