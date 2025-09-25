package stations

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
)

const STATION_PATH = "data/stations.json"

var StationService *StationHandler
var once sync.Once

type StationHandler struct {
	allStations []string
}

func (sh StationHandler) SetStation(stationName string) (string, error) {
	if strings.Contains(stationName, "+") {
		return stationName, nil
	}
	stationName = strings.ToUpper(stationName)
	for _, station := range sh.allStations {
		if strings.Contains(station, stationName) {
			station = strings.ReplaceAll(station, " ", "+")
			return station, nil
		}
	}
	return "", fmt.Errorf("invalid station name :%v", stationName)
}

func newStationHandler() *StationHandler {
	var allStations []string
	data, err := os.ReadFile(STATION_PATH)
	if err != nil {
		fmt.Println("Error reading stations file:", err)
		return nil
	}
	err = json.Unmarshal(data, &allStations)
	if err != nil {
		fmt.Println("Error unmarshaling stations JSON:", err)
		return nil
	}
	return &StationHandler{
		allStations: allStations,
	}
}

func Init() {

	once.Do(func() {
		fmt.Println("intialising station service..")
		StationService = newStationHandler()
	})
}
