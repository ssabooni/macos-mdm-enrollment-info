package profiles

import (
	"os/exec"

	"github.com/pkg/errors"
)

// execer is an interface to allow mocking of exec.Command.
type execer interface {
	GetProfiles() ([]byte, error)
}

type osExec struct{}

func (e *osExec) GetProfiles() ([]byte, error) {
	cmd := exec.Command("/usr/bin/profiles", "-C", "-o", "stdout-xml")
	data, cmdErr := cmd.CombinedOutput()
	if cmdErr != nil {
		return nil, errors.Wrap(cmdErr, "calling /usr/bin/profiles to get profile payloads")
	}
	return data, nil
}

var execCommand execer = &osExec{}
