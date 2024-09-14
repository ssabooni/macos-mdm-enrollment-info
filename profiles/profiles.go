package profiles

import (
	"strings"

	"github.com/micromdm/plist"
	"github.com/pkg/errors"
)

// Profile contains information about an installed MacOS configuration profile.
// This struct defines the expected keys in the top-level dictionary for each profile returned by 'profiles -C'.
type Profile struct {
	// The fields below match the keys you provided.
	UUID        string `plist:"ProfileUUID" json:"uuid"`
	Identifier  string `plist:"ProfileIdentifier" json:"identifier"`
	Type        string `plist:"ProfileType" json:"type"`
	DisplayName string `plist:"ProfileDisplayName" json:"display_name,omitempty"`

	// Common Optional Keys
	Description       string `plist:"ProfileDescription" json:"description,omitempty"`
	InstallDate       string `plist:"ProfileInstallDate" json:"install_date,omitempty"`
	VerificationState string `plist:"ProfileVerificationState" json:"verification_state,omitempty"`
	Organization      string `plist:"ProfileOrganization" json:"organization,omitempty"`

	// ProfileRemovalDisallowed is commonly a boolean in profiles.
	RemovalDisallowed bool `plist:"ProfileRemovalDisallowed" json:"removal_disallowed,omitempty"`

	// ProfileContent is the array containing the actual settings/payloads.
	// We keep this as an array of interface{} because the contents vary wildly
	// between different profile types (VPN, Wi-Fi, Restrictions, etc.).
	ProfileContent []interface{} `plist:"ProfileContent" json:"content,omitempty"`
}

type ProfileList []Profile

// Get retrieves all installed computer-level configuration profiles.
func Get() (ProfileList, error) {
	data, cmdErr := execCommand.GetProfiles()
	if cmdErr != nil {
		return nil, cmdErr
	}

	rawOutput := strings.TrimSpace(string(data))

	var profiles ProfileList
	parseErr := plist.Unmarshal([]byte(rawOutput), &profiles)
	if parseErr != nil {
		return nil, errors.Wrap(parseErr, "unmarshal profiles plist data")
	}

	return profiles, nil
}
