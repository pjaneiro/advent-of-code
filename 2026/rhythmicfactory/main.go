package rhythmicfactory

import (
	"strconv"
	"strings"

	"github.com/pjaneiro/advent-of-code/2026/internal/aoc"
)

type buttonKind int

const (
	APPEND buttonKind = iota
	MULTIPLY
	DIVIDE
	REPLACE
	OCT
	BKSP
)

type Button struct {
	kind   buttonKind
	value  int
	lookup int
}

func parseInput(data []string) ([]Button, error) {
	parts := strings.Fields(data[0])
	var result []Button = make([]Button, 0)

	for _, part := range parts {
		content := part[1 : len(part)-1]
		switch {
		case content == "bksp":
			result = append(result, Button{kind: BKSP})
		case content == "oct":
			result = append(result, Button{kind: OCT})
		case strings.Contains(content, "->"):
			lookup, err := strconv.Atoi(content[0:1])
			if err != nil {
				return nil, err
			}
			value, err := strconv.Atoi(content[3:4])
			if err != nil {
				return nil, err
			}
			result = append(result, Button{kind: REPLACE, value: value, lookup: lookup})
		case content[0] == '/':
			value, err := strconv.Atoi(content[1:])
			if err != nil {
				return nil, err
			}
			result = append(result, Button{kind: DIVIDE, value: value})
		case content[0] == '*':
			value, err := strconv.Atoi(content[1:])
			if err != nil {
				return nil, err
			}
			result = append(result, Button{kind: MULTIPLY, value: value})
		default:
			value, err := strconv.Atoi(content)
			if err != nil {
				return nil, err
			}
			result = append(result, Button{kind: APPEND, value: value})
		}
	}

	return result, nil
}

func iterate(buttons []Button, found map[int]struct{}, cur, depth, maxDepth int) {
	if maxDepth != -1 {
		if depth >= maxDepth {
			found[cur] = struct{}{}
			return
		}
	} else {
		if _, ok := found[cur]; ok || cur > 9999 {
			return
		}
		found[cur] = struct{}{}
	}
	for _, button := range buttons {
		switch button.kind {
		case APPEND:
			iterate(buttons, found, cur*10+button.value, depth+1, maxDepth)
		case MULTIPLY:
			iterate(buttons, found, cur*button.value, depth+1, maxDepth)
		case DIVIDE:
			iterate(buttons, found, cur/button.value, depth+1, maxDepth)
		case REPLACE:
			curAsString := strconv.Itoa(cur)
			replaced := strings.ReplaceAll(curAsString, strconv.Itoa(button.lookup), strconv.Itoa(button.value))
			newCur, _ := strconv.Atoi(replaced)
			iterate(buttons, found, newCur, depth+1, maxDepth)
		case OCT:
			newCur, _ := strconv.Atoi(strconv.FormatInt(int64(cur), 8))
			iterate(buttons, found, newCur, depth+1, maxDepth)
		case BKSP:
			iterate(buttons, found, cur/10, depth+1, maxDepth)
		}
	}
}

func Challenge1(data []string) (int, error) {
	buttons, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	var found map[int]struct{} = make(map[int]struct{})
	cur, depth := 0, 0

	iterate(buttons, found, cur, depth, 3)

	result := 0
	for k := range found {
		result += k
	}

	return result, nil
}

func Challenge2(data []string) (int, error) {
	buttons, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	var found map[int]struct{} = make(map[int]struct{})
	cur, depth := 0, 0

	iterate(buttons, found, cur, depth, -1)

	result := 0
	for k := range found {
		result += k
	}

	return result, nil
}

func Run() {
	aoc.Run(
		"Day 5 - Rhythmic Factory",
		"rhythmicfactory/input.txt",
		Challenge1,
		Challenge2,
	)
}
