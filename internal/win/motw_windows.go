//go:build windows

package win

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

// MarkFromInternet marks a file as downloaded from the internet, the way browsers do, so
// SmartScreen and Office's Protected View look at it before it runs. It does nothing on file
// systems that cannot store the mark (FAT, exFAT, some network drives).
func MarkFromInternet(path, hostURL, referrer string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return errors.New("not a file: " + path)
	}
	if err := os.WriteFile(path+":Zone.Identifier", []byte(zoneIdentifier(hostURL, referrer)), 0o644); err != nil {
		if !hasStreams(path) {
			return nil
		}
		return err
	}
	// writing the stream counts as changing the file: give it its date back
	_ = os.Chtimes(path, time.Time{}, st.ModTime())
	return nil
}

// hasStreams reports whether the drive of path supports alternate data streams.
func hasStreams(path string) bool {
	root := make([]uint16, windows.MAX_LONG_PATH)
	if windows.GetVolumePathName(u(path), &root[0], uint32(len(root))) != nil {
		return true
	}
	var flags uint32
	if windows.GetVolumeInformation(&root[0], nil, 0, nil, nil, &flags, nil, 0) != nil {
		return true
	}
	return flags&windows.FILE_NAMED_STREAMS != 0
}
