# gifts

gift (codes) giving made simple.

this is a simple, selfhostable, minimal website that lets you share gift codes with your friends with a little message (or just messages, really).

![a gift](./assets/gifted.png)

<details>
  <summary>view more screenshots</summary>

![gifts home page](./assets/gifts_home.png)
![manage gifts page](./assets/manage_gifts.png)

</details>

## sitemap

- `/` - home, enter a code to get a gift
- `/g/<id>` - the gift page
- `/manage` - create / edit / delete gifts

## giving gifts

1. login to the admin panel via `/login`
2. in `/manage` you can add, delete or edit gifts.
3. disabled gifts do not reveal the secret
4. when a gift reached max views (the number of times it's revealed), subsequent reveals don't show the secret

## getting started

```sh
# 1. clone the repository and cd into it
git clone https://github.com/nxrmqlly/gifts
cd gifts

# 2. rename the config files
cp example.env .env

# 3. populate the env and edit the config files to your liking!

# 4. finally, run
docker compose up -d
```

## configuration

to get your password hash:

```sh
docker compose run --rm app --hash-password <password-here>
# -> $argon2id$v=19$m=65536,t=1,p=12$...$...
#    ^^^^^ note the result value above and populate ADMIN_PASSWORD_HASH in your .env with it
```

- use that value for `ADMIN_PASSWORD_HASH`
- `GIFTS_PORT` sets the port that the app binds to
- `SITE_NAME` sets the title of the site

## license

GNU GPLv3.0-or-later, see [LICENSE](./LICENSE)
