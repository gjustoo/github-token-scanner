# Simple github token/credential scanner in Go


### Desc
Simple github token scanner. Retrieves all public repositories for a given GitHub username, clones them locally, and scans the code for potential leaked tokens using regex patterns. Found tokens are logged to a file named `findings.txt` with details about the file and line number where they were found. The scanner also checks the commit history for potential leaks.

## Usage

go build -o github-token-scanner
./github-token-scanner <github-username>
Replace `<github-username>` with the GitHub username you want to scan.

## Note
- This tool was created out of personal interest and should be used responsibly. It has TONS of false positives and is not meant for production use, it's just a POC. 

Thanks and Stay safe!