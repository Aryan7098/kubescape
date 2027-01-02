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

func TestRedactArg_EtcdctlUserAddReview(t *testing.T) {
	for _, in := range []string{
		"docker run --entrypoint=etcdctl etcd:v3 user add me:" + fake,
		"etcdctl --endpoints http://localhost:2379 user add me:" + fake,
		"etcdctl user --endpoints http://h:2379 add me:" + fake,
		"etcdctl user add --endpoints http://h:2379 me:" + fake,
	} {
		assert.NotContains(t, redactArg(in), fake, in)
	}
}
