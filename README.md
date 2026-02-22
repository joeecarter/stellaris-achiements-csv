# Stellatis Achievements CSV
Quick script to extract all the achivements off the wiki into csv so you can use it for tracking purposes.

Yes, this was nearly enrirely written via AI.

## Usage

Fetch achievements as JSON:
```
go run ./main.go
```

### Using the data in spreadsheets
For spreadsheets its recommended to use the tsv format as quite a few of the text blocks contain commas which breaks csv in some spreadsheet imports.

You can do this with jq:
```
go run ./main.go | jq -r '["name","image_url","description","requirements","hints","difficulty","version","dlc"], (.[] | [.name,.image_url,.description,.requirements,.hints,.difficulty,.version,.dlc]) | @tsv' > achievements.tsv
```
