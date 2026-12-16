package postgres

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatabaseURL(t *testing.T) {
	cases := []struct {
		name     string
		connURL  string
		database string
		expected string
	}{
		{
			name:     "ReplacesDatabase",
			connURL:  "postgres://user:pass@localhost:5432/postgres?sslmode=disable",
			database: "test_db",
			expected: "postgres://user:pass@localhost:5432/test_db?sslmode=disable",
		},
		{
			name:     "KeepsCredentialsEscaped",
			connURL:  "postgres://user:p%40ss%2Fw%3Ard%231%25@localhost:5432/postgres?sslmode=disable",
			database: "test_db",
			expected: "postgres://user:p%40ss%2Fw%3Ard%231%25@localhost:5432/test_db?sslmode=disable",
		},
		{
			name:     "EscapesDatabase",
			connURL:  "postgres://user:pass@localhost:5432/postgres?sslmode=disable",
			database: "what?#db",
			expected: "postgres://user:pass@localhost:5432/what%3F%23db?sslmode=disable",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			connURL, err := url.Parse(tc.connURL)
			require.NoError(t, err)

			actual, err := url.Parse(databaseURL(connURL, tc.database))
			require.NoError(t, err)

			expected, err := url.Parse(tc.expected)
			require.NoError(t, err)

			assert.Equal(t, expected.User, actual.User)
			assert.Equal(t, expected.Host, actual.Host)
			assert.Equal(t, "/"+tc.database, actual.Path)
			assert.Equal(t, expected.RawQuery, actual.RawQuery)
			assert.Equal(t, "/postgres", connURL.Path)
		})
	}
}
