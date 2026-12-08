# GoogleSheetReader
Reads an online Google Sheet and parses it

# Google Sheet url
"https://docs.google.com/spreadsheets/d/15m0IGXTTWvHp71oFVmnbmRnbfsA__wYP6j9HrqotfGY/edit?gid=1360672913#gid=1360672913"

# Technical
The app starts up and runs as a web server on port 5021. There are some test venues hardcoded into the code. 

## routes
as of 12/6/2026, the route working is:
/venue_uc/search?ven_name=""&date=""

this is for venues at U of C. Working on routes for search by venue id and searing database for the venue name
 
## hardcoded venue names
this venue names will return the requested dates
```
var validVenName = []string{
	"Stagg - Turf Field",
	"Stagg - Track",
	"Stagg - Tennis Court",
	"Campus South Field",
	"Ratner - Competition Gym",
	"Ratner - Auxillary Gym",
	"Ratner - Dance Studio",
	"HCFH Upper Level - Track",
	"HCFH Upper Level - Court 1",
	"HCFH Upper Level - Court 2",
	"HCFH Upper Level - Court 3",
	"HCFH Upper Level - Court 4",
	"HCFH - Martial Arts Room",
	"HCFH - Multi-purpose Room",
	"HCFH Upper Level - Balcony",
}
```


## Start up 
1. Download the repo
2. at command prompt:  go mod tidy
3. startup the app: go run main.go
4. might get warning if make ip port available, if so pick yes

## Sample url's to test
1. in a tab in visual studio or your browser try:
http://localhost:5021/venue_uc/search?ven_name="Stagg - Tennis Court" &date="12/10/2026"
2. for dates
http://localhost:5021/venue_uc/dates?ven_name="Stagg - Tennis Court"

# Object returned
```
type TimeColType struct {
	TabNum      int             `json:"tabnum"`
	TabName     string          `json:"tabname"`
	ColName     string          `json:"colname"`
	DateEntries []DateEntryType `json:"dateentries"`
}

type DateEntryType struct {
	DateStrOrig      string          `json:"dateorig"`
	DateStrFormatted string          `json:"dateformatted"`
	TimeEntries      []TimeEntryType `json:"timeentries"`
}

type TimeEntryType struct {
	TimeStr string `json:"time"`
	IsFree  bool   `json:"isfree"`
}

```

# Timing
As of 12/06/206 the average time to open the google spreadsheet and then parse for one day is 1.13S


