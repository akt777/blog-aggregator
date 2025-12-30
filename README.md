# Gator - Blog Aggregator

# OVERVIEW:
Gator is a multi-user CLI application. There's no server (other than the database), so it's only intended for local use.
it's a CLI tool that allows users to:
-- Add RSS feeds from across the internet to be collected
-- Store the collected posts in a PostgreSQL database
-- Follow and unfollow RSS feeds that other users have added
-- View summaries of the aggregated posts in the terminal, with a link to the full post

# REQUIREMENTS:
GoLang - https://go.dev/doc/install (official go doc)
Postgres - https://www.postgresql.org/download/ (official postgres doc)

# CONFIGURATION:
Create a config file in your home directory at `~/.gatorconfig.json`.

You can find your home directory with:

- Go: [`os.UserHomeDir`](https://pkg.go.dev/os#UserHomeDir)
- Linux/macOS: `echo $HOME`

Example `~/.gatorconfig.json`:

```json
{
  "db_url": "connection_string_goes_here",
  "current_user_name": "username_goes_here"
}
```json

# INSTALLATION:
Install the `gator` CLI:

```bash
go install github.com/akt777/blog-aggregator@latest

After installation, make sure your $GOPATH/bin (or Go bin directory) is on your PATH, 
then you can run: gator <command> <arguments>

# QUICK START:
Step 1 :: "gator register yourname"
Step 2 :: "gator addfeed https://blog.boot.dev/index.xml"
Step 3 :: "gator agg 10s"
Step 4 ::  open another terminal window, allow the step 3 to run for some time and collect feeds
Step 5 ::  gator browse 5

Check the posts added for the given feed.

# COMMANDS:

- `gator register <username>`  
  Register a user in the database.

- `gator login <username>`  
  Log in as the current user.

- `gator agg <time_between_requests>`  
  Periodically fetch posts from all feeds. Examples: `10s`, `20s`, `1m0s`, `2m0s`.  
  Stop with `Ctrl+C`.

- `gator browse <limit>`  
  Browse recent posts and their descriptions. `<limit>` is the maximum number of posts to show.

- `gator addfeed <url>`  
  Add an RSS feed to the database. Newly added feeds are automatically followed by the current user.

- `gator follow <url>` / `gator unfollow <url>`  
  Follow or unfollow a specific feed by URL.

- `gator following`  
  List all feeds followed by the current user.

- `gator feeds`  
  List all feeds in the database.