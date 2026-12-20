package sqlite

import (
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/ArionMiles/expensor/backend/pkg/errors"
)

func hasPrivateDatabaseMode(os.FileInfo, os.FileMode) bool {
	// Windows file modes do not describe individual users' access.
	return true
}

func validateDatabaseACL(file *os.File, operation string) error {
	sd, err := windows.GetSecurityInfo(windows.Handle(file.Fd()), windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	runtime.KeepAlive(file)
	if err != nil {
		return filesystemError(operation, "reading Windows database permissions", err)
	}
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return filesystemError(operation, "checking the Windows database user", err)
	}
	currentUser := tokenUser.User.Sid
	owner, _, err := sd.Owner()
	if err != nil {
		return filesystemError(operation, "reading the Windows database owner", err)
	}
	if !trustedDatabaseSID(owner, currentUser) {
		return errors.B.Op(operation).KindPermissionDenied().Text("database path has an unsafe Windows owner").Build()
	}

	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return errors.B.Op(operation).KindPermissionDenied().Text("database path has no restrictive Windows ACL").Err(err).Build()
	}
	for index := uint32(0); index < uint32(dacl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, index, &ace); err != nil {
			return filesystemError(operation, "reading a Windows database access rule", err)
		}
		switch ace.Header.AceType {
		case windows.ACCESS_DENIED_ACE_TYPE:
			continue
		case windows.ACCESS_ALLOWED_ACE_TYPE:
			// SidStart is the first DWORD of the SID embedded in this ACE.
			sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
			if trustedDatabaseSID(sid, currentUser) ||
				(ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 && sid.IsWellKnown(windows.WinCreatorOwnerSid)) {
				continue
			}
		}
		return errors.B.Op(operation).KindPermissionDenied().Text("database path grants unsafe Windows access").Build()
	}
	return nil
}

func trustedDatabaseSID(sid, currentUser *windows.SID) bool {
	return sid != nil && (sid.Equals(currentUser) || sid.IsWellKnown(windows.WinLocalSystemSid) ||
		sid.IsWellKnown(windows.WinBuiltinAdministratorsSid))
}
