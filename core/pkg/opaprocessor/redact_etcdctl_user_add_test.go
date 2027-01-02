package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_EtcdctlUserAdd(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"etcdctl user add me:" + fake, "etcdctl user add me:XXXXXX"},
		{"env ETCDCTL_USER=me:" + fake + " etcdctl get k", "env ETCDCTL_USER=me:XXXXXX etcdctl get k"},
		{"etcdctl user add me", "etcdctl user add me"},
		{"etcdctl get /a:b", "etcdctl get /a:b"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}
