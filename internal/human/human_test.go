package human

import (
	"testing"

	"github.com/maiktv90/carewoche/internal/i18n"
)

func TestBytesUseDecimalAndMemoryBinaryUnits(t *testing.T) {
	cases := []struct {
		got, want string
	}{
		{Bytes(994_700_000_000, i18n.English), "994.7 GB"},
		{Bytes(512, i18n.English), "512 B"},
		{MemoryBytes(64<<30, i18n.English), "64.0 GB"},
		{MemoryBytes(64<<30, i18n.German), "64,0 GB"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
