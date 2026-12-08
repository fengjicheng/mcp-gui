package config

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// SecurePath applies a protected DACL granting full control only to SYSTEM and
// the object owner. Windows ignores POSIX mode bits beyond read-only, so 0600
// alone does not protect audit data.
func SecurePath(path string, isDir bool) error {
	sddl := "D:P(A;;FA;;;SY)(A;;FA;;;OW)"
	if isDir {
		sddl = "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;OW)"
	}
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return fmt.Errorf("build security descriptor: %w", err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return fmt.Errorf("read security descriptor DACL: %w", err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, dacl, nil); err != nil {
		return fmt.Errorf("set protected DACL on %s: %w", path, err)
	}
	return nil
}
