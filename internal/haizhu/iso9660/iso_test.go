package iso9660

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteISOProducesValidPVDAndFiles(t *testing.T) {
	out := filepath.Join(t.TempDir(), "cidata.iso")
	err := WriteISO(out, "cidata", []FileEntry{
		{Name: "user-data", Content: []byte("#cloud-config\nhostname: claude-jp\n")},
		{Name: "meta-data", Content: []byte("instance-id: box-1\n")},
	})
	if err != nil {
		t.Fatalf("WriteISO failed: %v", err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(raw) < 22*2048 {
		t.Fatalf("ISO too small: %d bytes", len(raw))
	}
	// Primary Volume Descriptor starts at sector 16 (32768) with type=1 and "CD001"
	pvd := raw[16*2048 : 17*2048]
	if pvd[0] != 1 || string(pvd[1:6]) != "CD001" {
		t.Fatalf("invalid PVD signature: %x %q", pvd[0], string(pvd[1:6]))
	}
	if !bytes.Contains(raw, []byte("user-data")) || !bytes.Contains(raw, []byte("hostname: claude-jp")) {
		t.Fatal("ISO missing Rock Ridge filename or file payload")
	}
}
