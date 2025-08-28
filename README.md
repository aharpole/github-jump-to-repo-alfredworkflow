# Jump to GitHub Repo

![screenshot](screenshot-gh.png)

![screenshot of details](screenshot-detail.png)

This workflow allows you to quickly search through the GitHub repos you have access to.

It's lightning fast becuase it doesn't make search requests to the GitHub API. Instead, it downloads a full list of all of your repositories, saving them to a JSON file. 

## Usage

- `gh <query>` Search the repository by name. Hit Return to open the repo, Tab to see other options
- `gh-update` Downloads a current list of the repositories you have access to

## Setup

This workflow has some required configuration variables; be sure to configure them using Configure Workflow.

## Updating the repo list

This workflow is super fast becuase it searches your repos from a JSON file on your computer. You need to periodically update this file using the `gh-update` command in Alfred.

I recommend having this command automatically run periodically so that your repo list is up to date.

You can run this command automatically on a schedule using a cron job or launchd service, or an app like Hazel.

`alfred://runtrigger/com.deskrabbits.gh-jump-to-repo/update/`