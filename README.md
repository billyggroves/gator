# Gator: RSS Feed aggregator and CLI

#### Software Requirements:
- Required Software:
  - Go (1.25.5 or newer)
  - PostgreSQL (16.11 or newer)
  - Goose (3.26.0)

#### Installation:
- In terminal run: go install github.com/billyggroves/gator@main
- Create a database named gator in your postgres DB
```
CREATE DATABASE gator;
```
- Create a config file in your home directory:
  - file name: .gatorconfig.json
    - Add PostgreSQL DB connection info here:
```
{
  "db_url": "postgres://example"
}
```
- Run the Goose migrations from the schema directory of the installion of gator
```
goose postgres "postgres://example" up
```

#### Usage:

- To run the application open terminal and run > gator <command> <args>

| Commands  | Descriptions |
| ------------- |:-------------|
| gator addfeed \<feed name\> \<url\>     | adds new rss feed to the be tracked |
| gator agg \<request duration\>        | continuously pulls and updates newest posts from added feeds given the user's duration request (1s, 1m, 1h...)|
| gator browse \<# of posts to display\>| show provided # of newest posts from the user's feeds |
| gator feeds                         | lists all the available feeds |
| gator follow \<url\>                  | user's can follow feeds that other users have added |
| gator following                     | lists all the feeds the current user is following |
| gator login \<user\>                  | login in with provided user |
| gator register \<user\>               | creates a new user |
| gator reset                         | drop all data in the DB and start fresh |
| gator unfollow \<url\>                | unfollow a feed for current user |
| gator users                         | lists all users and notes the current user |