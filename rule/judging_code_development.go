//go:build !commandments_release

package rule

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

// judgingCode is the whole executable: a build that no release made does not know which of its code judges.
func judgingCode() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	file, err := os.Open(executable)
	if err != nil {
		return ""
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return ""
	}

	return hex.EncodeToString(digest.Sum(nil))
}
