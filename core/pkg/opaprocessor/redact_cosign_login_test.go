package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_CosignLogin(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"cosign login ghcr.io -u me -p " + fake, "cosign login ghcr.io -u me -p XXXXXX"},
		{"cosign verify -key k.pub img", "cosign verify -key k.pub img"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}

func TestRedactArg_CosignLoginReview(t *testing.T) {
	for _, in := range []string{
		"cosign --timeout 5m login ghcr.io -u me -p " + fake,
		"cosign -t 5m login ghcr.io -u me -p " + fake,
		"cosign --output-file out.txt login ghcr.io -u me -p " + fake,
	} {
		assert.NotContains(t, redactArg(in), fake, in)
	}
}
