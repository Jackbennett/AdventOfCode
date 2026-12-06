package day05

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type buttonKind uint8

const (
	appendButton buttonKind = iota
	multiplyButton
	divideButton
	replaceButton
	octalButton
	backspaceButton
)

type button struct {
	kind         buttonKind
	operand      *big.Int
	appendDigits string
	fromDigit    byte
	toDigit      byte
}

type state struct {
	value   *big.Int
	presses int
}

const maxScreenValue = 9999

func Part1(text string) (string, error) {
	buttons, err := parseButtons(text)
	if err != nil {
		return "", err
	}

	values := map[string]*big.Int{"0": big.NewInt(0)}
	queue := []state{{value: big.NewInt(0)}}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current.presses == 3 {
			continue
		}
		for _, action := range buttons {
			next := press(current.value, action)
			key := next.String()
			if _, exists := values[key]; exists {
				continue
			}
			values[key] = next
			queue = append(queue, state{value: next, presses: current.presses + 1})
		}
	}

	total := new(big.Int)
	for _, value := range values {
		total.Add(total, value)
	}
	return total.String(), nil
}

func Part2(text string) (string, error) {
	buttons, err := parseButtons(text)
	if err != nil {
		return "", err
	}

	var reachable [maxScreenValue + 1]bool
	reachable[0] = true
	queue := []int{0}
	for head := 0; head < len(queue); head++ {
		value := queue[head]
		current := big.NewInt(int64(value))
		for _, action := range buttons {
			next := press(current, action)
			if !next.IsInt64() || next.Int64() > maxScreenValue {
				continue
			}
			nextValue := int(next.Int64())
			if reachable[nextValue] {
				continue
			}
			reachable[nextValue] = true
			queue = append(queue, nextValue)
		}
	}

	total := int64(0)
	for value, isReachable := range reachable {
		if isReachable {
			total += int64(value)
		}
	}
	return strconv.FormatInt(total, 10), nil
}

func parseButtons(text string) ([]button, error) {
	tokens := strings.Fields(text)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("button list is empty")
	}

	buttons := make([]button, 0, len(tokens))
	for i, token := range tokens {
		if len(token) < 3 || token[0] != '[' || token[len(token)-1] != ']' {
			return nil, fmt.Errorf("invalid button %q at position %d", token, i+1)
		}
		content := token[1 : len(token)-1]
		action, err := parseButton(content)
		if err != nil {
			return nil, fmt.Errorf("button %q at position %d: %w", token, i+1, err)
		}
		buttons = append(buttons, action)
	}
	return buttons, nil
}

func parseButton(content string) (button, error) {
	switch content {
	case "oct":
		return button{kind: octalButton}, nil
	case "bksp":
		return button{kind: backspaceButton}, nil
	}

	if strings.HasPrefix(content, "*") || strings.HasPrefix(content, "/") {
		value, err := parseNonnegative(content[1:])
		if err != nil {
			return button{}, err
		}
		if content[0] == '/' {
			if value.Sign() == 0 {
				return button{}, fmt.Errorf("division by zero")
			}
			return button{kind: divideButton, operand: value}, nil
		}
		return button{kind: multiplyButton, operand: value}, nil
	}

	if strings.Contains(content, "->") {
		digits := strings.Split(content, "->")
		if len(digits) != 2 || len(digits[0]) != 1 || len(digits[1]) != 1 ||
			!isDigit(digits[0][0]) || !isDigit(digits[1][0]) {
			return button{}, fmt.Errorf("replacement must be two digits")
		}
		return button{
			kind:      replaceButton,
			fromDigit: digits[0][0],
			toDigit:   digits[1][0],
		}, nil
	}

	if _, err := parseNonnegative(content); err != nil {
		return button{}, err
	}
	return button{kind: appendButton, appendDigits: content}, nil
}

func parseNonnegative(text string) (*big.Int, error) {
	if text == "" {
		return nil, fmt.Errorf("expected a nonnegative integer")
	}
	for i := 0; i < len(text); i++ {
		if !isDigit(text[i]) {
			return nil, fmt.Errorf("invalid nonnegative integer %q", text)
		}
	}
	value, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, fmt.Errorf("invalid nonnegative integer %q", text)
	}
	return value, nil
}

func isDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func press(value *big.Int, action button) *big.Int {
	result := new(big.Int)
	switch action.kind {
	case appendButton:
		if value.Sign() == 0 {
			result.SetString(action.appendDigits, 10)
			return result
		}
		result.SetString(value.String()+action.appendDigits, 10)
	case multiplyButton:
		result.Mul(value, action.operand)
	case divideButton:
		result.Quo(value, action.operand)
	case replaceButton:
		digits := []byte(value.String())
		for i := range digits {
			if digits[i] == action.fromDigit {
				digits[i] = action.toDigit
			}
		}
		result.SetString(string(digits), 10)
	case octalButton:
		result.SetString(value.Text(8), 10)
	case backspaceButton:
		result.Quo(value, big.NewInt(10))
	}
	return result
}
