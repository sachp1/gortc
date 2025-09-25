package webfetch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/sachp1/gortc/models"
	"github.com/sachp1/gortc/service/stations"
)

func PerformCurlRequest(userInput models.UserInput) {
	fromStn := "KOZHIKKODE+-+CLT"
	toStn := "YESVANTPUR+JN+-+YPR"
	date := "29-09-2025"

	if userInput.FromStation != "" {
		var err error
		fromStn, err = stations.StationService.SetStation(userInput.FromStation)
		if err != nil {
			fmt.Println("Error creating request:", err)
			return
		}
		toStn, err = stations.StationService.SetStation(userInput.ToStation)
		if err != nil {
			fmt.Println("Error creating request:", err)
			return
		}
	}

	if userInput.Date != "" {
		date = userInput.Date
	}

	url := fmt.Sprintf("https://www.indianrail.gov.in/enquiry/CommonCaptcha?inputCaptcha=%d&dt=%v&sourceStation=%v&destinationStation=%v&flexiWithDate=n&inputPage=TBIS&language=en&_=1758774997168", userInput.Ans, date, fromStn, toStn)
	//fmt.Println("requesting....", url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error from API:", err)
		return
	}

	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Referer", "https://www.indianrail.gov.in/enquiry/TBIS/TrainBetweenImportantStations.jsp")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("sec-ch-ua", "\"Chromium\";v=\"140\", \"Not=A?Brand\";v=\"24\", \"Google Chrome\";v=\"140\"")
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", "macOS")

	// Add cookies from the in-memory Cookies variable
	for _, cookie := range Cookies {
		req.AddCookie(cookie)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}
	// fmt.Println("Response:", string(body))

	var trainResponse models.TrainResponse
	err = json.Unmarshal(body, &trainResponse)
	if err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return
	}
	for _, train := range trainResponse.TrainBtwnStnsList {
		du := strings.Split(train.Duration, ":")
		hh, _ := strconv.Atoi(du[0])
		mm, _ := strconv.Atoi(du[1])
		train.TimeDuration = (hh * 60) + mm
	}
	sort.Slice(trainResponse.TrainBtwnStnsList, func(i, j int) bool {
		return trainResponse.TrainBtwnStnsList[i].TimeDuration < trainResponse.TrainBtwnStnsList[j].TimeDuration
	})
	for _, train := range trainResponse.AlternateTrainBtwnStnsList {
		du := strings.Split(train.Duration, ":")
		hh, _ := strconv.Atoi(du[0])
		mm, _ := strconv.Atoi(du[1])
		train.TimeDuration = (hh * 60) + mm
	}
	sort.Slice(trainResponse.AlternateTrainBtwnStnsList, func(i, j int) bool {
		return trainResponse.AlternateTrainBtwnStnsList[i].TimeDuration < trainResponse.AlternateTrainBtwnStnsList[j].TimeDuration
	})

	// Print the unmarshaled response
	for _, train := range trainResponse.TrainBtwnStnsList {
		fmt.Println("__________________________________________")
		fmt.Printf("| %02d.  %v | %v | %v | %v--->%v ( %v KM | %v ) \n", train.SNo, train.TrainName, train.TrainNumber, train.TrainType, train.DepartureTime, train.DepartureTime, train.Distance, train.Duration)
		// fmt.Println("__________________________________________")

	}

	fmt.Println("\n_______NEARBY STATIONS _________\n\n")
	for _, train := range trainResponse.AlternateTrainBtwnStnsList {
		fmt.Println("._________________________________________")
		fmt.Printf("o %02d.  %v | %v | %v | %v--->%v ( %v KM | %v ) \n", train.SNo, train.TrainName, train.TrainNumber, train.TrainType, train.DepartureTime, train.DepartureTime, train.Distance, train.Duration)
		// fmt.Println("o_________________________________________")
	}

}
