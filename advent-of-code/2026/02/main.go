package main

import (
	"log"
	"slices"
	"strings"
)

func solutionA(program string) int {
	steps := 0
	waypoints := []rune{
		'r', 'o', 'y', 'g', 'b', 'v',
	}
	for i, p := range program {

		// fixes duplicate letter at same position
		if i > 0 && rune(program[i-1]) == p {
			steps += 1
		} else if i == 0 && rune(program[0]) == p {
			// always makes sure to jump forward
			steps += 1
		}

		for p != waypoints[steps%len(waypoints)] {
			steps += 1
		}
	}

	return steps
}

func solutionB(program string) (string, int) {
	waypoints := []rune{
		'r', 'v', 'b', 'g', 'y', 'o',
	}

	waypoint_counts := map[rune]int{}
	for _, r := range program {
		waypoint_counts[r] += 1
	}

	new_program := strings.Builder{}
	// this only makes sense because we are starting from r
	for _, r := range waypoints {
		if w, ok := waypoint_counts[r]; ok {
			for range w {
				new_program.WriteRune(r)
			}
		}
	}

	// cost the string
	steps := 0
	current_rune := '0'

	for i, r := range new_program.String() {
		if i == 0 {
			current_rune = r
		}

		if r == current_rune {
			steps += 6
		} else {
			d := distance(current_rune, r)
			steps += d
			current_rune = r
		}
	}
	return new_program.String(), steps
}

func distance(r1, r2 rune) int {
	waypoints := []rune{
		'r', 'o', 'y', 'g', 'b', 'v',
		'r', 'o', 'y', 'g', 'b', 'v',
	}

	r1_i := slices.Index(waypoints, r1)
	r2_i := slices.Index(waypoints, r2)
	if r2_i < r1_i {
		r2_i += 6
	}

	return r2_i - r1_i
}

func main() {
	program := "yybboovybrybvvroyorobrbvyyvyobvbyooyryoybbbyyborybobrbyoyovbbrvybovybvroyyobbvrobbrovryvvbovybrvobbyyybovbyyyoyrobrroryrboboyrvyrbroyyvooroyooobyboovrbbbbbovobbyroobrovyrvyrybobyybyybvovooovyvrorbvbvbyoyvbovrooyvvyovyyvrbvvyboyrbrvbrovbovrbvvoooryyvvoooybyyvrryroybbbbovvrrbvboobvobvvvvooobvbyrovovboooyorrbvrvoooybyyvoovobbyvooybybbovrobbvrbboyybvbobvvyvvbrbybobybbrvvbbvbvyoobovvyboboyobboovoooboyoobbvobbbybbooyyovyyvovbvoyvrooyorobrbobboyobrybrooovyyrrboovbbbvryyorboyyyboyybbvbbvvrbrobyoooyovooyybooooybvobbbobvoyyrrobybvbybboybybybyyobovyorbobbvvvvbvrvvoyovovobvvoobyryrrvyybyvoyooyyoboyyvyoobvrrrvrybbrbbvbbyyvoyooyvobvbrvbobryrvobvvvooyvoryybbbbyroryoooybbvbrvrbvooroyoboobyvobvvvyybyvoroobyoyboooybrorbrbrrvbvoybrvovooyyoobbvbvvbvoovvbyborvovborbbbbbrbvbybovyyryvobrbyvyvbvryvrboybororobybybbbooybvbbvboyrbbbryboyvvybvbvyvvovybyyoyrrbrbvryovvbybovvobbvoyoobyoyvoyoybbybvbybyyobyorvvobybovvyvbroyororbybvvbyrbboyrovoyobbbb"
	log.Printf("answer 1: %d\n", solutionA(program))

	prog, dist := solutionB(program)
	log.Printf("answer 2: %s %d\n", prog, dist)
}
