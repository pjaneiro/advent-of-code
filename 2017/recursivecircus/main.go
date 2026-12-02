package recursivecircus

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/pjaneiro/advent-of-code/2017/internal/aoc"
)

func parseInput(data []string) (map[string][]string, map[string]int, error) {
	r, err := regexp.Compile(`^(\w+) \((\d+)\)(?: -> (\w+(?:, \w+)*))?$`)
	if err != nil {
		return nil, nil, err
	}

	var tree map[string][]string = make(map[string][]string)
	var weights map[string]int = make(map[string]int)

	for _, line := range data {
		found := r.FindStringSubmatch(line)
		node := found[1]
		weight, err := strconv.Atoi(found[2])
		if err != nil {
			return nil, nil, err
		}
		var targets []string
		if found[3] != "" {
			targets = strings.Split(found[3], ", ")
		}
		tree[node] = targets
		weights[node] = weight
	}

	return tree, weights, nil
}

func findParents(tree map[string][]string) map[string]string {
	var result map[string]string = make(map[string]string)

	for k, v := range tree {
		for _, node := range v {
			result[node] = k
		}
	}

	return result
}

func findRoot(tree map[string][]string, parents map[string]string) string {
	var result string
	for k := range tree {
		if _, ok := parents[k]; !ok {
			result = k
			break
		}
	}
	return result
}

func findWeights(tree map[string][]string, weights map[string]int, node string, totalWeights map[string]int) int {
	result := weights[node]
	for _, c := range tree[node] {
		result += findWeights(tree, weights, c, totalWeights)
	}
	totalWeights[node] = result
	return result
}

func findOutlier(set []int) (int, int) {
	expected := set[0]

	if set[0] != set[1] && set[1] == set[2] {
		expected = set[1]
	}

	for i, v := range set {
		if v != expected {
			return expected, i
		}
	}

	return expected, -1
}

func findUnbalance(tree map[string][]string, totalWeights map[string]int, node string) ([]string, int, int) {
	children := tree[node]
	if len(children) == 0 {
		return nil, 0, -1
	}
	var innerWeights []int = make([]int, len(children))
	for i, c := range children {
		innerWeights[i] = totalWeights[c]
	}
	expected, outlier := findOutlier(innerWeights)
	if outlier == -1 {
		return nil, expected, outlier
	}

	subUnbalanceChildren, subUnbalanceExpected, subUnbalanceIndex := findUnbalance(tree, totalWeights, children[outlier])
	if subUnbalanceIndex != -1 {
		return subUnbalanceChildren, subUnbalanceExpected, subUnbalanceIndex
	}

	return children, expected, outlier
}

func Challenge1(data []string) (string, error) {
	tree, _, err := parseInput(data)
	if err != nil {
		return "", err
	}
	parents := findParents(tree)

	return findRoot(tree, parents), nil
}

func Challenge2(data []string) (int, error) {
	tree, weights, err := parseInput(data)
	if err != nil {
		return 0, err
	}
	parents := findParents(tree)
	root := findRoot(tree, parents)

	var totalWeights map[string]int = make(map[string]int)
	findWeights(tree, weights, root, totalWeights)

	layer, expected, index := findUnbalance(tree, totalWeights, root)

	diff := expected - totalWeights[layer[index]]

	return weights[layer[index]] + diff, nil
}

func Run() {
	aoc.Run(
		"Day 7 - Recursive Circus",
		"recursivecircus/input.txt",
		Challenge1,
		Challenge2,
	)
}
