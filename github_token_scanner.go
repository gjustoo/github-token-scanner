package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Repo struct {
	HTMLURL string `json:"html_url"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <github-username>\n", os.Args[0])
		os.Exit(1)
	}
	username := os.Args[1]

	repoURLs := retrieve_repos(username)

	var wg sync.WaitGroup
	for _, url := range repoURLs {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			process_repos(u)
		}(url)
	}
	wg.Wait()
}

func process_repos(repoURL string) {
	log.Printf("Processing repository: %s\n", repoURL)

	path, err := clone_repo(repoURL)
	if err != nil {
		log.Fatal(err)
	}

	findings, err := scan_project_for_tokens(path)
	if err != nil {
		log.Fatal(err)
	}

	if len(findings) == 0 {
		fmt.Println("No potential tokens found.")
	} else {
		fmt.Printf("Found %d potential tokens:\n", len(findings))
		for _, finding := range findings {
			fmt.Printf("Found potential token: %s (line %d in file %s)\n", finding.Text, finding.Line, finding.File)
			f, err := os.OpenFile("findings.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				log.Printf("Error opening findings.txt: %v\n", err)
				continue
			}
			defer f.Close()

			if finding.Commit != "" {
				_, err = f.WriteString(fmt.Sprintf("Found potential token: %s (line %d in file %s, commit %s)\n", finding.Text, finding.Line, finding.File, finding.Commit))
			} else {
				_, err = f.WriteString(fmt.Sprintf("Found potential token: %s (line %d in file %s)\n", finding.Text, finding.Line, finding.File))
			}

			if err != nil {
				log.Printf("Error writing to findings.txt: %v\n", err)
			}

		}
	}

	remove_cloned_repo(path)
}

func remove_cloned_repo(path string) {
	err := os.RemoveAll(path)
	if err != nil {
		log.Printf("Error removing cloned repository: %v\n", err)
	} else {
		log.Printf("Cloned repository at %s removed successfully.\n", path)
	}
}
func clone_repo(repoURL string) (string, error) {

	projectName := strings.Split(repoURL, "/")[4]

	newpath := filepath.Join(".", "repos/"+projectName)
	os.RemoveAll(newpath)
	err := os.MkdirAll(newpath, os.ModePerm)

	if err != nil {
		fmt.Println("Error creating directory:", err)
		return "", err
	}

	cmd := fmt.Sprintf("git clone %s %s", repoURL, newpath)
	err = exec.Command("sh", "-c", cmd).Run()

	time.Sleep(1500 * time.Millisecond)

	if err != nil {
		fmt.Println("Error cloning repository:", err)
		return "", err
	}

	return newpath, nil
}
func scan_project_for_tokens(projectPath string) ([]Finding, error) {

	var findings []Finding
	var filesWithPlaceholders bool
	log.Printf("Scanning project at %s for potential tokens...\n", projectPath)
	err := filepath.WalkDir(projectPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		if d.IsDir() {
			if ignoredDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.Size() > 1024*1024 {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ignoredExtensions[ext] {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNum := 0

		for scanner.Scan() {
			lineNum++
			line := strings.ToLower(scanner.Text())

			for _, pattern := range tokenPatterns {
				if pattern.MatchString(line) {
					findings = append(findings, Finding{
						File: path,
						Line: lineNum,
						Text: scanner.Text(),
					})
					filesWithPlaceholders = true
				}
			}

			for _, pattern := range placeholderPatterns {
				if pattern.MatchString(line) {
					filesWithPlaceholders = true
				}
			}

		}

		if filesWithPlaceholders == true {
			repoPath := strings.Replace(file.Name(), info.Name(), "", 1)

			cmd := exec.Command("git", "log", "-p", "--", info.Name())
			cmd.Dir = repoPath

			out, err := cmd.Output()
			if err != nil {
				return nil
			}
			scanner = bufio.NewScanner(bytes.NewReader(out))
			var commitHash string
			for scanner.Scan() {
				line := scanner.Text()

				if strings.HasPrefix(line, "commit ") {
					commitHash = strings.TrimPrefix(line, "commit ")
				}

				if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "+") {

					for _, pattern := range tokenPatterns {

						if pattern.MatchString(line) {
							fmt.Println("Possible leaked secret in history:", path)
							fmt.Println(line)
							findings = append(findings, Finding{
								File:   path,
								Line:   lineNum,
								Commit: commitHash,
								Text:   line,
							})
						}
					}

				}
			}
		}
		return nil
	})

	return findings, err

}
func retrieve_repos(username string) []string {
	var repoURLs []string
	page := 1

	for {
		url := fmt.Sprintf("https://api.github.com/users/%s/repos?per_page=100&page=%d", username, page)

		resp, err := http.Get(url)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()

		var repos []Repo
		err = json.NewDecoder(resp.Body).Decode(&repos)
		if err != nil {
			panic(err)
		}

		if len(repos) == 0 {
			break
		}

		for _, repo := range repos {
			repoURLs = append(repoURLs, repo.HTMLURL)
		}

		page++
	}
	return repoURLs
}
