# RSS Hub

- No client JS involved
- Gintonic

## TODO:
- postgresql
- e2e tests
- Display/(redirect to new ch page) if there is no items/channels
- Dispay errors on web
- If there is no ch...
- If there is no it: message
- Mark item with channels sign (for displaying mixed channels f.e. selection by date)
- Style for saved items
- `Error unmarshalling: xml: encoding "ISO-8859-1" declared but Decoder.CharsetReader is nil`
- Strip spaces (Item::Link)
- 'Link'
    * https://github.com/golang/go/issues/11496
    * https://stackoverflow.com/questions/24870309/golang-xml-unmarshalling-issue-local-name-collisions-fail
    * https://github.com/mmcdole/gofeed
- Datetime from diff TZ comparison
- Mark items for keeping forever
- Background job to clean up old items
- Set time for channel (from items.. fallback = now)
- Display (or not) html markup inside item
  (<img src="https://media.gazetadopovo.com.br/2025/09/12173804/img20250721172926564-960x540.jpg" /><br/>)
- 'Loading' for long running

## Misc

- [On Gin](https://www.squash.io/optimizing-gin-in-golang-project-structuring-error-handling-and-testing/)

##### Upload manually:

```sh
curl -X POST \
    --header "Content-Type:text/xml;charset=UTF-8" \
    --data @rss091.xml http://localhost:8080/ch?url=folha-do-1
```