package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/exp/maps"
)

type repoData struct {
	Nwo         string `json:"nwo"`
	Description string `json:"description"`
	Url         string `json:"url"`
}

type icon struct {
	Path string `json:"path"`
}

type alfredResult struct {
	Uid          string `json:"uid"`
	Arg          string `json:"arg"`
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle"`
	Autocomplete string `json:"autocomplete"`
	Icon         icon   `json:"icon"`
}

type alfredResults struct {
	Items []alfredResult `json:"items"`
}

func main() {
	args := os.Args[1:]
	query := strings.Join(args, " ")

	// Build the path to repos.json inside Alfred's workflow data dir
	dataDir := os.Getenv("alfred_workflow_data")
	if dataDir == "" {
		fmt.Fprintln(os.Stderr, "alfred_workflow_data environment variable is not set")
		os.Exit(1)
	}
	filePath := filepath.Join(dataDir, "repos.json")

	// open the JSON file at that path
	file, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// var reposJSON map[string]interface{}
	var reposJSON map[string]repoData
	json.Unmarshal(file, &reposJSON)

	repoNames := maps.Keys(reposJSON)
	var results []alfredResult
	// if query ends with a space we entered the full repo name
	if strings.HasSuffix(query, " ") {
		repoName := strings.TrimSuffix(query, " ")
		repo := reposJSON[repoName]
		results = append(results, buildRepoMenu(repo)...)
	} else if len(strings.Split(strings.Trim(query, " "), " ")) == 2 {
		// in this case we have autocompleted a repo and we are showing different pages to open for the repo
		split_query := strings.Split(strings.Trim(query, " "), " ")
		repo := reposJSON[split_query[0]]
		results = append(results, buildRepoMenu(repo, split_query[1])...)
	} else {
		// we're in the middle of typing in a search string; display the repos that match. Hitting enter on any will open it.
		exactNameMatch := func(repo string) bool {
			if len(strings.Split(repo, "/")) == 2 {
				return strings.Split(repo, "/")[1] == query
			}
			return repo == query
		}
		partialMatch := func(repoName string) bool {
			return strings.Contains(strings.ToLower(repoName), strings.ToLower(query))
		}
		matches := filterRepos(repoNames, partialMatch, exactNameMatch)
		if len(matches) > 49 {
			matches = matches[:49]
		}
		for _, repoName := range matches {
			repo := reposJSON[repoName]
			results = append(results, buildSearchResult(repo))
		}
	}
	// write the results to stdout
	alfredResults := alfredResults{Items: results}
	results_json, err := json.Marshal(alfredResults)
	if err == nil {
		fmt.Println(string(results_json))
	}
}

func buildSearchResult(repo repoData) alfredResult {
	return alfredResult{Uid: repo.Nwo, Arg: repo.Url, Title: repo.Nwo, Subtitle: repo.Description, Autocomplete: repo.Nwo + " ", Icon: icon{Path: "search.png"}}
}

func buildRepoMenu(repo repoData, repoQuery ...string) []alfredResult {
	// build the menu for a given repo
	var action string
	if len(repoQuery) > 0 {
		action = repoQuery[0]
	}
	var results []alfredResult
	if action == "" {
		results = append(results, alfredResult{Uid: repo.Nwo + ":base", Arg: repo.Url, Title: "Open " + repo.Nwo + " on GitHub", Subtitle: repo.Description, Autocomplete: repo.Nwo + " ", Icon: icon{Path: "rocket.png"}})
	}
	if strings.Contains("new", action) {
		results = append(results, alfredResult{Uid: repo.Nwo + ":new_issue", Arg: repo.Url + "/issues/new/choose", Title: "Create new issue for " + repo.Nwo, Subtitle: repo.Description, Autocomplete: "Create new issue for " + repo.Nwo, Icon: icon{Path: "new_issue.png"}})
	}
	if strings.Contains("issues", action) {
		results = append(results, alfredResult{Uid: repo.Nwo + ":issues", Arg: repo.Url + "/issues", Title: "Open " + repo.Nwo + " issues on GitHub", Subtitle: repo.Description, Autocomplete: "Open " + repo.Nwo + " issues on GitHub", Icon: icon{Path: "issues.png"}})
	}
	if strings.Contains("pulls", action) {
		results = append(results, alfredResult{Uid: repo.Nwo + ":pulls", Arg: repo.Url + "/pulls", Title: "Open " + repo.Nwo + " pull requests on GitHub", Subtitle: repo.Description, Autocomplete: "Open " + repo.Nwo + " pull requests on GitHub", Icon: icon{Path: "pulls.png"}})
	}
	if strings.Contains("discussions", action) {
		results = append(results, alfredResult{Uid: repo.Nwo + ":discussions", Arg: repo.Url + "/discussions", Title: "Open " + repo.Nwo + " projects on GitHub", Subtitle: repo.Description, Autocomplete: "Open " + repo.Nwo + " discussions on GitHub", Icon: icon{Path: "projects.png"}})
	}
	if strings.Contains("projects", action) {
		results = append(results, alfredResult{Uid: repo.Nwo + ":projects", Arg: repo.Url + "/projects", Title: "Open " + repo.Nwo + " discussions on GitHub", Subtitle: repo.Description, Autocomplete: "Open " + repo.Nwo + " discussions on GitHub", Icon: icon{Path: "discussions.png"}})
	}
	return results
}

func filterRepos(repoNames []string, matchFunc func(string) bool, exactMatch func(string) bool) (ret []string) {
	for _, repo := range repoNames {
		if exactMatch(repo) {
			// let's put exact matches at the front of the list
			var repoMatch = []string{repo}
			ret = append(repoMatch, ret...)
		} else if matchFunc(repo) {
			ret = append(ret, repo)
		}
	}
	return
}
