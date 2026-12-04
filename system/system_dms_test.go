package system

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadMemoryAvailableBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "meminfo")
	require.NoError(t, os.WriteFile(path, []byte("MemTotal: 32000000 kB\nMemAvailable: 19000000 kB\n"), 0o600))
	assert.Equal(t, uint64(19000000*1024), readMemoryAvailableBytes(path))
}
