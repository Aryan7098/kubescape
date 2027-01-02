package opaprocessor

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedactArg_SqlplusPassword(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"sqlplus scott/" + fake + "@db", "sqlplus scott/XXXXXX@db"},
		{"sqlplus -S -L scott/" + fake + "@db @q.sql", "sqlplus -S -L scott/XXXXXX@db @q.sql"},
		{"sqlplus /nolog", "sqlplus /nolog"},
		{"sqlplus / as sysdba", "sqlplus / as sysdba"},
	} {
		assert.Equal(t, tt.want, redactArg(tt.in), tt.in)
	}
}

func TestRedactArg_SqlplusPasswordReview(t *testing.T) {
	for _, in := range []string{
		"sqlplus -R 2 scott/" + fake + "@db",
		"sqlplus -M 'HTML ON' scott/" + fake + "@db",
		"mysql sqlplus -p" + fake + "/",
		"mysql -h sqlplus -p" + fake + "/cd",
	} {
		assert.NotContains(t, redactArg(in), fake, in)
	}
}
