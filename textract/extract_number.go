package textract

import (
	"fmt"
	"regexp"
	"strconv"
)

// NumberExtractor handles extracting numbers from strings
type NumberExtractor struct {
	re *regexp.Regexp
}

func NewNumberExtractor() NumberExtractor {
	return NumberExtractor{
		re: regexp.MustCompile(`\d+`),
	}
}

func (ne NumberExtractor) ExtractNumbers(input string) ([]int, error) {
	numberStrings := ne.re.FindAllString(input, -1)
	var numbers []int
	for _, numStr := range numberStrings {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			return nil, fmt.Errorf("failed to convert string to number: %w", err)
		}
		numbers = append(numbers, num)
	}
	return numbers, nil
}
