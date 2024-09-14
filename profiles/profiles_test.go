package profiles

import (
	_ "embed"
	"testing"

	"github.com/micromdm/plist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed test_profiles.plist
var testProfileStdOut []byte

func TestUnmarshalProfileOutput(t *testing.T) {
	t.Parallel()

	var profiles ProfileList
	err := plist.Unmarshal(testProfileStdOut, &profiles)
	require.NoError(t, err, "failed to unmarshal test profile plist")

	require.Len(t, profiles, 2, "expected 2 profiles")

	// Assertions for the first profile (MDM Enrollment)
	p1 := profiles[0]
	assert.Equal(t, "C3D4E5F6-G7H8-I9J0-K1L2-M3N4O5P6Q7R8", p1.UUID)
	assert.Equal(t, "com.example.mdm", p1.Identifier)
	assert.Equal(t, "Configuration", p1.Type)
	assert.Equal(t, "MDM Enrollment", p1.DisplayName)
	assert.Equal(t, "MDM Enrollment Profile", p1.Description)
	assert.Equal(t, "2023-10-05 10:00:00 +0000", p1.InstallDate)
	assert.Equal(t, "verified", p1.VerificationState)
	assert.Equal(t, "Example Corp", p1.Organization)
	assert.True(t, p1.RemovalDisallowed)
	require.Len(t, p1.ProfileContent, 1)

	// Assertions for the second profile (Custom Settings)
	p2 := profiles[1]
	assert.Equal(t, "E5F6G7H8-I9J0-K1L2-M3N4-O5P6Q7R8S9T0", p2.UUID)
	assert.Equal(t, "com.example.customsettings", p2.Identifier)
	assert.False(t, p2.RemovalDisallowed)
}

type testExec struct{}

// Command is the mock implementation that replaces the real exec.Command.
func (e *testExec) GetProfiles() ([]byte, error) {
	return testProfileStdOut, nil
}

func TestGetProfiles(t *testing.T) {
	t.Parallel()

	// Replace the real command execution with our mock.
	// This is a common pattern for testing functions with external dependencies.
	origExec := execCommand
	execCommand = &testExec{}
	defer func() { execCommand = origExec }() // Restore original function after test

	// Call the function we want to test.
	profiles, err := Get()

	// Assert the results.
	require.NoError(t, err)
	require.Len(t, profiles, 2)
	assert.Equal(t, "com.example.mdm", profiles[0].Identifier)
	assert.Equal(t, "com.example.customsettings", profiles[1].Identifier)
}
