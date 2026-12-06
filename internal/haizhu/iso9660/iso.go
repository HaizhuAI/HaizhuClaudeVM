package iso9660

import (
	"bytes"
	"encoding/binary"
	"os"
	"sort"
	"strings"
	"time"
)

const sectorSize = 2048

// FileEntry represents a flat file placed in the root directory of an ISO9660 image
// (used for Linux cloud-init NoCloud "cidata" and Windows Setup "OEMDRV" Autounattend.xml).
type FileEntry struct {
	Name    string // e.g. "user-data", "meta-data", "network-config", "Autounattend.xml"
	Content []byte
}

// WriteISO creates a standards-compliant ISO9660 + Rock Ridge (NM) image containing files in its root directory.
// Rock Ridge NM records preserve exact lowercase/mixed-case filenames such as "user-data" and "Autounattend.xml"
// on both Linux cloud-init and Windows WinPE Setup.
func WriteISO(outputPath string, volumeID string, files []FileEntry) error {
	img := BuildISO(volumeID, files)
	return os.WriteFile(outputPath, img, 0o600)
}

// BuildISO returns the raw bytes of an ISO9660 + Rock Ridge image.
func BuildISO(volumeID string, files []FileEntry) []byte {
	copied := make([]FileEntry, len(files))
	copy(copied, files)
	sort.Slice(copied, func(i, j int) bool {
		return strings.ToUpper(copied[i].Name) < strings.ToUpper(copied[j].Name)
	})

	// Layout:
	// Sectors 0..15: System Area (zeroes)
	// Sector 16: Primary Volume Descriptor (PVD)
	// Sector 17: Volume Descriptor Set Terminator (VDST)
	// Sector 18: Path Table (L-Table, little-endian)
	// Sector 19: Path Table (M-Table, big-endian)
	// Sector 20..20+dirSectors-1: Root Directory
	// Following sectors: file extents

	type placedFile struct {
		FileEntry
		isoID   string
		sector  uint32
		size    uint32
		sectors uint32
	}

	placed := make([]placedFile, len(copied))
	usedISO := map[string]int{}
	for i, f := range copied {
		id := makeISOFileIdentifier(f.Name, usedISO)
		sz := uint32(len(f.Content))
		secs := (sz + sectorSize - 1) / sectorSize
		if secs == 0 {
			secs = 1
		}
		placed[i] = placedFile{
			FileEntry: f,
			isoID:     id,
			size:      sz,
			sectors:   secs,
		}
	}

	const rootDirSector = uint32(20)
	now := time.Now().UTC()

	// Pre-calculate root directory size (typically 1 sector)
	buildDir := func(rootSector, rootLen uint32, items []placedFile) []byte {
		var dir bytes.Buffer
		writeRecord := func(rec []byte) {
			rem := sectorSize - (dir.Len() % sectorSize)
			if len(rec) > rem {
				dir.Write(make([]byte, rem))
			}
			dir.Write(rec)
		}
		// "." and ".." entries; "." carries SUSP SP entry enabling Rock Ridge
		spSU := []byte{'S', 'P', 7, 1, 0xbe, 0xef, 0}
		erSU := buildRR_ER()
		dotRec := buildDirRecord("\x00", rootSector, rootLen, 0x02, now, append(spSU, erSU...))
		dotDotRec := buildDirRecord("\x01", rootSector, rootLen, 0x02, now, nil)
		writeRecord(dotRec)
		writeRecord(dotDotRec)

		for _, pf := range items {
			nm := buildRR_NM(pf.Name)
			px := buildRR_PX(0o100644)
			rec := buildDirRecord(pf.isoID, pf.sector, pf.size, 0x00, now, append(px, nm...))
			writeRecord(rec)
		}
		if mod := dir.Len() % sectorSize; mod != 0 {
			dir.Write(make([]byte, sectorSize-mod))
		}
		return dir.Bytes()
	}

	dummyDir := buildDir(rootDirSector, sectorSize, placed)
	dirSectors := uint32(len(dummyDir) / sectorSize)
	if dirSectors == 0 {
		dirSectors = 1
	}
	dirByteLen := dirSectors * sectorSize

	nextSector := rootDirSector + dirSectors
	for i := range placed {
		placed[i].sector = nextSector
		nextSector += placed[i].sectors
	}
	rootDirBytes := buildDir(rootDirSector, dirByteLen, placed)
	totalSectors := nextSector

	out := make([]byte, totalSectors*sectorSize)

	// Sector 16: Primary Volume Descriptor
	pvd := out[16*sectorSize : 17*sectorSize]
	pvd[0] = 1 // Type: Primary Volume Descriptor
	copy(pvd[1:6], "CD001")
	pvd[6] = 1 // Version
	writeStrA(pvd[8:40], "LINUX")
	writeStrD(pvd[40:72], volumeID)
	putBoth32(pvd[80:88], totalSectors)
	putBoth16(pvd[120:124], 1) // Volume Set Size
	putBoth16(pvd[124:128], 1) // Volume Sequence Number
	putBoth16(pvd[128:132], sectorSize)
	putBoth32(pvd[132:140], 10)                       // Path Table Size (1 root entry = 10 bytes)
	binary.LittleEndian.PutUint32(pvd[140:144], 18)   // L Path Table sector
	binary.BigEndian.PutUint32(pvd[148:152], 19)      // M Path Table sector
	rootRecPVD := buildDirRecord("\x00", rootDirSector, dirByteLen, 0x02, now, nil)
	copy(pvd[156:190], rootRecPVD[:34])
	writeStrD(pvd[190:318], "")
	writeStrA(pvd[318:446], "HAIZHU CLAUDE VM")
	writeStrA(pvd[574:702], "HAIZHU CLAUDE VM ISO9660")
	writeDecDateTime(pvd[813:830], now)
	writeDecDateTime(pvd[830:847], now)
	writeZeroDateTime(pvd[847:864])
	writeDecDateTime(pvd[864:881], now)
	pvd[881] = 1 // File Structure Version

	// Sector 17: Volume Descriptor Set Terminator
	vdst := out[17*sectorSize : 18*sectorSize]
	vdst[0] = 255
	copy(vdst[1:6], "CD001")
	vdst[6] = 1

	// Sector 18: L-Path Table
	lpt := out[18*sectorSize : 19*sectorSize]
	lpt[0] = 1 // len of root id
	lpt[1] = 0 // ext attr len
	binary.LittleEndian.PutUint32(lpt[2:6], rootDirSector)
	binary.LittleEndian.PutUint16(lpt[6:8], 1)

	// Sector 19: M-Path Table
	mpt := out[19*sectorSize : 20*sectorSize]
	mpt[0] = 1
	mpt[1] = 0
	binary.BigEndian.PutUint32(mpt[2:6], rootDirSector)
	binary.BigEndian.PutUint16(mpt[6:8], 1)

	// Root directory sectors
	copy(out[rootDirSector*sectorSize:], rootDirBytes)

	// File data extents
	for _, pf := range placed {
		copy(out[pf.sector*sectorSize:], pf.Content)
	}

	return out
}

func buildDirRecord(id string, extent, dataLen uint32, flags byte, t time.Time, su []byte) []byte {
	idLen := len(id)
	pad := 0
	if idLen%2 == 0 {
		pad = 1
	}
	recLen := 33 + idLen + pad + len(su)
	if recLen%2 != 0 {
		recLen++
	}
	b := make([]byte, recLen)
	b[0] = byte(recLen)
	b[1] = 0
	putBoth32(b[2:10], extent)
	putBoth32(b[10:18], dataLen)
	b[18] = byte(t.Year() - 1900)
	b[19] = byte(t.Month())
	b[20] = byte(t.Day())
	b[21] = byte(t.Hour())
	b[22] = byte(t.Minute())
	b[23] = byte(t.Second())
	b[24] = 0 // GMT offset
	b[25] = flags
	b[26] = 0
	b[27] = 0
	putBoth16(b[28:32], 1) // Volume sequence number
	b[32] = byte(idLen)
	copy(b[33:33+idLen], id)
	copy(b[33+idLen+pad:], su)
	return b
}

func buildRR_NM(name string) []byte {
	nb := []byte(name)
	b := make([]byte, 5+len(nb))
	b[0] = 'N'
	b[1] = 'M'
	b[2] = byte(len(b))
	b[3] = 1
	b[4] = 0 // flags = exact name
	copy(b[5:], nb)
	return b
}

func buildRR_PX(mode uint32) []byte {
	b := make([]byte, 36)
	b[0] = 'P'
	b[1] = 'X'
	b[2] = 36
	b[3] = 1
	putBoth32(b[4:12], mode)
	putBoth32(b[12:20], 1) // nlink
	putBoth32(b[20:28], 0) // uid
	putBoth32(b[28:36], 0) // gid
	return b
}

func buildRR_ER() []byte {
	id := "RRIP_1991A"
	desc := "THE ROCK RIDGE INTERCHANGE PROTOCOL PROVIDES SUPPORT FOR POSIX FILE SYSTEM SEMANTICS"
	src := "PLEASE CONTACT DISC PUBLISHER FOR SPECIFICATION SOURCE"
	total := 8 + len(id) + len(desc) + len(src)
	b := make([]byte, total)
	b[0] = 'E'
	b[1] = 'R'
	b[2] = byte(total)
	b[3] = 1
	b[4] = byte(len(id))
	b[5] = byte(len(desc))
	b[6] = byte(len(src))
	b[7] = 1
	off := 8
	copy(b[off:], id)
	off += len(id)
	copy(b[off:], desc)
	off += len(desc)
	copy(b[off:], src)
	return b
}

func makeISOFileIdentifier(name string, used map[string]int) string {
	up := strings.ToUpper(name)
	var base, ext string
	if dot := strings.LastIndexByte(up, '.'); dot >= 0 {
		base, ext = sanitizeDChars(up[:dot]), sanitizeDChars(up[dot+1:])
	} else {
		base = sanitizeDChars(up)
	}
	if base == "" {
		base = "FILE"
	}
	if len(base) > 16 {
		base = base[:16]
	}
	if len(ext) > 8 {
		ext = ext[:8]
	}
	cand := base
	if ext != "" {
		cand = base + "." + ext
	} else {
		cand = base + "."
	}
	if c := used[cand]; c > 0 {
		cand = base[:minInt(len(base), 12)] + "_" + string(rune('0'+c)) + "." + ext
	}
	used[cand]++
	return cand + ";1"
}

func sanitizeDChars(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func putBoth16(b []byte, v uint16) {
	binary.LittleEndian.PutUint16(b[0:2], v)
	binary.BigEndian.PutUint16(b[2:4], v)
}

func putBoth32(b []byte, v uint32) {
	binary.LittleEndian.PutUint32(b[0:4], v)
	binary.BigEndian.PutUint32(b[4:8], v)
}

func writeStrA(dst []byte, s string) {
	for i := range dst {
		dst[i] = ' '
	}
	copy(dst, strings.ToUpper(s))
}

func writeStrD(dst []byte, s string) {
	for i := range dst {
		dst[i] = ' '
	}
	copy(dst, sanitizeDChars(strings.ToUpper(s)))
}

func writeDecDateTime(dst []byte, t time.Time) {
	s := t.Format("20060102150405") + "00"
	copy(dst[:16], s)
	dst[16] = 0
}

func writeZeroDateTime(dst []byte) {
	copy(dst[:16], "0000000000000000")
	dst[16] = 0
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
