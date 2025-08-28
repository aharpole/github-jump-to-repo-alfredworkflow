package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/go-github/v48/github"
	"golang.org/x/oauth2"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type repoData struct {
	Nwo         string `json:"nwo"`
	Url         string `json:"url"`
	Description string `json:"description"`
}

func main() {
	fmt.Println("starting...")
	pat := os.Getenv("githubPAT")
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: pat},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	orgs := getOrgNames(client, ctx)
	allRepos := []repoData{}
	for _, org := range orgs {
		fmt.Println("Fetching repos for org: ", org)
		opt := &github.RepositoryListByOrgOptions{
			ListOptions: github.ListOptions{PerPage: 100},
		}
		for {
			repos, resp, err := client.Repositories.ListByOrg(ctx, org, opt)
			if err != nil {
				log.Fatal(err)
			}
			for _, repo := range repos {
				var desc string
				if repo.Description != nil {
					desc = *repo.Description
				} else {
					desc = ""
				}
				fmt.Println("Fetching repo: ", *repo.Name)
				allRepos = append(allRepos, repoData{
					Nwo:         *repo.FullName,
					Url:         *repo.HTMLURL,
					Description: desc,
				})
			}

			if resp.NextPage == 0 {
				break
			}
			opt.Page = resp.NextPage
		}
	}

	opts := github.RepositoryListOptions{
		Affiliation: "owner, collaborator",
		ListOptions: github.ListOptions{PerPage: 100},
	}
	for {
		repos, resp, err := client.Repositories.List(ctx, "", &opts)
		if err != nil {
			log.Fatal(err)
		}
		for _, repo := range repos {
			var desc string
			if repo.Description != nil {
				desc = *repo.Description
			} else {
				desc = ""
			}
			allRepos = append(allRepos, repoData{
				Nwo:         *repo.FullName,
				Url:         *repo.HTMLURL,
				Description: desc,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	repoJSONData := generateRepoJSONData(allRepos)
	writeFile(repoJSONData)

}

func getOrgNames(client *github.Client, ctx context.Context) []string {
	opt := &github.ListOptions{PerPage: 10}
	orgNames := []string{}
	for {
		orgs, resp, err := client.Organizations.List(ctx, "", opt)
		if err != nil {
			log.Fatal(err)
		}
		if len(orgs) == 0 {
			break
		}
		for _, org := range orgs {
			fmt.Println("Fetching org: ", *org.Login)
			orgNames = append(orgNames, *org.Login)
		}
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}
	excludeOrgs := os.Getenv("excludeOrgs")
	if excludeOrgs != "" {
		excludeOrgsList := strings.Split(excludeOrgs, ",")
		for _, excludeOrg := range excludeOrgsList {
			for i, org := range orgNames {
				if org == excludeOrg {
					orgNames = append(orgNames[:i], orgNames[i+1:]...)
				}
			}
		}
	}
	return orgNames
}

func generateRepoJSONData(repos []repoData) map[string]repoData {
	repoData := map[string]repoData{}
	for _, repo := range repos {
		repoData[repo.Nwo] = repo
	}
	return repoData
}

func writeFile(repoData map[string]repoData) {
	dataDir := os.Getenv("alfred_workflow_data")
	if dataDir == "" {
		log.Fatal("alfred_workflow_data environment variable is not set")
	}

	// Ensure the directory exists
	err := os.MkdirAll(dataDir, 0755)
	if err != nil {
		log.Fatal(err)
	}

	filePath := filepath.Join(dataDir, "repos.json")
	file, err := os.Create(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	err = enc.Encode(repoData)
	if err != nil {
		log.Fatal(err)
	}
}
