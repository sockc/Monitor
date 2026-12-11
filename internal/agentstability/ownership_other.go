//go:build !linux

package agentstability
import "os"
// Windows uses the installer-protected ProgramData directory and inherited
// ACLs. No POSIX permission bits exist; do not infer ACLs from those bits.
func privateOwned(info os.FileInfo)bool{return true}
func syncParent(path string)error{return nil}
