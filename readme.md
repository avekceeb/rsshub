# RSS Hub

Browser RSS reader. No much client JS involved. Gintonic. Postgres or SQLite

```sh
make
./rsshub -config ./rsshub.json
frirefox http://localhost:9090
```


## TODO:
- postgresql
- e2e tests
- Display/(redirect to new ch page) if there is no items/channels
- Dispay errors on web
- Export channels to json
- drop seconds in times
- display lang
- *MUTE* channels (field _mute_)
- Delete channel
- Marks channel *has new unreads* (field _read_)
- Tags (link table)
- Search by text/lang
- If there is no ch...
- If there is no it: message
- Mark item with channels sign (for displaying mixed channels f.e. selection by date)
- Style for saved items
- 'Link'
    * https://github.com/golang/go/issues/11496
    * https://stackoverflow.com/questions/24870309/golang-xml-unmarshalling-issue-local-name-collisions-fail
    * https://github.com/mmcdole/gofeed
- Datetime from diff TZ comparison
- Mark items for keeping forever
- Background job to clean up old items
- Set time for channel (from items.. fallback = now)
- 'Loading' for long running

## Misc

- [On Gin](https://www.squash.io/optimizing-gin-in-golang-project-structuring-error-handling-and-testing/)

##### Upload manually:

```sh
curl -X POST \
    --header "Content-Type:text/xml;charset=UTF-8" \
    --data @rss091.xml http://localhost:8080/ch?url=folha-do-1
```

```sql
INSERT INTO
`rss_items` (`title`,`link`,`descr`,`pub_date`,`keep`,`ch_id`)
VALUES ("xxx", "sdfs", "dsfsd", false, 6)
ON CONFLICT (`id`) DO UPDATE SET `ch_id`=`excluded`.`ch_id` RETURNING `id`
```
