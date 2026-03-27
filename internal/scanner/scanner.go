package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"github.com/ashok/envguard-cli-scanner/internal/rules"
)

type Finding struct {
	File     string
	RuleName string
	Line     int
	Severity string
}

func ScanDirectory(root string, numWorkers int) ([]Finding, error) {
	loadedRules, err := rules.LoadRules()
	if err != nil {
		return nil, fmt.Errorf("failed to load rules: %w", err)
	}
	findings := []Finding{}
	var mu sync.Mutex
	
	filesChan := make(chan string, 100)
	var wg sync.WaitGroup

	// Workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range filesChan {
				fileFindings := scanFile(path, loadedRules)
				mu.Lock()
				findings = append(findings, fileFindings...)
				mu.Unlock()
			}
		}()
	}

	// Walk
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if shouldIgnore(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !shouldIgnore(info.Name()) {
			filesChan <- path
		}
		return nil
	})

	close(filesChan)
	wg.Wait()

	return findings, err
}

func shouldIgnore(name string) bool {
	ignoreList := []string{".git", "node_modules", "vendor", "dist", "bin"}
	for _, ign := range ignoreList {
		if name == ign {
			return true
		}
	}
	return false
}

func scanFile(path string, loadedRules []rules.Rule) []Finding {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	
	findings := []Finding{}
	lines := splitLines(string(content))

	for lineNum, line := range lines {
		for _, rule := range loadedRules {
			if rule.Regexp.MatchString(line) {
				findings = append(findings, Finding{
					File:     path,
					RuleName: rule.Name,
					Severity: rule.Severity,
					Line:     lineNum + 1,
				})
			}
		}
	}
	return findings
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r", "")
	return strings.Split(s, "\n")
}
