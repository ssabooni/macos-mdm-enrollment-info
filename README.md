# MacOS MDM Enrollment Info (`macos-mdm`)

A command-line tool for macOS to retrieve detailed MDM (Mobile Device Management) enrollment status and list installed configuration profiles.

## Overview

Basically it's just a PoC for getting MDM info from `/usr/bin/profiles` command on MacOS devices.

## Installation

### Prerequisites

- [Go](https://golang.org/doc/install) (version 1.22 or newer)
- [Mage](https://magefile.org/)

You can install Mage using Go:
```shell
go install github.com/magefile/mage
```

### Building

To build the `macos-mdm` binary, run the `mage` command from the root of the project directory. This will compile the tool for macOS (`darwin`) and place the executable in the `build/` directory.

```shell
mage
```
This is equivalent to running `mage build`.

## Usage

The compiled binary will be located at `./build/macos-mdm`.

### Get MDM Enrollment Info

To get the device's MDM enrollment information, use the `info` subcommand.

**Command:**
```shell
./build/macos-mdm info
```

**Sample Output:**
```json
{
  "enrolled": true,
  "server_url": "https://mdm.example.com/server",
  "checkin_url": "https://mdm.example.com/checkin",
  "access_rights": 8191,
  "install_date": "2023-10-05 10:00:00 +0000",
  "payload_identifier": "com.example.mdm",
  "topic": "com.apple.mgmt.External.12345678-abcd-1234-abcd-1234567890ab",
  "sign_message": true,
  "identity_certificate_uuid": "A1B2C3D4-E5F6-G7H8-I9J0-K1L2M3N4O5P6",
  "has_scep_payload": true,
  "installed_from_dep": true,
  "user_approved": true,
  "dep_capable": true
}
```

### List Installed Profiles

To get a list of all installed computer-level configuration profiles, use the `profiles` subcommand.

**Command:**
```shell
./build/macos-mdm profiles
```

**Sample Output:**
```json
[
  {
    "uuid": "C3D4E5F6-G7H8-I9J0-K1L2-M3N4O5P6Q7R8",
    "identifier": "com.example.mdm",
    "type": "Configuration",
    "display_name": "MDM Enrollment",
    "description": "MDM Enrollment Profile",
    "install_date": "2023-10-05 10:00:00 +0000",
    "verification_state": "verified",
    "organization": "Example Corp",
    "removal_disallowed": true,
    "content": [
      {
        "AccessRights": 8191,
        "CheckInURL": "https://mdm.example.com/checkin",
        "CheckOutWhenRemoved": true,
        "IdentityCertificateUUID": "A1B2C3D4-E5F6-G7H8-I9J0-K1L2M3N4O5P6",
        "PayloadDescription": "Configures Mobile Device Management",
        "PayloadDisplayName": "Mobile Device Management",
        "PayloadIdentifier": "com.example.mdm.payload",
        "PayloadType": "com.apple.mdm",
        "PayloadUUID": "B2C3D4E5-F6G7-H8I9-J0K1-L2M3N4O5P6Q7",
        "ServerURL": "https://mdm.example.com/server",
        "SignMessage": true,
        "Topic": "com.apple.mgmt.External.12345678-abcd-1234-abcd-1234567890ab"
      }
    ]
  },
  {
    "uuid": "E5F6G7H8-I9J0-K1L2-M3N4-O5P6Q7R8S9T0",
    "identifier": "com.example.customsettings",
    "type": "Configuration",
    "display_name": "Custom Settings",
    "description": "A custom settings profile.",
    "install_date": "2023-09-20 14:30:00 +0000",
    "verification_state": "unverified",
    "organization": "Example Corp",
    "removal_disallowed": false,
    "content": [
      {
        "PayloadDescription": "Provides custom settings",
        "PayloadDisplayName": "Custom Settings",
        "PayloadIdentifier": "com.example.customsettings.payload",
        "PayloadType": "com.apple.ManagedClient.preferences"
      }
    ]
  }
]
```

## Development

To tidy dependencies:
```shell
go mod tidy
```

To run tests:
```shell
go test ./...
```

To clean the build artifacts:
```shell
mage clean
```



## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
