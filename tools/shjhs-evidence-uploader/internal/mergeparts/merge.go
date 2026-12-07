package mergeparts

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	partNamePattern   = regexp.MustCompile(`(?i)^(.*)\.part(\d{3})of(\d{3})$`)
	datePrefixPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}_\d{6}_(.+)$`)
)

type PartGroup struct {
	Name       string
	OutputName string
	Parts      []string
	Problem    error
}

func ScanPartGroups(directory string) ([]PartGroup, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	groups := map[string]*PartGroup{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		match := partNamePattern.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		index, _ := strconv.Atoi(match[2])
		total, _ := strconv.Atoi(match[3])
		name := match[1]
		group := groups[name]
		if group == nil {
			outputName := name
			if original := datePrefixPattern.FindStringSubmatch(name); original != nil {
				outputName = original[1]
			}
			group = &PartGroup{Name: name, OutputName: outputName, Parts: make([]string, total)}
			groups[name] = group
		}
		if index < 1 || total < 1 || total != len(group.Parts) || index > total {
			group.Problem = fmt.Errorf("分段編號或總數不一致：%s", entry.Name())
			continue
		}
		if group.Parts[index-1] != "" {
			group.Problem = fmt.Errorf("第 %d 段重複", index)
			continue
		}
		group.Parts[index-1] = filepath.Join(directory, entry.Name())
	}
	result := make([]PartGroup, 0, len(groups))
	for _, group := range groups {
		if group.Problem == nil {
			missing := make([]string, 0)
			for index, path := range group.Parts {
				if path == "" {
					missing = append(missing, strconv.Itoa(index+1))
				}
			}
			if len(missing) > 0 {
				group.Problem = fmt.Errorf("缺少第 %s 段", strings.Join(missing, "、"))
			}
		}
		result = append(result, *group)
	}
	outputCounts := map[string]int{}
	for _, group := range result {
		outputCounts[strings.ToLower(group.OutputName)]++
	}
	for index := range result {
		if outputCounts[strings.ToLower(result[index].OutputName)] > 1 {
			result[index].OutputName = result[index].Name
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func MergePartGroup(group PartGroup, outputDirectory string, progress func(int64, int64)) (string, string, error) {
	if group.Problem != nil {
		return "", "", group.Problem
	}
	if len(group.Parts) == 0 || group.OutputName == "" || filepath.Base(group.OutputName) != group.OutputName {
		return "", "", fmt.Errorf("檔名或分段不完整：%s", group.Name)
	}
	var total int64
	for _, path := range group.Parts {
		if path == "" {
			return "", "", fmt.Errorf("分段不完整：%s", group.Name)
		}
		info, err := os.Stat(path)
		if err != nil {
			return "", "", err
		}
		total += info.Size()
	}
	if err := os.MkdirAll(outputDirectory, 0700); err != nil {
		return "", "", err
	}
	outputPath := filepath.Join(outputDirectory, group.OutputName)
	output, err := os.OpenFile(outputPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", "", fmt.Errorf("無法建立輸出檔（同名檔案可能已存在）：%w", err)
	}
	success := false
	defer func() {
		_ = output.Close()
		if !success {
			_ = os.Remove(outputPath)
		}
	}()
	hash := sha256.New()
	var written int64
	for _, path := range group.Parts {
		part, err := os.Open(path)
		if err != nil {
			return "", "", err
		}
		count, copyErr := io.Copy(io.MultiWriter(output, hash), part)
		closeErr := part.Close()
		if copyErr != nil {
			return "", "", fmt.Errorf("讀取 %s 失敗：%w", filepath.Base(path), copyErr)
		}
		if closeErr != nil {
			return "", "", closeErr
		}
		written += count
		if progress != nil {
			progress(written, total)
		}
	}
	if err := output.Close(); err != nil {
		return "", "", err
	}
	success = true
	return outputPath, hex.EncodeToString(hash.Sum(nil)), nil
}
