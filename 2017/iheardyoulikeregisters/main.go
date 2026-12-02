package iheardyoulikeregisters

import (
	"math"
	"regexp"
	"strconv"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

type Instruction struct {
	register          string
	operation         string
	change            int
	registerToCompare string
	comparator        string
	baseValue         int
}

func parseInput(data []string) ([]Instruction, error) {
	r, err := regexp.Compile(`^(\w+) (inc|dec) (-?\d+) if (\w+) (>|<|==|>=|<=|!=) (-?\d+)$`)
	if err != nil {
		return nil, err
	}

	var result []Instruction = make([]Instruction, 0)
	for _, line := range data {
		found := r.FindStringSubmatch(line)

		var newInstruction Instruction
		newInstruction.register = found[1]
		newInstruction.operation = found[2]
		newInstruction.change, err = strconv.Atoi(found[3])
		if err != nil {
			return result, err
		}
		newInstruction.registerToCompare = found[4]
		newInstruction.comparator = found[5]
		newInstruction.baseValue, err = strconv.Atoi(found[6])
		if err != nil {
			return result, err
		}

		result = append(result, newInstruction)
	}

	return result, nil
}

func shouldProcess(registers map[string]int, instruction Instruction) bool {
	valueToCompare := registers[instruction.registerToCompare]
	switch instruction.comparator {
	case ">":
		if valueToCompare > instruction.baseValue {
			return true
		}
	case "<":
		if valueToCompare < instruction.baseValue {
			return true
		}
	case "==":
		if valueToCompare == instruction.baseValue {
			return true
		}
	case ">=":
		if valueToCompare >= instruction.baseValue {
			return true
		}
	case "<=":
		if valueToCompare <= instruction.baseValue {
			return true
		}
	case "!=":
		if valueToCompare != instruction.baseValue {
			return true
		}
	}
	return false
}

func processInstructions(instructions []Instruction) (map[string]int, int) {
	var max int = math.MinInt
	var registers map[string]int = make(map[string]int)
	for _, instruction := range instructions {
		if shouldProcess(registers, instruction) {
			switch instruction.operation {
			case "inc":
				registers[instruction.register] += instruction.change
			case "dec":
				registers[instruction.register] -= instruction.change
			}
			if registers[instruction.register] > max {
				max = registers[instruction.register]
			}
		}
	}
	return registers, max
}

func Challenge1(data []string) (int, error) {
	instructions, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	finalRegisters, _ := processInstructions(instructions)
	result := math.MinInt
	for _, v := range finalRegisters {
		if v > result {
			result = v
		}
	}

	return result, nil
}

func Challenge2(data []string) (int, error) {
	instructions, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	_, result := processInstructions(instructions)

	return result, nil
}

func Run() {
	aoc.Run(
		"Day 8 - I Heard You Like Registers",
		"iheardyoulikeregisters/input.txt",
		Challenge1,
		Challenge2,
	)
}
