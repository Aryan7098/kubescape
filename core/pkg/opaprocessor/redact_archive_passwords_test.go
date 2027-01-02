package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_ArchivePasswords(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"zip -P " + fake + " a.zip f", "zip -P XXXXXX a.zip f"},
		{"zip -rP " + fake + " a.zip d", "zip -rP XXXXXX a.zip d"},
		{"unzip -P " + fake + " a.zip", "unzip -P XXXXXX a.zip"},
		{"7z a -p" + fake + " a.7z f", "7z a -pXXXXXX a.7z f"},
		{"zip -r a.zip d", "zip -r a.zip d"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}
