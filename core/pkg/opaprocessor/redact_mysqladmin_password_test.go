package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_MysqladminPassword(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"mysqladmin -u root password " + fake, "mysqladmin -u root password XXXXXX"},
		{"mysqladmin -u root status", "mysqladmin -u root status"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}
