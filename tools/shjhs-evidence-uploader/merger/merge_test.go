package main

import (
	"crypto/sha256"
	"encoding/hex"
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
	groups, err := scanPartGroups(directory)
	if err != nil || len(groups) != 1 || groups[0].Problem != nil || groups[0].OutputName != "聲音 117.3gpp" {
		t.Fatalf("scan = %+v, %v", groups, err)
	}
	var done, total int64
	output, hash, err := mergePartGroup(groups[0], filepath.Join(directory, "merged"), func(read, size int64) { done, total = read, size })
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
	if _, _, err := mergePartGroup(groups[0], filepath.Join(directory, "merged"), nil); err == nil {
		t.Fatal("existing merged file was overwritten")
	}
}

func TestScanRejectsIncompleteAndInconsistentGroups(t *testing.T) {
	directory := t.TempDir()
	writePart(t, directory, "recording.3gpp.part001of003", "first")
	writePart(t, directory, "recording.3gpp.part003of003", "third")
	writePart(t, directory, "other.3gpp.part001of002", "first")
	writePart(t, directory, "other.3gpp.part002of003", "wrong total")
	groups, err := scanPartGroups(directory)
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
	groups, err := scanPartGroups(directory)
	if err != nil || len(groups) != 2 {
		t.Fatalf("scan = %+v, %v", groups, err)
	}
	if groups[0].OutputName != groups[0].Name || groups[1].OutputName != groups[1].Name {
		t.Fatalf("duplicate output names were not made unique: %+v", groups)
	}
}
