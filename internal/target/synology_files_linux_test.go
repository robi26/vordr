package target

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/psewar/vordr/internal/protocol"
)

// mountedAlone puts rel in place as a mount of the single file would: the path leads to the file itself, not to its
// name, so it keeps the old file when the device replaces it. An open descriptor does that without a mount, which
// would need root. replace is the device's own copy being replaced by a new file.
func (d *dsmFiles) mountedAlone(rel, content string) (replace func(content string)) {
	d.t.Helper()
	device := filepath.Join(d.t.TempDir(), "file")
	put := func(content string) {
		d.t.Helper()
		if err := os.WriteFile(device+".new", []byte(content), 0o600); err != nil {
			d.t.Fatal(err)
		}
		if err := os.Rename(device+".new", device); err != nil {
			d.t.Fatal(err)
		}
	}
	put(content)
	fh, err := os.Open(device)
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(func() { fh.Close() })
	path := filepath.Join(d.root, filepath.FromSlash(rel))
	if err := os.Remove(path); err != nil {
		d.t.Fatal(err)
	}
	if err := os.Symlink(fmt.Sprintf("/proc/self/fd/%d", fh.Fd()), path); err != nil {
		d.t.Fatal(err)
	}
	return put
}

// A DSM update without a reboot replaces the version file: the old version the mount still shows is not reported.
func TestDSMFilesVersionFileReplaced(t *testing.T) {
	d := newDSMFiles(t)
	replace := d.mountedAlone(dsmVersionFile, testVersion)
	if st, res := d.check(); !res.OK() || st.Installed != "7.2.1-69057 Update 3" {
		t.Fatalf("before the update: %+v %+v", res, st)
	}
	replace(strings.Replace(testVersion, `smallfixnumber="3"`, `smallfixnumber="4"`, 1))
	st, res := d.check()
	if res.Code != protocol.CodeDeviceFormatUnknown || !strings.Contains(res.Detail, dsmVersionFile+": replaced") ||
		st.Installed != "" {
		t.Fatalf("after the update: %+v %+v", res, st)
	}
}

// The update setting is replaced: its old value is not reported, and the rest of the report stays.
func TestDSMFilesUpdateSettingReplaced(t *testing.T) {
	d := newDSMFiles(t)
	replace := d.mountedAlone(dsmUpdateConf, testUpdateConf)
	if st, res := d.check(); !res.OK() || st.Facts[FactDSMAutoUpdateType] != "hotfix-security" {
		t.Fatalf("before the change: %+v %v", res, st.Facts)
	}
	replace(`{"autoupdate_type":"none"}`)
	st, res := d.check()
	if _, there := st.Facts[FactDSMAutoUpdateType]; !res.OK() || there || st.Installed == "" {
		t.Fatalf("after the change: %+v %+v", res, st)
	}
}
