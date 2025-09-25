package textract

import (
	"fmt"
	"strings"
)

// ExpressionProcessor handles processing expressions
type ExpressionProcessor struct {
	extractor NumberExtractor
}

func (ep ExpressionProcessor) ProcessExpression(expression string) ([]int, error) {
	var results []int
	parts := strings.Split(expression, "=")
	if len(parts) > 0 {
		expr := strings.TrimSpace(parts[0])
		var op string
		var operands []string

		if strings.Contains(expr, "+") {
			op = "+"
			operands = strings.Split(expr, "+")
		} else if strings.Contains(expr, "-") {
			op = "-"
			operands = strings.Split(expr, "-")
		}

		if len(operands) == 2 {
			num1, err := ep.extractor.ExtractNumbers(operands[0])
			if len(num1) == 0 {
				return nil, fmt.Errorf("failed to extract first number: %w", err)
			}
			num2, err := ep.extractor.ExtractNumbers(operands[1])
			if len(num2) == 0 {
				return nil, fmt.Errorf("failed to extract second number: %w", err)
			}

			results = append(results, num1[0], num2[0])
			switch op {
			case "+":
				results = append(results, num1[0]+num2[0])
			case "-":
				results = append(results, num1[0]-num2[0])
			}
		}
	}
	return results, nil
}

func NewExpressionProcessor() ExpressionProcessor {
	extractor := NewNumberExtractor()
	return ExpressionProcessor{extractor: extractor}
}
