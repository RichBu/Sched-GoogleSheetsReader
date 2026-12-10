# GoogleSheetReader
Reads an online Google Sheet and parses it

# Google Sheet url
"https://docs.google.com/spreadsheets/d/15m0IGXTTWvHp71oFVmnbmRnbfsA__wYP6j9HrqotfGY/edit?gid=1360672913#gid=1360672913"

# Technical
The app starts up and runs as a web server on port 5021. There are some test venues hardcoded into the code. 

## routes
These route take a vendor id and then look up what search routine to use. Then, it returns all the dates that are found or the times for a specific date
as of 12/9/2026, the routes working are:

### free-dates
give the free dates for a venue
need to pass the venue id
this route then returns all the dates where free times are available 
/venue_uc/free-dates?ven-id=""

### free-times
give the free times for a specific day
need to pass the venue id and the date where times 
/venue_uc/free-times?ven-id=""&date=""

 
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
In a tab in visual studio or your browser try the following routes
1. for available dates
http://localhost:5021/venue_uc/free-dates?ven-id="2"
2. for times and if free for a specific 
http://localhost:5021/venue_uc/free-times?ven-id="2"&date="12/10/2026"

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


