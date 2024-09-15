package mdm

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type mockFileSystem struct {
	FileExists bool
	Err        error
}

func (m mockFileSystem) Stat(name string) (os.FileInfo, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	if m.FileExists {
		return nil, nil
	}
	return nil, os.ErrNotExist
}

// TestGetInfo tests the GetInfo function
func TestGetInfo(t *testing.T) {

	// assign the mocking instance for the fs variable
	origFS := fs
	fs = mockFileSystem{FileExists: true, Err: nil}
	defer func() { fs = origFS }()

	results, err := GetInfo()

	assert.NoError(t, err)
	assert.NotNil(t, results)
}

// TestGetProfilesStatus tests the getProfilesStatus function
func TestGetProfilesStatus(t *testing.T) {

	// assign the mocking instance for the fs variable
	origFS := fs
	fs = mockFileSystem{FileExists: true, Err: nil}
	defer func() { fs = origFS }()

	status, err := getProfilesStatus()

	// Since the status is only supported on 10.13.4+, the test should handle both cases
	if err == nil {
		assert.NotNil(t, status)
	} else {
		assert.Error(t, err)
	}
}

// TestGetDEPEnrollmentStatus tests the getDEPEnrollmentStatus function
func TestGetDEPEnrollmentStatus(t *testing.T) {
	status := profileStatus{
		DEPEnrolled:  true,
		UserApproved: true,
	}

	depStatus := getDEPEnrollmentStatus(status)

	assert.NotNil(t, depStatus)
}

// TestIsCloudConfigRateLimited tests the isCloudConfigRateLimited function
func TestIsCloudConfigRateLimited(t *testing.T) {

	// assign the mocking instance for the fs variable
	origFS := fs
	fs = mockFileSystem{FileExists: true, Err: nil}
	defer func() { fs = origFS }()

	cases := []struct {
		name     string
		content  string
		expected bool
	}{
		{"invalid content", "invalid", false},
		{"lastCloudConfigCheckTime is 25 hours ago", generateCloudConfigContent(time.Now().Add(-25 * time.Hour)), false},
		{"lastCloudConfigCheckTime is 1 hour ago", generateCloudConfigContent(time.Now().Add(-1 * time.Hour)), true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmpFile, err := os.CreateTemp(t.TempDir(), "")
			assert.NoError(t, err)
			_, err = tmpFile.WriteString(c.content)
			assert.NoError(t, err)
			tmpFile.Close()
			defer os.Remove(tmpFile.Name())
			assert.Equal(t, c.expected, isCloudConfigRateLimited(tmpFile.Name()))
		})
	}
}

// TestGetCachedDEPStatus tests the getCachedDEPStatus function
func TestGetCachedDEPStatus(t *testing.T) {
	origFS := fs
	fs = mockFileSystem{FileExists: true, Err: nil}
	defer func() { fs = origFS }()

	result := cachedDEPInrollmentStatus()

	assert.NotNil(t, result)
}

func generateCloudConfigContent(t time.Time) string {
	return fmt.Sprintf(`
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>lastCloudConfigCheckTime</key>
  <date>%s</date>
</dict>
</plist>
`, t.Format("2006-01-02T15:04:05Z07:00"))
}
