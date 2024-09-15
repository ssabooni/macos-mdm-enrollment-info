package mdm

import (
	"bytes"
	"io"
	"macos-mdm/profiles"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/micromdm/plist"
	"github.com/pkg/errors"
)

// MDMInfo contains information about the MDM enrollment status of a macOS device.
type MDMInfo struct {
	Enrolled                bool   `json:"enrolled"`
	ServerURL               string `json:"server_url,omitempty"`
	CheckinURL              string `json:"checkin_url,omitempty"`
	AccessRights            int    `json:"access_rights,omitempty"`
	InstallDate             string `json:"install_date,omitempty"`
	PayloadIdentifier       string `json:"payload_identifier,omitempty"`
	Topic                   string `json:"topic,omitempty"`
	SignMessage             bool   `json:"sign_message,omitempty"`
	IdentityCertificateUUID string `json:"identity_certificate_uuid,omitempty"`
	HasSCEPPayload          bool   `json:"has_scep_payload,omitempty"`
	InstalledFromDEP        bool   `json:"installed_from_dep"`
	UserApproved            bool   `json:"user_approved"`
	DEPCapable              bool   `json:"dep_capable"`
}

// profilesInfo represents the plist structure for the output of /usr/bin/profiles -L -o stdout-xml
type profilesInfo struct {
	ComputerLevel []ComputerLevelInfo `plist:"_computerlevel"`
}

// ComputerLevelInfo represents the plist structure for a profile payload.
type ComputerLevelInfo struct {
	ProfileIdentifier  string
	ProfileInstallDate string
	ProfileItems       []profileItem
}

type profileItem struct {
	PayloadContent *payloadContent
	PayloadType    string
}

type payloadContent struct {
	AccessRights            int
	CheckInURL              string
	ServerURL               string
	ServerCapabilities      []string
	Topic                   string
	IdentityCertificateUUID string
	SignMessage             bool
}

type profileStatus struct {
	DEPEnrolled  bool
	UserApproved bool
}

type depCapabilityStatus struct {
	DEPCapable  bool `json:"dep_capable"`
	RateLimited bool `json:"rate_limited"`
}

// cloudConfigTimerInfo represents the plist structure for the cloud config timer check.
type cloudConfigTimerInfo struct {
	LastCloudConfigCheckTime time.Time `plist:"lastCloudConfigCheckTime"`
}

const (
	CLOUD_CONFIG_RECORD_FOUND_FILE     = "/private/var/db/ConfigurationProfiles/Settings/.cloudConfigRecordFound"
	CLOUD_CONFIG_RECORD_NOT_FOUND_FILE = "/private/var/db/ConfigurationProfiles/Settings/.cloudConfigRecordNotFound"
	CLOUD_CONFIG_TIMER_CHECK_FILE      = "/private/var/db/ConfigurationProfiles/Settings/.cloudConfigTimerCheck"
)

// GetInfo retrieves MDM enrollment information for the device.
// There might not be any profiles installed, this function still returns information about the device's MDM enrollment status, including whether it is DEP capable.
func GetInfo() (*MDMInfo, error) {
	info := &MDMInfo{}

	// ignore this error, if profiles can't be read, we are likely not enrolled
	// and will return info.Enrolled = false below
	// let's still try to get the profile status and dep status
	profiles, _ := profiles.Get()

	status, err := getProfilesStatus()
	if err == nil { // only supported on 10.13.4+
		info.InstalledFromDEP = status.DEPEnrolled
		info.UserApproved = status.UserApproved
	}

	depstatus := getDEPEnrollmentStatus(status)
	info.DEPCapable = depstatus.DEPCapable

	if profiles == nil {
		info.Enrolled = false
		return info, nil
	}

	var enrollProfileItems []interface{}
	for _, profile := range profiles {
		for _, item := range profile.ProfileContent {
			if item == nil {
				continue
			}
			payload, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if payload["PayloadType"] == "com.apple.mdm" {
				enrollProfileItems = profile.ProfileContent
				enrollProfile := payload
				info.ServerURL = enrollProfile["ServerURL"].(string)
				info.CheckinURL = enrollProfile["CheckInURL"].(string)
				info.AccessRights = enrollProfile["AccessRights"].(int)
				info.PayloadIdentifier = payload["ProfileIdentifier"].(string)
				info.SignMessage = enrollProfile["SignMessage"].(bool)
				info.Topic = enrollProfile["Topic"].(string)
				info.IdentityCertificateUUID = enrollProfile["IdentityCertificateUUID"].(string)
				info.InstallDate = payload["ProfileInstallDate"].(string)
				info.Enrolled = true
				break
			}
		}
		if info.Enrolled {
			break
		}
	}

	if !info.Enrolled {
		return info, nil
	}

	for _, item := range enrollProfileItems {
		if item == nil {
			continue
		}
		payload, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if payload["PayloadType"] == "com.apple.security.scep" {
			info.HasSCEPPayload = true
			break
		}
	}

	return info, nil
}

func getProfilesStatus() (profileStatus, error) {
	if !FileExists("/usr/bin/profiles") {
		return profileStatus{}, errors.New("mdm: /usr/bin/profiles does not exist")
	}
	cmd := exec.Command("/usr/bin/profiles", "status", "-type", "enrollment")
	out, err := cmd.Output()
	if err != nil {
		return profileStatus{}, errors.Wrap(
			err,
			"calling /usr/bin/profiles to get MDM profile status",
		)
	}
	lines := bytes.Split(out, []byte("\n"))
	depEnrollmentParts := bytes.SplitN(lines[0], []byte(":"), 2)
	if len(depEnrollmentParts) < 2 {
		return profileStatus{}, errors.Errorf(
			"mdm: could not split the DEP Enrollment source %s",
			string(out),
		)
	}
	enrollmentStatusParts := bytes.SplitN(lines[1], []byte(":"), 2)
	if len(enrollmentStatusParts) < 2 {
		return profileStatus{}, errors.Errorf(
			"mdm: could not split the DEP Enrollment status %s",
			string(out),
		)
	}
	return profileStatus{
		DEPEnrolled:  bytes.Contains(depEnrollmentParts[1], []byte("Yes")),
		UserApproved: bytes.Contains(enrollmentStatusParts[1], []byte("Approved")),
	}, nil
}

// Gets the DEP capability status from cloud, or return it from the cache.
func getDEPEnrollmentStatus(status profileStatus) depCapabilityStatus {
	if runtime.GOOS != "darwin" {
		return depCapabilityStatus{}
	}
	// if we are enrolled via dep, we are by definion dep capable
	if status.DEPEnrolled {
		return depCapabilityStatus{DEPCapable: true}
	}
	var depstatus depCapabilityStatus
	hasAlreadyChecked := isCloudConfigRateLimited()
	if !hasAlreadyChecked {
		cmd := exec.Command("/usr/bin/profiles", "show", "-type", "enrollment")
		out, err := cmd.CombinedOutput()
		if err != nil {
			if strings.Contains(string(out), "Request too soon") {
				depCapable := cachedDEPInrollmentStatus()
				depstatus.DEPCapable = depCapable
				return depstatus
			}
			return depstatus
		}

		lines := bytes.Split(out, []byte("\n"))

		if len(lines) > 3 {
			depstatus.DEPCapable = true
		}
	}

	depCapable := cachedDEPInrollmentStatus()
	depstatus.DEPCapable = depCapable

	return depstatus
}

// Due to changes in macOS 12.3, the output of profiles from cloud can only be retrieved once a day.
// this function checks if we have checked the cloud config in the past 24 hours by reading the timer check file.
// If the file does not exist, or cannot be read, we assume we have not checked in the past 24 hours and return false.
func isCloudConfigRateLimited(filePath ...string) bool {
	var file = CLOUD_CONFIG_TIMER_CHECK_FILE
	if len(filePath) > 0 {
		// for testing purposes, allow passing in a different file path
		file = filePath[0]
	}
	if !FileExists(file) {
		return false
	}

	var cloudCfgTimerInfo cloudConfigTimerInfo
	plistFile, err := os.Open(file)
	if err != nil {
		// could not open file
		return false
	}
	defer plistFile.Close()

	byteValue, err := io.ReadAll(plistFile)
	if err != nil {
		// could not read file to bytes
		return false
	}

	err = plist.Unmarshal(byteValue, &cloudCfgTimerInfo)
	if err != nil {
		// could not unmarshal file from bytes to cloudConfigTimerCheck type
		return false
	}

	dayAgo := time.Now().Add(-24 * time.Hour)
	return cloudCfgTimerInfo.LastCloudConfigCheckTime.After(dayAgo)

}

// Will return true if the device appears to be DEP capable based on the on-disk contents, or false if not.
func cachedDEPInrollmentStatus() bool {
	if FileExists(CLOUD_CONFIG_RECORD_NOT_FOUND_FILE) {
		return false
	}

	var cloudConfigRecordFound map[string]interface{}
	plistFile, err := os.Open(CLOUD_CONFIG_RECORD_FOUND_FILE)
	if err != nil {
		// could not open file
		return false
	}

	byteValue, err := io.ReadAll(plistFile)
	if err != nil {
		// could not read file to bytes
		return false
	}

	err = plist.Unmarshal(byteValue, &cloudConfigRecordFound)
	if err != nil {
		// could not unmarshal file from bytes to cloudConfigRecordFound interface
		return false
	}

	// if the CloudConfigFetchError key is present, this isn't a valid serial, else it looks good
	_, ok := cloudConfigRecordFound["CloudConfigFetchError"]
	return !ok
}
