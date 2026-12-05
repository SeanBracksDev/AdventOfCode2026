package main

import (
	"strings"
)

const waypoints = "roygbv" // y, v:  5 - 2 = 3
//									 v - y = steps

func stepsToWaypoint(current, waypoint rune) int {
	currIdx := strings.Index(waypoints, string(current))      // 2
	wayPointIdx := strings.Index(waypoints, string(waypoint)) // 5
	if wayPointIdx == currIdx {
		return len(waypoints)
	} else if wayPointIdx < currIdx {
		return len(waypoints) - currIdx + wayPointIdx
	}
	return wayPointIdx - currIdx
}

func part1(input string) int {
	current := waypoints[0]
	total := 0
	for _, waypoint := range input {
		//fmt.Printf("curr: %c, waypoint: %c\n", current, waypoint)
		steps := stepsToWaypoint(rune(current), waypoint)
		//fmt.Printf("steps: %d\n", steps)
		total += steps
		current = waypoints[strings.Index(waypoints, string(waypoint))]
	}
	return total
}

func part2(input string) int {
	return 0
}
