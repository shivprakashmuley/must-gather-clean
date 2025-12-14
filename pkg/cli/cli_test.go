package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunFailsOnNegativeAndZeroWorkers(t *testing.T) {
	// this test requires a valid config file to exist, otherwise it will fail earlier.
	cfgFile, err := os.CreateTemp("", "temp-file-*.yaml")
	require.NoError(t, err)
	defer func() {
		_ = os.RemoveAll(cfgFile.Name())
	}()
	_, err = cfgFile.WriteString(`
config:
  obfuscate:
    - type: MAC
`)
	require.NoError(t, err)
	require.NoError(t, cfgFile.Close())

	err = Run(cfgFile.Name(), t.TempDir(), t.TempDir(), false, "", 0)
	assert.Equal(t, fmt.Errorf("invalid number of workers specified %d", 0), err)
	err = Run(cfgFile.Name(), t.TempDir(), t.TempDir(), false, "", -2)
	assert.Equal(t, fmt.Errorf("invalid number of workers specified %d", -2), err)
}

func TestRunFailsOnNotExistingInputPath(t *testing.T) {
	cfgFile, err := os.CreateTemp("", "temp-file-*.yaml")
	require.NoError(t, err)
	defer func() {
		_ = os.RemoveAll(cfgFile.Name())
	}()
	_, err = cfgFile.WriteString(`
config:
  obfuscate:
    - type: MAC
`)
	require.NoError(t, err)
	require.NoError(t, cfgFile.Close())
	err = Run(cfgFile.Name(), "", t.TempDir(), false, "", 1)
	assert.Equal(t, "input folder does not exist: stat : no such file or directory", err.Error())
}

func TestFailConfigReading(t *testing.T) {
	testDir, err := os.MkdirTemp(os.TempDir(), "test-dir-*")
	require.NoError(t, err)
	defer func() {
		_ = os.RemoveAll(testDir)
	}()

	err = Run("some.yaml", testDir, testDir, false, "", 1)
	assert.ErrorContains(t, err, "failed to read config at some.yaml")
}

func TestWaterMarkerNotCreatedOnFail(t *testing.T) {
	testDir, err := os.MkdirTemp(os.TempDir(), "test-dir-*")
	require.NoError(t, err)
	defer func() {
		_ = os.RemoveAll(testDir)
	}()

	err = Run("some.yaml", "", testDir, false, "", 1)
	assert.ErrorContains(t, err, "failed to read config at some.yaml")
	require.NoFileExists(t, filepath.Join(testDir, "watermark.txt"))
}
