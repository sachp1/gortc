package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/sachp1/gortc/models"
	"github.com/sachp1/gortc/service/stations"
	"github.com/sachp1/gortc/service/webfetch"
	"github.com/sachp1/gortc/textract"
)

// func old_main() {
// 	filePath := "catcha.txt" // Update with the correct file path if needed

// 	fileReader := ioread.NewFileReader()
// 	lines, err := fileReader.ReadLines(filePath)
// 	if err != nil {
// 		fmt.Println("Error reading file:", err)
// 		return
// 	}

// 	expressionProcessor := textract.NewExpressionProcessor()

// 	if len(lines) < 1 {
// 		fmt.Println("Could not extract content from file", err)
// 		return
// 	}

// 	result, err := expressionProcessor.ProcessExpression(lines[0])
// 	if err != nil {
// 		fmt.Println("Error processing expression:", err)
// 		return
// 	}

// 	fmt.Println("Extracted numbers:", result)
// }

func getAnswer() int {
	captchaURL := "https://www.indianrail.gov.in/enquiry/captchaDraw.png?..."
	outputPath := "captcha.png"

	// Step 1: Fetch the CAPTCHA image
	fmt.Println("Fetching CAPTCHA image...")
	if err := webfetch.FetchCaptchaImage(captchaURL, outputPath); err != nil {
		fmt.Println("Error fetching CAPTCHA image:", err)
		return 0
	}
	fmt.Println("CAPTCHA image saved to", outputPath)

	// Step 2: Extract text from the CAPTCHA image
	// fmt.Println("Extracting text from CAPTCHA image...")
	text, err := webfetch.ExtractTextFromImage(outputPath)
	if err != nil {
		fmt.Println("Error extracting text:", err)
		return 0
	}

	// fmt.Println("Extracted text:", text)

	expressionProcessor := textract.NewExpressionProcessor()
	result, err := expressionProcessor.ProcessExpression(text)
	if err != nil {
		fmt.Println("Error processing expression:", err)
		return 0
	}

	fmt.Println("Extracted numbers:", result)

	if len(result) != 3 {
		fmt.Println("Could not find answer for expression", err)
		return 0
	}

	ans := result[2]
	return ans
}

func new_main() {
	ans := getAnswer()
	fmt.Println("Got answer:", ans)

	fmt.Println("Finding Trains....")

	webfetch.PerformCurlRequest(models.UserInput{Ans: ans})
}

func main() {
	displayLogo()
	stations.Init()
	ans := getAnswer()
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("All set to fetch train details....")
	for {
		fmt.Print("Enter From Station: ")
		fromStation, err := promptStationWithRetry(reader)
		if err != nil {
			continue
		}

		fmt.Print("Enter To Station: ")
		toStation, err := promptStationWithRetry(reader)
		if err != nil {
			continue
		}

		fmt.Print("Enter Date (optional, format: DD-MM-YYYY): ")
		dateInput, _ := reader.ReadString('\n')
		dateInput = strings.TrimSpace(dateInput)

		webfetch.PerformCurlRequest(models.UserInput{Ans: ans, FromStation: fromStation, ToStation: toStation, Date: dateInput})

		fmt.Print("\nDo you want to search again? (y/n): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		if strings.ToLower(choice) != "y" {
			fmt.Println("Exiting... Thank you for using gortc!")
			break
		}

	}
	defer func() {
		fmt.Println("Until next time, exiting ...")
	}()
}

func promptStationWithRetry(reader *bufio.Reader) (string, error) {
	fromStation, _ := reader.ReadString('\n')
	fromStation = strings.TrimSpace(fromStation)
	name, err := stations.StationService.SetStation(fromStation)
	if err != nil {
		fmt.Printf("Invalid station!! try again\n")
		fromStation, _ = reader.ReadString('\n')
		fromStation = strings.TrimSpace(fromStation)
		name, err = stations.StationService.SetStation(fromStation)
		if err != nil {
			fmt.Println("Please Retry", err)
			return "", err
		}
	}
	fmt.Println("Got station -> ", name)
	return name, nil
}
func displayLogo() {
	decoded, _ := base64.StdEncoding.DecodeString("ICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgLC0tLS0sICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAKICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICwvICAgLid8ICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAKICAgICAgICAgLC0uLS0tLS4gICAgICwtLS0tLi4gICAgICAsJyAgIC4nICA6ICwtLS0tLi4gICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAKICAsLS0sICAgXCAgICAvICBcICAgLyAgIC8gICBcICAgOyAgICA7ICAgICAvLyAgIC8gICBcICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAKLC0tLid8ICAgOyAgIDogICAgXCB8ICAgOiAgICAgOi4nX19fLC8gICAgLCd8ICAgOiAgICAgOiAgICAsLS0tLC4gICAgICAgICAgICAgLC0tLS4gICAKfCAgfCwgICAgfCAgIHwgLlwgOiAuICAgfCAgOy4gL3wgICAgOiAgICAgfCAuICAgfCAgOy4gLyAgLCcgIC4nIHwgLC0tLS0uXywuICAnICAgLCdcICAKJy0tJ18gICAgLiAgIDogfDogfCAuICAgOyAvLS0nIDsgICAgfC4nOyAgOyAuICAgOyAvLS0nICwtLS0uJyAgICwvICAgLyAgJyAvIC8gICAvICAgfCAKLCcgLCd8ICAgfCAgIHwgIFwgOiA7ICAgfCA7ICAgICctLS0tJyAgfCAgfCA7ICAgfCA7ICAgIHwgICB8ICAgIHwgICA6ICAgICB8LiAgIDsgLC4gOiAKJyAgfCB8ICAgfCAgIDogLiAgLyB8ICAgOiB8ICAgICAgICAnICAgOiAgOyB8ICAgOiB8ICAgIDogICA6ICAuJ3wgICB8IC5cICAuJyAgIHwgfDogOiAKfCAgfCA6ICAgOyAgIHwgfCAgXCAuICAgfCAnX19fICAgICB8ICAgfCAgJyAuICAgfCAnX19fIDogICB8LicgIC4gICA7ICc7ICB8JyAgIHwgLjsgOiAKJyAgOiB8X18gfCAgIHwgO1wgIFwnICAgOyA6IC4nfCAgICAnICAgOiAgfCAnICAgOyA6IC4nfCctLS0nICAgICcgICAuICAgLiB8fCAgIDogICAgfCAKfCAgfCAnLid8OiAgICcgfCBcLicnICAgfCAnLyAgOiAgICA7ICAgfC4nICAnICAgfCAnLyAgOiAgICAgICAgICAnLS0tJy0nfCB8IFwgICBcICAvICAKOyAgOiAgICA7OiAgIDogOi0nICB8ICAgOiAgICAvICAgICAnLS0tJyAgICB8ICAgOiAgICAvICAgICAgICAgICAuJ19fL1xfOiB8ICAnLS0tLScgICAKfCAgLCAgIC8gfCAgIHwuJyAgICAgXCAgIFwgLicgICAgICAgICAgICAgICAgXCAgIFwgLicgICAgICAgICAgICB8ICAgOiAgICA6ICAgICAgICAgICAKIC0tLSctJyAgJy0tLScgICAgICAgICctLS0nICAgICAgICAgICAgICAgICAgICctLS0nICAgICAgICAgICAgICAgXCAgIFwgIC8gICAgICAgICAgICAKICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICctLSctJyAgICAgICAgICAgICAKCQoK")
	fmt.Println(string(decoded))
}
