package mergeparts

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePart(t *testing.T, directory, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestScanAndMergeDownloadedParts(t *testing.T) {
	directory := t.TempDir()
	prefix := "2026-07-20_115920_聲音 117.3gpp"
	writePart(t, directory, prefix+".part003of004", "ghi")
	writePart(t, directory, prefix+".part001of004", "abc")
	writePart(t, directory, prefix+".part004of004", "jkl")
	writePart(t, directory, prefix+".part002of004", "def")
	writePart(t, directory, "notes.txt", "unrelated")
	groups, err := ScanPartGroups(directory)
	if err != nil || len(groups) != 1 || groups[0].Problem != nil || groups[0].OutputName != "聲音 117.3gpp" {
		t.Fatalf("scan = %+v, %v", groups, err)
	}
	var done, total int64
	output, hash, err := MergePartGroup(groups[0], filepath.Join(directory, "merged"), func(read, size int64) { done, total = read, size })
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	expected := sha256.Sum256([]byte("abcdefghijkl"))
	if string(content) != "abcdefghijkl" || hash != hex.EncodeToString(expected[:]) || done != 12 || total != 12 {
		t.Fatalf("merged content=%q hash=%s progress=%d/%d", content, hash, done, total)
	}
	if _, _, err := MergePartGroup(groups[0], filepath.Join(directory, "merged"), nil); err == nil {
		t.Fatal("existing merged file was overwritten")
	}
}

func TestScanRejectsIncompleteAndInconsistentGroups(t *testing.T) {
	directory := t.TempDir()
	writePart(t, directory, "recording.3gpp.part001of003", "first")
	writePart(t, directory, "recording.3gpp.part003of003", "third")
	writePart(t, directory, "other.3gpp.part001of002", "first")
	writePart(t, directory, "other.3gpp.part002of003", "wrong total")
	groups, err := ScanPartGroups(directory)
	if err != nil || len(groups) != 2 {
		t.Fatalf("scan = %+v, %v", groups, err)
	}
	if groups[0].Problem == nil || !strings.Contains(groups[0].Problem.Error(), "不一致") {
		t.Fatalf("inconsistent group was accepted: %+v", groups[0])
	}
	if groups[1].Problem == nil || !strings.Contains(groups[1].Problem.Error(), "2") {
		t.Fatalf("missing middle part was accepted: %+v", groups[1])
	}
}

func TestDuplicateOriginalNamesKeepTimestamp(t *testing.T) {
	directory := t.TempDir()
	writePart(t, directory, "2026-07-20_115920_聲音 117.3gpp.part001of001", "a")
	writePart(t, directory, "2026-07-21_115920_聲音 117.3gpp.part001of001", "b")
	groups, err := ScanPartGroups(directory)
	if err != nil || len(groups) != 2 {
		t.Fatalf("scan = %+v, %v", groups, err)
	}
	if groups[0].OutputName != groups[0].Name || groups[1].OutputName != groups[1].Name {
		t.Fatalf("duplicate output names were not made unique: %+v", groups)
	}
}

func TestDatedThreeGPPPartsRestoreExactOriginal(t *testing.T) {
	directory := t.TempDir()
	original := bytes.Repeat([]byte{0, 1, 2, 3, 255, 128, 64}, 1000)
	name := "2026-07-28_110502_聲音_123[1].3gpp"
	partSize := 2048
	parts := (len(original) + partSize - 1) / partSize
	for index := 0; index < parts; index++ {
		start := index * partSize
		end := start + partSize
		if end > len(original) {
			end = len(original)
		}
		path := filepath.Join(directory, fmt.Sprintf("%s.part%03dof%03d", name, index+1, parts))
		if err := os.WriteFile(path, original[start:end], 0600); err != nil {
			t.Fatal(err)
		}
	}
	groups, err := ScanPartGroups(directory)
	if err != nil || len(groups) != 1 || groups[0].Problem != nil || groups[0].OutputName != "聲音_123[1].3gpp" {
		t.Fatalf("scan dated parts: %+v, %v", groups, err)
	}
	output, hash, err := MergePartGroup(groups[0], filepath.Join(directory, "merged"), nil)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	wantHash := sha256.Sum256(original)
	if !bytes.Equal(restored, original) || hash != hex.EncodeToString(wantHash[:]) {
		t.Fatalf("restored file differs from original: hash=%s", hash)
	}
}
