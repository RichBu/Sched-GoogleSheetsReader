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
`/venue_uc/free-dates?ven-id=""`

### free-times
give the free times for a specific day
need to pass the venue id and the date where times 
`/venue_uc/free-times?ven-id=""&date=""`

## hardcoded venue names
this venue names will return the requested dates.
only used in the CLI version of the program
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

## Hardcoded venues
This will eventually be in a database.
The object VenueChecks is what will be read ouit.
For now, the venues are hard coded. Simply replace the 
VenId: tag with the uuid of the venues.
DateChkRoutine: tag is which date check should be used to make it generic. Right now, only =1 is valid and used for UC spreadsheet.
```
var venueChecks = [...]VenueCheckType{
	{VenId: "1", VenName: "Stagg - Turf Field", DateChkRoutine: 1},
	{VenId: "2", VenName: "Stagg - Track", DateChkRoutine: 1},
	{VenId: "3", VenName: "Stagg - Tennis Court", DateChkRoutine: 1},
	{VenId: "4", VenName: "Campus South Field", DateChkRoutine: 1},
	{VenId: "5", VenName: "Ratner - Competition Gym", DateChkRoutine: 1},
	{VenId: "6", VenName: "Ratner - Auxillary Gym", DateChkRoutine: 1},
	{VenId: "7", VenName: "Ratner - Dance Studio", DateChkRoutine: 1},
	{VenId: "8", VenName: "HCFH Upper Level - Track", DateChkRoutine: 1},
	{VenId: "9", VenName: "HCFH Upper Level - Court 1", DateChkRoutine: 1},
	{VenId: "10", VenName: "HCFH Upper Level - Court 2", DateChkRoutine: 1},
	{VenId: "11", VenName: "HCFH Upper Level - Court 3", DateChkRoutine: 1},
	{VenId: "12", VenName: "HCFH Upper Level - Court 4", DateChkRoutine: 1},
	{VenId: "13", VenName: "HCFH - Martial Arts Room", DateChkRoutine: 1},
	{VenId: "14", VenName: "HCFH - Multi-purpose Room", DateChkRoutine: 1},
	{VenId: "15", VenName: "HCFH Upper Level - Balcony", DateChkRoutine: 1},
}

```

## Start up 
1. Download the repo
2. Download the excelize repo
`go get github.com/xuri/excelize/v2`
3. at command prompt:  go mod tidy
4. startup the app: go run main.go
5. might get warning if make ip port available, if so pick yes

## Sample url's to test
In a tab in visual studio or your browser try the following routes
1. for available dates
```http://localhost:5021/venue_uc/free-dates?ven-id="2"```
2. for times and if free for a specific venue
note the format of the date string
```http://localhost:5021/venue_uc/free-times?ven-id="2"&date="12/10/2026"```

# Object returned - free times
Note that the object at the top leve returns
FoundValidTimes bool if set false, can just skip the processing  
```
type TimeColType struct {
	FoundValidTimes bool            `json:"foundValidTimes"`
	TabNum          int             `json:"tabNum"`
	TabName         string          `json:"tabName"`
	ColName         string          `json:"colName"`
	DateEntries     []DateEntryType `json:"dateEntries"`
	FaultDesc       string          `json:"faultDesc"`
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

# Object returned - free dates
Note that the object at the top leve returns
FoundValidDates bool if set false, can just skip the processing  
```
type DatesFoundType struct {
	// when requesting dates from the spreadsheet
	FoundValidDates bool                `json:"foundValidDates"`
	DateEntries     []DateEntryOnlyType `json:"dateEntries"`
}

type DateEntryOnlyType struct {
	// just the date when requesting dates from the spreadsheet
	DateStrEPOCH     int64  `json:"dateEPOCH"`
	DateStrFormatted string `json:"dateFormatted"`
}

```


# Timing
As of 12/06/206 the average time to open the google spreadsheet and then parse for one day is 1.13S


