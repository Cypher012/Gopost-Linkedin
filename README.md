# gopost

gopost is a terminal app that turns local code work into a LinkedIn post with matching code screenshots.

It lets you pick a local Git project, analyzes the project or current diff, drafts a post with Claude, renders relevant code screenshots with `freeze`, and publishes the final post directly to LinkedIn.

## What It Does

- Connects to LinkedIn with OAuth.
- Lets you create tracked content series.
- Lets you select a local project from recent projects or search.
- Detects Git changes when available.
- Falls back to representative project files when there is no active diff.
- Generates a LinkedIn post using Anthropic Claude.
- Selects up to 3 relevant code screenshots.
- Renders screenshots with `freeze`.
- Shows a final confirmation screen before publishing.
- Uploads screenshots and publishes the post to LinkedIn.
- Updates structured and open-ended series progress after a successful publish.

## Current Flow

```text
connect LinkedIn
  -> select or create series
  -> select project
  -> analyze project
  -> generate post and screenshots
  -> confirm final post
  -> publish to LinkedIn
  -> success screen
```

## Series Types

gopost supports three posting modes:

| Type | Saved? | Progress |
| --- | --- | --- |
| Structured | Yes | Increments `CurrentPost`, uses `Total` for day-style progress |
| Open-ended | Yes | Increments `CurrentPost` without a fixed total |
| Random | No | Standalone post, no saved progress |

Structured and open-ended series are stored under:

```text
~/.gopost/series/
```

LinkedIn auth and recent project state are also stored under:

```text
~/.gopost/
```

## Requirements

- Go
- Git
- `freeze`
- Anthropic API key
- LinkedIn developer app with OAuth configured

### Install `freeze`

gopost uses `freeze` to render code screenshots.

Install it from the official project instructions, then confirm it works:

```bash
freeze --help
```

## Environment Variables

Create an app-level env file:

```bash
mkdir -p ~/.gopost
nano ~/.gopost/.env
```

Add:

```env
APP_ENV=dev
ANTHROPIC_API_KEY=your_anthropic_api_key
APP_BASE_URL=http://localhost:8080
LINKEDIN_CLIENT_ID=your_linkedin_client_id
LINKEDIN_CLIENT_SECRET=your_linkedin_client_secret
```

The LinkedIn redirect URI is derived from `APP_BASE_URL`:

```text
{APP_BASE_URL}/callback/linkedin
```

For local development, configure your LinkedIn app redirect URL as:

```text
http://localhost:8080/callback/linkedin
```

The app loads env vars from:

1. `~/.gopost/.env`
2. `.env` in the current working directory

This lets you run the installed binary from anywhere while still overriding config locally during development.

## Run From Source

```bash
go run .
```

## Build

Build a local binary:

```bash
go build -o gopost .
```

Run it:

```bash
./gopost
```

## Install Locally

Install the binary into `~/.local/bin`:

```bash
mkdir -p ~/.local/bin
go build -o ~/.local/bin/gopost .
```

Then run:

```bash
gopost
```

### zsh PATH Setup

Add this to `~/.zshrc`:

```zsh
export PATH="$HOME/.local/bin:$PATH"
```

Reload zsh from a zsh shell:

```zsh
source ~/.zshrc
```

### fish PATH Setup

Run:

```fish
fish_add_path ~/.local/bin
```

## Usage

Start the app:

```bash
gopost
```

Then follow the terminal UI:

1. Connect LinkedIn.
2. Pick a series or use random post mode.
3. Select a project.
4. Review project analysis.
5. Generate a post and screenshots.
6. Confirm the final post.
7. Publish.

## Screenshot Behavior

When a project has Git changes, gopost prefers changed files and relevant changed hunks.

When a project has no Git changes, it falls back to representative source files using generic code signals such as declarations and file structure. The fallback is intentionally not tied to any specific project type.

Rendered screenshots are written to:

```text
~/.gopost/screenshots/
```

After a successful LinkedIn publish, the exact screenshots used for that post are deleted.

If publishing fails, screenshots are kept so you can retry.

## Publishing Behavior

Before publishing, gopost shows a confirmation screen with:

- final post text
- image count
- selected screenshot file ranges

Publishing then:

1. Registers each image upload with LinkedIn.
2. Uploads each screenshot.
3. Creates the LinkedIn post.
4. Stores the returned LinkedIn post id when available.
5. Updates series progress for structured and open-ended series.
6. Deletes rendered screenshots after success.

The publishing screen has a guard to prevent duplicate publish requests while one is already running.

## Project Structure

```text
ai/                 Claude client, post generation, screenshot selection prompts
cmd/                TUI bootstrap and page routing
config/             environment loading
oauth/              LinkedIn OAuth client
pageactions/        local OAuth callback server
pages/              terminal UI screens
projectanalysis/    Git/project analysis and screenshot rendering
publisher/          LinkedIn image upload and post publishing
state/              local auth, project, series, and app state
```

## Local State

gopost writes local state to:

```text
~/.gopost/
```

Expected files and folders include:

```text
~/.gopost/.env
~/.gopost/config.json
~/.gopost/projects.json
~/.gopost/series/
~/.gopost/screenshots/
```

Do not commit files from `~/.gopost/`.

## Development

Run formatting:

```bash
gofmt -w .
```

Run tests/build checks:

```bash
GOCACHE=/tmp/gocache go test ./...
```

Build:

```bash
go build -o ~/.local/bin/gopost .
```

## Security Notes

- Do not commit `.env`.
- Do not commit LinkedIn tokens.
- Do not commit generated screenshots.
- Keep `~/.gopost/config.json` private.
- If a token is exposed, revoke it from LinkedIn and reconnect.

## Status

This is an active CLI project. The current implementation supports Go projects best, but the analysis and screenshot candidate flow is designed to work across different codebases where possible.
