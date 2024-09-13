package main

import (
	"os/exec"
	"time"

	"github.com/micromdm/plist"
	"github.com/pkg/errors"
)

// MDMInfo contains information about the MDM enrollment status of a macOS device.
type MDMInfo struct {
	ServerURL               string    `json:"server_url,omitempty"`
	CheckinURL              string    `json:"checkin_url,omitempty"`
	AccessRights            int       `json:"access_rights,omitempty"`
	InstallDate             time.Time `json:"install_date,omitempty"`
	PayloadIdentifier       string    `json:"payload_identifier,omitempty"`
	Topic                   string    `json:"topic,omitempty"`
	SignMessage             bool      `json:"sign_message,omitempty"`
	IdentityCertificateUUID string    `json:"identity_certificate_uuid,omitempty"`
	HasSCEPPayload          bool      `json:"has_scep_payload,omitempty"`
	InstalledFromDEP        bool      `json:"installed_from_dep"`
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

// GetInfo retrieves MDM enrollment information for the device.
func GetInfo() (*MDMInfo, error) {
	info := &MDMInfo{}

	profiles, err := getMDMProfile()
	if err != nil {
		return nil, err
	}

	var enrollProfileItems []profileItem
	for _, payload := range profiles.ComputerLevel {
		for _, item := range payload.ProfileItems {
			if item.PayloadContent == nil {
				continue
			}
			if item.PayloadType == "com.apple.mdm" {
				enrollProfile := item.PayloadContent
				enrollProfileItems = payload.ProfileItems

				info.ServerURL = enrollProfile.ServerURL
				info.CheckinURL = enrollProfile.CheckInURL
				info.AccessRights = enrollProfile.AccessRights
				if installDate, err := time.Parse("2006-01-02 15:04:05 -0700", payload.ProfileInstallDate); err == nil {
					info.InstallDate = installDate
				}
				info.PayloadIdentifier = payload.ProfileIdentifier
				info.SignMessage = enrollProfile.SignMessage
				info.Topic = enrollProfile.Topic
				info.IdentityCertificateUUID = enrollProfile.IdentityCertificateUUID
				break
			}
		}
	}

	for _, item := range enrollProfileItems {
		if item.PayloadType == "com.apple.security.scep" {
			info.HasSCEPPayload = true
			break
		}
	}

	return info, nil
}

func getMDMProfile() (*profilesInfo, error) {
	cmd := exec.Command("/usr/bin/profiles", "-L", "-o", "stdout-xml")
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.Wrap(err, "calling /usr/bin/profiles to get MDM profile payload")
	}

	var profiles profilesInfo
	if err := plist.Unmarshal(out, &profiles); err != nil {
		return nil, errors.Wrap(err, "unmarshal profiles output")
	}

	return &profiles, nil
}
