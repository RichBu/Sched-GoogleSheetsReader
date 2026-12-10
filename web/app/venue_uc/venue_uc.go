package venue_uc

import (
	"bufio"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

var fileFullName string = "https://docs.google.com/spreadsheets/d/15m0IGXTTWvHp71oFVmnbmRnbfsA__wYP6j9HrqotfGY/edit?gid=1360672913#gid=1360672913"

type VenueCheckType struct {
	VenId          string `json:"venid"` //uuid of venue
	VenName        string `json:"venname"`
	DateChkRoutine int    `json:"datechkroutine"` //what routine to use
}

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

var validVenCol = []string{
	"Turf",
	"Track",
	"Tennis",
	"South Field",
	"Competition Gymnasium",
	"Auxiliary Gymnasium",
	"Dance Studio",
	"Track",
	"Ct 1",
	"Ct 2",
	"Ct 3",
	"Ct 4",
	"Martial Arts",
	"MP",
	"Balcony",
}

// global variables
var fileID string
var fileWithExport string
var fileShtTabs []string

type DateEntryOnlyType struct {
	// just the date when requesting dates from the spreadsheet
	DateStrEPOCH     int64  `json:"dateEPOCH"`
	DateStrFormatted string `json:"dateFormatted"`
}

type DatesFoundType struct {
	// when requesting dates from the spreadsheet
	FoundValidDates bool                `json:"foundValidDates"`
	DateEntries     []DateEntryOnlyType `json:"dateEntries"`
}

type TimeEntryType struct {
	TimeStr string `json:"time"`
	IsFree  bool   `json:"isfree"`
}

type DateEntryType struct {
	DateStrOrig      string          `json:"dateorig"`
	DateStrFormatted string          `json:"dateformatted"`
	TimeEntries      []TimeEntryType `json:"timeentries"`
}

type TimeColType struct {
	FoundValidTimes bool            `json:"foundValidTimes"`
	TabNum          int             `json:"tabNum"`
	TabName         string          `json:"tabName"`
	ColName         string          `json:"colName"`
	DateEntries     []DateEntryType `json:"dateEntries"`
	FaultDesc       string          `json:"faultDesc"`
}

var timeCols []TimeColType
var timeCols2 []TimeColType

func ReadCol(f *excelize.File, sheet string, targetCell string) (*DateEntryType, error) {
	//read a whole column
	//target cell is the the row2 cell at the top
	//stop when the time goes blank

	var lastDate string
	var timeEntries []TimeEntryType
	var dateEntryRec DateEntryType

	//slog.Debug("ReadCol cell = " + targetCell)
	slog.Debug("ReadCol - sheet : " + sheet)
	slog.Debug("ReadCol - cell : " + targetCell)

	col, row, err := excelize.CellNameToCoordinates(targetCell)
	if err != nil {
		return nil, err
	}

	row = 2
	cellSearch, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		slog.Error("cell search error", "error", err)
		return nil, err
	}

	// call the function now
	// is the cell merged
	isMerged, cellMaster, err := FindMasterCell(f, sheet, cellSearch)
	if err != nil {
		fmt.Println("Error FindMasterCell")
		fmt.Println(err)
		return nil, err
	}
	cellDate := cellSearch
	if isMerged {
		cellDate = cellMaster
	}
	//get date value
	cellDateVal, err := f.GetCellValue(sheet, cellDate, excelize.Options{RawCellValue: true})
	//cellDateVal, err := f.GetCellValue(sheet, cellDate)
	if err != nil {
		fmt.Println("Error getting date value")
		fmt.Println(err)
		return nil, err
	}

	dateStrFormatted, err2 := createDateStr(cellDateVal)
	if err2 != nil {
		fmt.Println("Error converting date")
		fmt.Println(cellDateVal)
		return nil, err2
	}
	lastDate = *dateStrFormatted

	//find the time entries
	continTimLp := true
	cellTim_p1 := 'A'
	cellTim_p2_val := 4
	row = 4
	for continTimLp {
		cellTim_p2 := strings.TrimLeft(strconv.Itoa(int(cellTim_p2_val)), "")
		cellSearch := string(cellTim_p1) + string(cellTim_p2)
		//is the cell merged
		isMerged, cellMaster, err := FindMasterCell(f, sheet, cellSearch)
		if err != nil {
			fmt.Println("Error FindMasterCell")
			fmt.Println(err)
			return nil, err
		}

		cellLookup := cellSearch
		if isMerged {
			cellLookup = cellMaster
		}

		//check if the time value not blank
		cellValue, err := f.GetCellValue(sheet, cellLookup) //time value
		if err != nil {
			fmt.Println("Error getting time cell value")
			fmt.Println(err)
			return nil, err
		}
		timeValString := strings.TrimLeft(cellValue, " ")
		timeValString = strings.TrimRight(timeValString, " ")
		timeValString = strings.ReplaceAll(timeValString, " ", "")
		//fmt.Println(cellLookup + " = " + timeValString)
		if (strings.TrimRight(timeValString, " ")) == "" {
			continTimLp = false
		} else {
			//not time cell blank so there are time slots

			//check if the time slot is free
			cellAct, err4 := excelize.CoordinatesToCellName(col, row)
			if err4 != nil {
				fmt.Println("Error in coord to cell name for act")
				fmt.Println(err4)
				return nil, err4
			}

			//is the cell merged
			isMerged, cellMaster, err := FindMasterCell(f, sheet, cellAct)
			if err != nil {
				fmt.Println("Error FindMasterCell for cellAct")
				fmt.Println(err)
				return nil, err
			}

			cellLookup := cellAct
			if isMerged {
				cellLookup = cellMaster
			}

			cellActVal, err := f.GetCellValue(sheet, cellLookup) //actual time value
			if err != nil {
				fmt.Println("Error getting cell value for activity")
				fmt.Println(err)
				return nil, err
			}

			cellIsBlank := false
			if strings.TrimLeft(strings.TrimRight(cellActVal, " "), " ") == "" {
				cellIsBlank = true
			}

			// check the style
			styleID, err := f.GetCellStyle(sheet, cellLookup)
			if err != nil {
				fmt.Println("Error getting cell style ID for activity")
				return nil, err
			}
			// Get style definition (available in excelize v2.8.0+)
			style, err := f.GetStyle(styleID)
			if err != nil || style == nil {
				fmt.Println("Error getting cell style for activity")
				return nil, err
			}
			// Check fill color
			cellFillColor := ""
			cellIsFreeColor := true
			if style.Fill.Type != "" {
				colors := style.Fill.Color
				cellFillColor = fmt.Sprintf("%v", colors)
				if cellFillColor != "[FFFFFF]" && cellFillColor != "[]" {
					cellIsFreeColor = false
				}
			}

			cellIsFree := false
			if cellIsBlank && cellIsFreeColor {
				cellIsFree = true
				/*
					fmt.Println("-- cell is free")
				*/
			}

			timeEntryRec := TimeEntryType{
				TimeStr: timeValString,
				IsFree:  cellIsFree,
			}
			timeEntries = append(timeEntries, timeEntryRec)
		}

		cellTim_p2_val++
		row++
	} // all the rows are done

	// the rows are done, store the record
	dateEntryRec = DateEntryType{
		DateStrOrig:      cellDateVal,
		DateStrFormatted: lastDate,
		TimeEntries:      timeEntries,
	}

	return &dateEntryRec, nil
}

func StrPrnDateEntryRec(dataRecIn DateEntryType) []string {
	// string print data entry rec
	var outVal []string

	for _, timeRec := range dataRecIn.TimeEntries {
		width := 10
		leftPad := (width - 1) / 2
		ch := ' '
		if timeRec.IsFree {
			ch = ' '
		} else {
			ch = 'X'
		}
		outStr := fmt.Sprintf("%*s%c%*s ", leftPad, "", ch, width-1-leftPad, "")
		outVal = append(outVal, outStr)
	}
	return outVal
}

func StrPrnDateTitles(dataRecIn DateEntryType) []string {
	// string print data entry rec left hand side titles
	var outVal []string

	for _, timeRec := range dataRecIn.TimeEntries {
		outStr := fmt.Sprintf("%13s", timeRec.TimeStr)
		outVal = append(outVal, outStr)
	}
	return outVal
}

func StrPrnDateHeading1() string {
	// string for the heading of the columns
	var outVal string

	outVal = fmt.Sprintf("%2s-%13s ", "#", "Time    ")
	/*
		for _, timeRec := range dataRecIn.TimeEntries {
			outStr := fmt.Sprintf("%15s", timeRec.TimeStr)
		}
	*/
	return outVal
}
func StrPrnDateHeading2(dateStr string) string {
	// string for the heading of the columns
	var outVal string

	outVal = fmt.Sprintf(" %10s", dateStr)
	/*
		for _, timeRec := range dataRecIn.TimeEntries {
			outStr := fmt.Sprintf("%15s", timeRec.TimeStr)
		}
	*/
	return outVal
}

func FindMasterCell(f *excelize.File, sheet, targetCell string) (bool, string, error) {
	// Convert target cell name to [col, row] coordinates
	targetCol, targetRow, err := excelize.CellNameToCoordinates(targetCell)
	if err != nil {
		return false, "", err
	}

	mergeCells, err := f.GetMergeCells(sheet)
	if err != nil {
		return false, "", err
	}

	for _, m := range mergeCells {
		startAxis := m.GetStartAxis()
		endAxis := m.GetEndAxis()

		x1, y1, err1 := excelize.CellNameToCoordinates(startAxis)
		x2, y2, err2 := excelize.CellNameToCoordinates(endAxis)
		if err1 != nil || err2 != nil {
			continue
		}

		// Check if target coordinates fall within the rectangle [x1, y1] to [x2, y2]
		if targetCol >= x1 && targetCol <= x2 && targetRow >= y1 && targetRow <= y2 {
			return true, startAxis, nil
		}
	}

	return false, "", nil
}

func createDateStr(dateIn string) (*string, error) {
	// split the date coming from the XLS into a correct string
	outVal := ""

	var dateInFix string

	// Parse the string to float64
	if len(dateIn) > 10 {
		dateInFix = dateIn[:10]
	} else {
		dateInFix = dateIn
	}
	excelSerial, err := strconv.ParseFloat(dateInFix, 64)
	if err != nil {
		slog.Info("createDateStr - parseFloat of : /" + dateIn + "/")
		log.Fatal(err)
	}

	parsedTime, err := excelize.ExcelDateToTime(excelSerial, false)
	if err != nil {
		log.Fatal(err)
	}

	dateFullStr := parsedTime.Format("2006-01-02")
	outVal = dateFullStr
	return &outVal, nil

}

func waitKeyPress() {
	fmt.Println("Press Enter to continue...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	fmt.Println("Continuing !")
}

func checkVenID(venID string) bool {
	outVal := false
	return outVal
}

func readXLSX(url string) (*excelize.File, error) {
	// read XLSX file
	fmt.Println("-----------------------------------")
	fmt.Println("XLSX file")
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error in http Get")
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("Status Code = " + strconv.Itoa(resp.StatusCode))
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Status error code")
		panic(fmt.Sprintf("unexpected status code: %d", resp.StatusCode))
	}

	// Stream the response body directly into Excelize
	f, err := excelize.OpenReader(resp.Body) //orig
	if f == nil {
		fmt.Println("OpenReader is returning nil")
		return nil, nil
	}

	if err != nil {
		fmt.Println("Error2 in readXLSX = ", err)
		return nil, nil
	}

	/*
		defer func() {
			if err := f.Close(); err != nil {
				fmt.Println(err)
			}
		}()
	*/

	return f, nil
}

func readSheets(url string) (*excelize.File, []string, error) {
	// open XLSX and then read the sheets

	f, err1 := readXLSX(url)
	if err1 != nil {
		fmt.Println("Error calling readXLSX")
		fmt.Println(err1)
		return nil, nil, err1
	}

	// Get all sheets (tabs) names
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		panic("no sheets found")
	}

	return f, sheets, nil
} // read Sheets

func PrintTimesCol(timeColRecIn TimeColType) {
	slog.Debug("Print column format")
	timeCol := timeColRecIn
	slog.Debug("Tab num:  " + strconv.Itoa(timeCol.TabNum))
	slog.Debug("Tab name: " + timeCol.TabName)
	slog.Debug("Field:    " + timeCol.ColName)

	// loop thru all the date entries
	printHeadStr := StrPrnDateHeading1()
	for _, dateEntry := range timeCol.DateEntries {
		printHeadStr = printHeadStr + StrPrnDateHeading2(dateEntry.DateStrFormatted)
	}
	slog.Debug(printHeadStr) //heading string at the top
	printTitles := StrPrnDateTitles(timeCol.DateEntries[0])
	printDataLine := ""
	// have left side of line, now need to loop thru the time values (rows)
	for row, _ := range timeCol.DateEntries[0].TimeEntries {
		printDataLine = fmt.Sprintf("%02d-", row) + printTitles[row] + " "
		//loop thru all of the dates
		for _, dateEntry := range timeCol.DateEntries {
			// ToDo: have another one for the desired row only
			printDataRecs := StrPrnDateEntryRec(dateEntry) //it's doing all of them everytime
			printDataLine = printDataLine + printDataRecs[row]
		}
		slog.Debug(printDataLine)
	}
	slog.Debug("-------------------------------------------------------------------------------------------------")
}

func readTimesCol(url string, venMame string, dateIn string) *TimeColType {
	//read all the times in column w/ matching date

	// first split the venName into two parts
	inStr1, inStr2, found := strings.Cut(venMame, "-")
	if !found {
		slog.Debug("Bad vendor name, no '-'")
		return nil
	}

	srchSheetName := strings.ToLower(strings.TrimRight(strings.TrimLeft(inStr1, " "), " "))
	srchColName := strings.ToLower(strings.TrimRight(strings.TrimLeft(inStr2, " "), " "))

	slog.Debug("Will search on:")
	slog.Debug(srchSheetName)
	slog.Debug(srchColName)

	//first split
	f, sheets, err1 := readSheets(url)
	if err1 != nil {
		slog.Error("readTimesCol - error calling readSheets")
		return nil
	}

	// look for all sheets that match
	var foundDatesVal []string
	var foundDatesCol []string
	var foundColName string
	foundShtName := ""
	foundShtNum := -1
	foundShtCol := false //found sheet and col
	for sheetNum, sheet := range sheets {
		srchCurrName := strings.ToLower(sheet)
		if strings.Contains(srchCurrName, srchSheetName) || strings.Contains(srchSheetName, srchCurrName) {
			//it is a match
			foundShtName = sheet //orig sheet name
			foundShtNum = sheetNum
			slog.Debug("Sheet name match : " + foundShtName)
			fmt.Println("Sheet name match : " + foundShtName)

			// now search thru all of the column names to see if there is a match
			//now find the column
			var tempColNames []string //resets for every sheet whereas the timeColRec does not

			cellColName_p1 := 'C'
			cellColName_p2 := '3'
			cellColName := string(cellColName_p1) + string(cellColName_p2)
			cellColNameCol, _, err3 := excelize.CellNameToCoordinates(cellColName)
			if err3 != nil {
				slog.Error("Converting cell col name", "error", err3)
				return nil
			}

			// loop thru all the column headings
			// stop when there is a blank
			colLp := true

			for colLp {
				//get the column name
				cellColName, _ := excelize.CoordinatesToCellName(cellColNameCol, 3)
				//fmt.Println("searching : " + cellColName)
				cellValue, err := f.GetCellValue(foundShtName, cellColName)
				if err != nil {
					slog.Error("Error getting cell value for cell col name")
					slog.Error("|%s|", cellColName)
					slog.Error("", "error", err)
					return nil
				}
				currSearchColName := strings.ToLower(strings.TrimRight(cellValue, " "))
				if currSearchColName == "" {
					//last column on sheet
					colLp = false
					break
				}

				// check if it exists already
				newCol := false
				for _, tempColName := range tempColNames {
					if strings.ToLower(tempColName) == currSearchColName {
						newCol = true
						break
					}
				}
				if newCol == false {
					//have not found then create a new record
					// now, store to array to store
					tempColNames = append(tempColNames, currSearchColName)
				}

				//check if it matches the inputted field
				compStr := strings.ToLower(currSearchColName)
				if strings.Contains(compStr, srchColName) || strings.Contains(srchColName, compStr) {
					foundColName = srchColName
					//does the column name contain the search
					slog.Debug("Column name match : " + foundColName)
					foundDatesCol = append(foundDatesCol, cellColName)

					dateCellName, _ := excelize.CoordinatesToCellName(cellColNameCol, 2)

					//is the cell merged
					isMerged, cellMaster, err := FindMasterCell(f, foundShtName, dateCellName)
					if err != nil {
						slog.Error("Error FindMasterCell", "error", err)
						return nil
					}
					cellDate := dateCellName
					if isMerged {
						cellDate = cellMaster
					}
					cellDateVal, err := f.GetCellValue(foundShtName, cellDate, excelize.Options{RawCellValue: true})
					if err != nil {
						slog.Error("Error getting date value", "error", err)
						return nil
					}
					// Parse the string to float64
					excelSerial, err := strconv.ParseFloat(cellDateVal, 64)
					if err != nil {
						log.Fatal(err)
					}

					parsedTime, err := excelize.ExcelDateToTime(excelSerial, false)
					if err != nil {
						log.Fatal(err)
					}

					dateStr := parsedTime.Format("2006-01-02")
					// store the date val
					foundDatesVal = append(foundDatesVal, dateStr)
					foundShtCol = true
				} //there is a match on col name

				cellColNameCol++
			} //column loop
		} //match on sheet name
		if foundShtCol {
			//if both matched then exit the sheets loop too
			break
		}
	} //sheets loop
	//RPB-Debug
	//fmt.Println("Debug - out of sheets loop")

	if foundShtNum == -1 {
		slog.Error("readTimesCol - no sheet name match")
		return nil
	} else {
		//fmt.Println("-- Sheet name match : " + foundShtName)
		if !foundShtCol {
			slog.Error("Matched on sheet name but no match on column name")
		}
	}

	inpFmt := "01/02/2006"
	outFmt := "2006-01-02"
	dateInParsed, err3 := time.Parse(inpFmt, dateIn)
	if err3 != nil {
		slog.Error("readTimesCol - converting date in", "error", err3)
		return nil
	}

	dateCompFormatted := dateInParsed.Format(outFmt)
	fmt.Println("Date compare formatted : " + dateCompFormatted)

	// print the results
	slog.Debug("Results found:")
	slog.Debug("Dates found val", "dates", foundDatesVal)
	slog.Debug("Dates found col", "datescol", foundDatesCol)
	slog.Debug("Sheet names found", "sheets", foundShtName)
	slog.Debug("Compare to : ")
	slog.Debug(dateCompFormatted)

	//loop thru and find the match
	dmatchRecNum := -1
	for dateValRecNum, dateValRec := range foundDatesVal {
		fmt.Println("date vale = " + dateValRec)
		if dateValRec == dateCompFormatted {
			dmatchRecNum = dateValRecNum
			break
		}
	}
	if dmatchRecNum == -1 {
		slog.Info("no matching date record")
		return nil
	}

	slog.Debug(foundDatesCol[dmatchRecNum])
	cellColNameCol2, _, err3 := excelize.CellNameToCoordinates(foundDatesCol[dmatchRecNum])
	if err3 != nil {
		slog.Error("Converting cell col name", "error", err3)
		return nil
	}

	//now read a column
	var dateEntryRec DateEntryType
	cellColName3, _ := excelize.CoordinatesToCellName(cellColNameCol2, 2)
	slog.Debug("Read cell data from : " + cellColName3)
	slog.Debug("Debug --- Reading columns :")
	slog.Debug(foundShtName)
	slog.Debug(cellColName3)
	dateEntryReadIn, _ := ReadCol(f, foundShtName, cellColName3)
	dateEntryRec = *dateEntryReadIn

	// create the time col type record
	timeColRecRead := TimeColType{
		TabNum:  foundShtNum,
		TabName: foundShtName,
		ColName: foundColName,
	}

	timeColRecRead.DateEntries = append(timeColRecRead.DateEntries, dateEntryRec)

	return &timeColRecRead
} // readTimesCol

func readDates(url string, venMame string) *DatesFoundType {
	//read all the dates for a venue
	// inpFmt := "01/02/2006"
	outFmt := "2006-01-02"

	// first split the venName into two parts
	inStr1, inStr2, found := strings.Cut(venMame, "-")
	if !found {
		slog.Debug("Bad vendor name, no '-'")
		return nil
	}

	srchSheetName := strings.ToLower(strings.TrimRight(strings.TrimLeft(inStr1, " "), " "))
	srchColName := strings.ToLower(strings.TrimRight(strings.TrimLeft(inStr2, " "), " "))

	slog.Debug("Will search on:")
	slog.Debug(srchSheetName)
	slog.Debug(srchColName)

	//first split
	f, sheets, err1 := readSheets(url)
	if err1 != nil {
		slog.Error("readTimesCol - error calling readSheets")
		return nil
	}

	// look for all sheets that match
	var foundDatesVal []string
	var foundDatesCol []string
	var foundColName string
	var dateEntryOnly []DateEntryOnlyType

	foundShtName := ""
	foundShtNum := -1
	foundShtCol := false //found sheet and col
	for sheetNum, sheet := range sheets {
		srchCurrName := strings.ToLower(sheet)
		if strings.Contains(srchCurrName, srchSheetName) || strings.Contains(srchSheetName, srchCurrName) {
			//it is a match
			foundShtName = sheet //orig sheet name
			foundShtNum = sheetNum
			slog.Debug("Sheet name match : " + foundShtName)

			// now search thru all of the column names to see if there is a match
			//now find the column
			var tempColNames []string //resets for every sheet whereas the timeColRec does not

			cellColName_p1 := 'C'
			cellColName_p2 := '3'
			cellColName := string(cellColName_p1) + string(cellColName_p2)
			cellColNameCol, _, err3 := excelize.CellNameToCoordinates(cellColName)
			if err3 != nil {
				slog.Error("Converting cell col name", "error", err3)
				return nil
			}

			// loop thru all the column headings
			// stop when there is a blank
			colLp := true

			for colLp {
				//get the column name
				cellColName, _ := excelize.CoordinatesToCellName(cellColNameCol, 3)
				cellValue, err := f.GetCellValue(foundShtName, cellColName)
				if err != nil {
					slog.Error("Error getting cell value for cell col name")
					slog.Error("|%s|", cellColName)
					slog.Error("", "error", err)
					return nil
				}
				currSearchColName := strings.ToLower(strings.TrimRight(cellValue, " "))
				if currSearchColName == "" {
					//last column on sheet
					colLp = false
					break
				}

				// check if it exists already
				newCol := false
				for _, tempColName := range tempColNames {
					if strings.ToLower(tempColName) == currSearchColName {
						newCol = true
						break
					}
				}
				if newCol == false {
					//have not found then create a new record
					// now, store to array to store
					tempColNames = append(tempColNames, currSearchColName)
				}

				//check if it matches the inputted field
				compStr := strings.ToLower(currSearchColName)

				if strings.Contains(compStr, srchColName) || strings.Contains(srchColName, compStr) {
					// either the sent in string is a substring of string found or
					// the other way around where string found is substring of
					foundColName = srchColName
					//does the column name contain the search
					slog.Debug("Column name match : " + foundColName)
					foundDatesCol = append(foundDatesCol, cellColName)

					dateCellName, _ := excelize.CoordinatesToCellName(cellColNameCol, 2)

					//is the cell merged
					isMerged, cellMaster, err := FindMasterCell(f, foundShtName, dateCellName)
					if err != nil {
						slog.Error("Error FindMasterCell", "error", err)
						return nil
					}
					cellDate := dateCellName
					if isMerged {
						cellDate = cellMaster
					}
					cellDateVal, err := f.GetCellValue(foundShtName, cellDate, excelize.Options{RawCellValue: true})
					if err != nil {
						slog.Error("Error getting date value", "error", err)
						return nil
					}
					// Parse the string to float64
					excelSerial, err := strconv.ParseFloat(cellDateVal, 64)
					if err != nil {
						log.Fatal(err)
					}

					parsedTime, err := excelize.ExcelDateToTime(excelSerial, false)
					if err != nil {
						log.Fatal(err)
					}

					cellDateStr := parsedTime.Format(outFmt)
					// store the date val
					foundDatesVal = append(foundDatesVal, cellDateStr)
					foundShtCol = true

					layout := "2006-01-02"
					cellDateEpoch, err2 := time.Parse(layout, cellDateStr)
					if err2 != nil {
						log.Fatal(err2)
					}

					dateEntry := DateEntryOnlyType{
						DateStrEPOCH:     cellDateEpoch.Unix(),
						DateStrFormatted: cellDateStr,
					}

					dateEntryOnly = append(dateEntryOnly, dateEntry)
				} //there is a match on col name

				cellColNameCol++
			} //column loop
		} //match on sheet name
	} //sheets loop

	if foundShtNum == -1 {
		slog.Error("readTimesCol - no sheet name match")
		return nil
	} else {
		//fmt.Println("-- Sheet name match : " + foundShtName)
		if !foundShtCol {
			slog.Error("Matched on sheet name but no match on column name")
		}
	}

	// print the results
	slog.Debug("Results found:")
	slog.Debug("Dates found val", "dates", foundDatesVal)
	slog.Debug("Dates found col", "datescol", foundDatesCol)
	slog.Debug("Sheet names found", "sheets", foundShtName)

	// now just need to save the array as field in output rec
	datesFound := DatesFoundType{
		DateEntries: dateEntryOnly,
	}
	return &datesFound
} // readDates

func searchVenue(venId string) (*VenueCheckType, bool, error) {
	// take incoming venid and return
	// return: struct, found, error

	var outVal VenueCheckType
	found := false
	for _, venueCheck := range venueChecks {
		if venId == venueCheck.VenId {
			// there is a maatch
			outVal = *new(VenueCheckType)
			outVal.VenId = venueCheck.VenId
			outVal.VenName = venueCheck.VenName
			outVal.DateChkRoutine = venueCheck.DateChkRoutine
			found = true
			break
		}
	}

	if found {
		return &outVal, found, nil
	} else {
		return &outVal, found, nil // in the future this will be the error
	}
} // search Venue

func readXLSX_full(url string) {
	// read the full XLSX

	//find the correct sheet by search by name
	//read sheet
	//read merged cells
	//get count of columns
	//check row 1

	slog.Debug("-----------------------------------")
	slog.Debug("XLSX file")
	resp, err := http.Get(url)
	if err != nil {
		slog.Error("Error in http Get", "error", err)
		panic(err)
	}
	defer resp.Body.Close()

	slog.Debug("Status Code = " + strconv.Itoa(resp.StatusCode))
	if resp.StatusCode != http.StatusOK {
		slog.Error("Status error code", "error", resp.StatusCode)
		panic(fmt.Sprintf("unexpected status code: %d", resp.StatusCode))
	}

	// 4. Convert bytes to string and print

	// Stream the response body directly into Excelize
	f, err := excelize.OpenReader(resp.Body) //orig
	if f == nil {
		slog.Info("OpenReader is returning nil")
	}

	defer func() {
		if err := f.Close(); err != nil {
			slog.Error("Can't close file{", "error", err)
		}
	}()

	// Get all sheets (tabs) names
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		panic("no sheets found")
	}

	slog.Debug("Sheets : ")
	for rec, sheet := range sheets {
		sheetCleanUp := strings.ReplaceAll(sheet, "\u0026 ", "& ")
		//sheets[rec] = sheetCleanUp
		fileShtTabs = append(fileShtTabs, sheetCleanUp)
		slog.Debug("  " + strconv.Itoa(rec) + " = " + sheetCleanUp)
	}

	slog.Debug("File sheet tabs", "tabs", fileShtTabs)
	waitKeyPress()

	//get all the date records
	//var allDateRecs []DateEntryType
	//try to fill in the data now
	for sheetNum, sheet := range sheets {
		var tempColNames []string //resets for every sheet whereas the timeColRec does not

		cellColName_p1 := 'C'
		cellColName_p2 := '3'
		cellColName := string(cellColName_p1) + string(cellColName_p2)
		cellColNameCol, _, err3 := excelize.CellNameToCoordinates(cellColName)
		if err3 != nil {
			slog.Error("Converting cell col name", "error", err3)
			return
		}

		// loop thru all the column headings
		// stop when there is a blank
		colLp := true

		for colLp {
			//get the column name
			cellColName, _ := excelize.CoordinatesToCellName(cellColNameCol, 3)
			//fmt.Println("searching : " + cellColName)
			cellValue, err := f.GetCellValue(sheet, cellColName)
			if err != nil {
				slog.Error("Error getting cell value for cell col name")
				slog.Error("|%s|", cellColName)
				slog.Error("", "error", err)
				return
			}
			searchColName := strings.ToLower(strings.TrimRight(cellValue, " "))
			if searchColName == "" {
				//last column on sheet
				colLp = false
				break
			}

			// check if it exists already
			foundCol := false
			for _, tempColName := range tempColNames {
				if strings.ToLower(tempColName) == searchColName {
					foundCol = true
					break
				}
			}

			var dateEntryRec DateEntryType

			//**read a column``
			cellColName, _ = excelize.CoordinatesToCellName(cellColNameCol, 2)
			dateEntryReadIn, _ := ReadCol(f, sheet, cellColName)
			dateEntryRec = *dateEntryReadIn

			if foundCol == false {
				//have not found then create a new record
				// now, store to array to store
				tempColNames = append(tempColNames, searchColName)

				//create new time column for the col name
				// create new record and append
				timeColRecRead := TimeColType{
					TabNum:  sheetNum,
					TabName: sheet,
					ColName: searchColName,
				}
				timeColRecRead.DateEntries = append(timeColRecRead.DateEntries, dateEntryRec)
				timeCols = append(timeCols, timeColRecRead)
			} else {
				//find the time col that matches
				matchRecNum := 0
				for recNum, timeCol := range timeCols {
					if (timeCol.TabName == sheet) && (timeCol.ColName == searchColName) {
						matchRecNum = recNum
						break
					}
				}
				timeCols[matchRecNum].DateEntries = append(timeCols[matchRecNum].DateEntries, dateEntryRec)
			}
			cellColNameCol++
		} //column loop

	} //sheets loop

	waitKeyPress()
	slog.Debug("Print column format")
	for _, timeCol := range timeCols {
		// step thru all of the columns
		slog.Debug("Tab num:  " + strconv.Itoa(timeCol.TabNum))
		slog.Debug("Tab name: " + timeCol.TabName)
		slog.Debug("Field:    " + timeCol.ColName)

		// loop thru all the date entries
		printHeadStr := StrPrnDateHeading1()
		for _, dateEntry := range timeCol.DateEntries {
			printHeadStr = printHeadStr + StrPrnDateHeading2(dateEntry.DateStrFormatted)
		}
		slog.Debug(printHeadStr) //heading string at the top
		printTitles := StrPrnDateTitles(timeCol.DateEntries[0])
		printDataLine := ""
		// have left side of line, now need to loop thru the time values (rows)
		for row, _ := range timeCol.DateEntries[0].TimeEntries {
			printDataLine = fmt.Sprintf("%02d-", row) + printTitles[row] + " "
			//loop thru all of the dates
			for _, dateEntry := range timeCol.DateEntries {
				// ToDo: have another one for the desired row only
				printDataRecs := StrPrnDateEntryRec(dateEntry) //it's doing all of them everytime
				printDataLine = printDataLine + printDataRecs[row]
			}
			slog.Debug(printDataLine)
		}
		slog.Debug("-------------------------------------------------------------------------------------------------")
	}
}

func SearchDates_01(venNameIn string) (*DatesFoundType, bool, error) {
	// Search Dates 01 - for U of C venues
	// return DatesFoundType, found, & error

	//split the full name into the spreadsheet ID
	splitStart := "/d/"
	splitEnd := "/edit"

	var datesFoundOut *DatesFoundType

	//need to cut the //docs
	_, afterDocs, found := strings.Cut(fileFullName, "//docs")
	if !found {
		log.Fatal("Can not find //docs")
		return datesFoundOut, false, nil
	}

	//cut at start
	_, afterStart, found := strings.Cut(afterDocs, splitStart)
	if !found {
		log.Fatal("Can not find start delimiter")
		return datesFoundOut, false, nil
	}

	//cut the end
	fileIDparse, _, found := strings.Cut(afterStart, splitEnd)
	if !found {
		log.Fatal("ending delimiter not found")
		return datesFoundOut, false, nil
	}
	fileID = fileIDparse
	slog.Info("File ID        : " + fileID)

	//cut the /edit
	fileExportParse, _, found := strings.Cut(fileFullName, "/edit")
	if !found {
		log.Fatal("ending /edit not found")
		return datesFoundOut, false, nil
	}
	slog.Info("File w/o edit  : " + fileExportParse)

	fileID = fileExportParse + "/export?format=csv"

	//url := fmt.Sprintf("https://google.com", fileID)
	url := fileID
	slog.Info("File url       : " + url)

	//create the url for XLSX export
	urlXLSX := fileExportParse + "/export?format=xlsx"

	// timeColRec := readTimesCol(urlXLSX, vendNameStr, "11/18/2026")
	datesFound := readDates(urlXLSX, venNameIn)
	//PrintTimesCol(*timeColRec)

	if datesFound == nil {
		return datesFound, false, nil
	}

	return datesFound, true, nil
} // Search Date 01 - for UC

func SearchTimes_01(venName string, dateSearch string) (*TimeColType, bool, error) {
	// Search Times for U of C venues

	//strip out all of the double quotes
	venName = strings.ReplaceAll(venName, "\"", "")
	dateSearch = strings.ReplaceAll(dateSearch, "\"", "")

	//split the full name into the spreadsheet ID
	splitStart := "/d/"
	splitEnd := "/edit"

	//need to cut the //docs
	_, afterDocs, found := strings.Cut(fileFullName, "//docs")
	if !found {
		faultDescStr := "Can not find //docs"
		log.Fatal(faultDescStr)
		fmt.Println("-------- #1 ------")
		timeColRec := new(TimeColType)
		timeColRec.FoundValidTimes = false
		timeColRec.FaultDesc = faultDescStr
		return timeColRec, false, nil
	}

	//cut at start
	_, afterStart, found := strings.Cut(afterDocs, splitStart)
	if !found {
		faultDescStr := "Can not find start delimiter"
		log.Fatal(faultDescStr)
		fmt.Println("-------- #2 ------")
		timeColRec := new(TimeColType)
		timeColRec.FoundValidTimes = false
		timeColRec.FaultDesc = faultDescStr
		return timeColRec, false, nil
	}

	//cut the end
	fileIDparse, _, found := strings.Cut(afterStart, splitEnd)
	if !found {
		faultDescStr := "ending delimiter not found"
		log.Fatal(faultDescStr)
		fmt.Println("-------- #3 ------")
		timeColRec := new(TimeColType)
		timeColRec.FoundValidTimes = false
		timeColRec.FaultDesc = faultDescStr
		return timeColRec, false, nil
	}
	fileID = fileIDparse
	slog.Info("File ID        : " + fileID)

	//cut the /edit
	fileExportParse, _, found := strings.Cut(fileFullName, "/edit")
	if !found {
		faultDescStr := "ending /edit not found"
		log.Fatal(faultDescStr)
		timeColRec := new(TimeColType)
		timeColRec.FoundValidTimes = false
		timeColRec.FaultDesc = faultDescStr
		return timeColRec, false, nil
	}
	slog.Info("File w/o edit  : " + fileExportParse)

	fileID = fileExportParse + "/export?format=csv"

	//url := fmt.Sprintf("https://google.com", fileID)
	url := fileID
	slog.Info("File url       : " + url)

	//create the url for XLSX export
	urlXLSX := fileExportParse + "/export?format=xlsx"

	dateEnteredStr := ""
	dateEnteredStr = dateSearch
	fmt.Print("--" + dateEnteredStr + "--")

	// timeColRec := readTimesCol(urlXLSX, vendNameStr, "11/18/2026")
	timeColRec := readTimesCol(urlXLSX, venName, dateEnteredStr)
	PrintTimesCol(*timeColRec)

	timeColRec.FoundValidTimes = false
	if len(timeColRec.DateEntries) > 0 {
		timeColRec.FoundValidTimes = true
	}
	return timeColRec, timeColRec.FoundValidTimes, nil
} // Search Times 01

// Handler for our uc venues page.
func Handler(ctx *gin.Context) {
	ctx.String(http.StatusOK, "UC venues\n")
}

// Handler for search uc venues page.
func Handler_FreeTimes(ctx *gin.Context) {
	slog.Info("Reading an online Google Spreadsheet")

	venIdIn := ctx.Query("ven-id")
	venIdIn = strings.ReplaceAll(venIdIn, "\"", "")
	dateSearch := ctx.Query("date")

	slog.Info("Venue id parm  : " + venIdIn)
	slog.Info("Date to lookup : " + dateSearch)
	slog.Info("")
	slog.Info("Full file name : " + fileFullName)

	//find out venue id has dates
	venueCheck, foundVenue, _ := searchVenue(venIdIn)

	if foundVenue {
		// the venue has a search routine
		fmt.Println("-------- found the venue ------")
		timeColRec, foundTimes, _ := SearchTimes_01(venueCheck.VenName, dateSearch)
		if foundTimes {
			timeColRec.FoundValidTimes = true
		}
		ctx.JSON(http.StatusOK, timeColRec)
	} else {
		// venue does not have any free time tracking
		fmt.Println("-------- venue not found ------")
		timeColRec := new(TimeColType)
		timeColRec.FoundValidTimes = false
		ctx.JSON(http.StatusOK, timeColRec)
	}
} // Handler_FreeTimes

// Handler for search uc venue for available dates.
func Handler_FreeDates(ctx *gin.Context) {
	slog.Info("Reading an online Google Spreadsheet - Dates")

	venIdIn := ctx.Query("ven-id")
	venIdIn = strings.ReplaceAll(venIdIn, "\"", "")

	slog.Info("Venue Id parm  : " + venIdIn)
	slog.Info("")
	slog.Info("Full file name : " + fileFullName)

	//find out venue id has dates
	venueCheck, found, _ := searchVenue(venIdIn)

	if found {
		// a venue was found so can search on dates
		slog.Info("Venue name     : " + venueCheck.VenName)
		slog.Info("Chk date rou   : " + strconv.Itoa(venueCheck.DateChkRoutine))

		// the venue_Check struct has field that tells which routine should be used
		switch venueCheck.DateChkRoutine {
		case 1:
			// on the following call, not doing anything with
			// bool whether there was a hit or not
			datesFound, _, _ := SearchDates_01(venueCheck.VenName)
			datesFound.FoundValidDates = true
			ctx.JSON(http.StatusOK, datesFound)
		default:
			datesFound := new(DatesFoundType)
			datesFound.FoundValidDates = false
			ctx.JSON(http.StatusOK, datesFound)
		}
	} else {
		// no venue found, so just leave with a fault
		datesFound := new(DatesFoundType)
		datesFound.FoundValidDates = false
		ctx.JSON(http.StatusOK, datesFound)
	}

} // Handler_FreeDates

// to add
// search venue id is
