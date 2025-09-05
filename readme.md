# RSS Hub

## TODO:
- `Error unmarshalling: xml: encoding "ISO-8859-1" declared but Decoder.CharsetReader is nil`
- Strip spaces (Item::Link)
- 'Link'
    * https://github.com/golang/go/issues/11496
    * https://stackoverflow.com/questions/24870309/golang-xml-unmarshalling-issue-local-name-collisions-fail
    * https://github.com/mmcdole/gofeed

## Misc

- [On Gin](https://www.squash.io/optimizing-gin-in-golang-project-structuring-error-handling-and-testing/)

##### Upload manually:

```sh
curl -X POST --header "Content-Type:text/xml;charset=UTF-8" --data @test-2.xml http://localhost:8080/channel
```