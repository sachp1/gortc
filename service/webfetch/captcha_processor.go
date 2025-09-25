package webfetch

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
)

var Cookies []*http.Cookie

func FetchCaptchaImage(url, outputPath string) error {
	// Create the file to save the image
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Make the HTTP GET request
	resp, err := http.Get(url)
	Cookies = resp.Cookies()
	fmt.Println("Setting Cookies :LEN: ", len(Cookies))
	if err != nil {
		return fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	// Write the response body to the file
	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}

	return nil
}

func ExtractTextFromImage(imagePath string) (string, error) {
	// Run the tesseract command
	cmd := exec.Command("tesseract", imagePath, "stdout")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to run tesseract: %w", err)
	}

	return string(output), nil
}
